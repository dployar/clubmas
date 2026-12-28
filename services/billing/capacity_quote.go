package billing

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

const capacityQuoted = "capacity_quoted"

var ErrCapacityQuote = errors.New("la cotización no está disponible o cambió; solicitá una nueva")

const CapacityBillingScope = "billing_capacity"

var ErrCapacityBillingPermission = errors.New("se requiere autorización financiera para ampliar capacidad")

func requireCapacityBillingPermission(ctx context.Context, sub *models.Subscription, actor *models.User, at time.Time) error {
	if actor == nil || sub == nil {
		return ErrCapacityBillingPermission
	}
	count, err := model.Query[models.ContractualRepresentation]().
		WhereEq("user_id", actor.ID).WhereEq("organization_id", sub.OrganizationID).
		WhereEq("scope", CapacityBillingScope).WhereNull("revoked_at").WhereLe("granted_at", at).Count(ctx)
	if err != nil {
		return err
	}
	if count != 1 {
		return ErrCapacityBillingPermission
	}
	return nil
}

type CapacityQuote struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
	CapacityQuoteTerms
}

type CapacityQuoteTerms struct {
	Current      int       `json:"current"`
	Available    int       `json:"available"`
	Delta        int       `json:"delta"`
	NewCapacity  int       `json:"new_capacity"`
	Terms        Terms     `json:"terms"`
	PeriodStart  time.Time `json:"period_start"`
	PeriodEnd    time.Time `json:"period_end"`
	EffectiveOn  time.Time `json:"effective_on"`
	Months       int       `json:"months"`
	Subtotal     int64     `json:"subtotal"`
	Discount     int64     `json:"discount"`
	Net          int64     `json:"net"`
	TaxRate      int64     `json:"tax_rate"`
	Tax          int64     `json:"tax"`
	Total        int64     `json:"total"`
	MonthlyNet   int64     `json:"monthly_net"`
	AcceptanceID int64     `json:"acceptance_id"`
	Annual       bool      `json:"annual"`
}

func capacityQuoteTerms(ctx context.Context, sub *models.Subscription, delta int, at time.Time) (CapacityQuoteTerms, error) {
	if delta < 1 || delta > 10000 || sub.CommercialAcceptanceAt == nil ||
		sub.ContractStartedOn == nil || sub.ContractEndsOn == nil ||
		at.Before(*sub.ContractStartedOn) || !at.Before(*sub.ContractEndsOn) ||
		sub.EffectiveStatus(at) != models.SubscriptionActive {
		return CapacityQuoteTerms{}, ErrInvalidTransition
	}
	acceptance, err := model.Query[models.LegalAcceptanceEvent]().
		WhereEq("organization_id", sub.OrganizationID).
		WhereEq("event_type", models.EventSubscriptionContract).
		WhereEq("representation_capacity", models.CapacityAuthorizedRepresentative).
		WhereLe("occurred_at", *sub.CommercialAcceptanceAt).
		OrderByDesc("id").First(ctx)
	if db.IsNotFound(err) {
		return CapacityQuoteTerms{}, ErrInvalidTransition
	}
	if err != nil {
		return CapacityQuoteTerms{}, err
	}
	doc, err := model.Query[models.LegalDocumentVersion]().Find(ctx, acceptance.DocumentVersionID)
	if err != nil {
		return CapacityQuoteTerms{}, err
	}
	if !doc.IsEffective(acceptance.OccurredAt) || doc.SHA256 != acceptance.PresentedTextSHA256 {
		return CapacityQuoteTerms{}, ErrInvalidTransition
	}
	rate, approved, err := EffectiveInt(ctx, models.RuleTaxRatePercent, at)
	if err != nil {
		return CapacityQuoteTerms{}, err
	}
	if !approved {
		return CapacityQuoteTerms{}, ErrRulePending
	}
	terms, err := ResolveForSubscription(ctx, sub, "", at)
	if err != nil {
		return CapacityQuoteTerms{}, err
	}
	capacity, err := SubscriptionCapacitySummary(ctx, sub, at)
	if err != nil {
		return CapacityQuoteTerms{}, err
	}
	start, _, end := SubscriptionPeriodWindow(sub, at)
	if sub.BillingInterval != models.BillingIntervalAnnual {
		closed, err := model.Query[models.BillingPeriod]().WhereEq("subscription_id", sub.ID).
			WhereEq("starts_on", start).WhereEq("status", models.BillingPeriodClosed).Count(ctx)
		if err != nil {
			return CapacityQuoteTerms{}, err
		}
		if closed > 0 {
			return CapacityQuoteTerms{}, ErrInvalidTransition
		}
	}
	annual := sub.BillingInterval == models.BillingIntervalAnnual
	months := 1
	if annual {
		mode, approved, err := EffectiveText(ctx, models.RuleAnnualAdditionalChargeMode, at)
		if err != nil {
			return CapacityQuoteTerms{}, err
		}
		if !annualPaid(sub, at) || !approved || mode != models.AnnualComplementRemaining {
			return CapacityQuoteTerms{}, ErrRulePending
		}
		period, err := model.Query[models.BillingPeriod]().WhereEq("subscription_id", sub.ID).WhereEq("starts_on", start).First(ctx)
		if db.IsNotFound(err) {
			return CapacityQuoteTerms{}, ErrInvalidTransition
		}
		if err != nil {
			return CapacityQuoteTerms{}, err
		}
		source, err := model.Query[models.BillingRecord]().WhereEq("billing_period_id", period.ID).
			WhereEq("record_kind", models.BillingRecordKindRegular).WhereEq("status", models.BillingRecordIssued).Count(ctx)
		if err != nil {
			return CapacityQuoteTerms{}, err
		}
		if source != 1 {
			return CapacityQuoteTerms{}, ErrInvalidTransition
		}
		months = remainingContractMonths(sub, nil, at)
	}
	base, discount, net, tax, total := PreviewAnnualComplement(terms, delta, months, annual, rate)
	local := at.In(asuncionLocation)
	return CapacityQuoteTerms{
		Current: capacity.TotalCapacity, Available: capacity.AvailableSlots,
		Delta: delta, NewCapacity: capacity.TotalCapacity + delta,
		Terms: terms, PeriodStart: start, PeriodEnd: end,
		EffectiveOn: time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, asuncionLocation),
		Months:      months, Subtotal: base, Discount: discount, Net: net, TaxRate: rate,
		Tax: tax, Total: total, MonthlyNet: terms.MinimumFee + int64(sub.AdditionalCapacity+delta)*terms.PricePerMember,
		AcceptanceID: acceptance.ID, Annual: annual,
	}, nil
}

func QuoteCapacity(ctx context.Context, sub *models.Subscription, actor *models.User, delta int, reason string, at time.Time) (CapacityQuote, error) {
	if err := requireCapacityBillingPermission(ctx, sub, actor, at); err != nil {
		return CapacityQuote{}, err
	}
	terms, err := capacityQuoteTerms(ctx, sub, delta, at)
	if err != nil {
		return CapacityQuote{}, err
	}
	quote := CapacityQuote{
		ID: "capacity-quote:" + rand.Text(), CreatedAt: at, ExpiresAt: at.Add(10 * time.Minute),
		CapacityQuoteTerms: terms,
	}
	snapshot, err := json.Marshal(terms)
	if err != nil {
		return CapacityQuote{}, err
	}
	err = recordLifecycleEvent(ctx, sub, capacityQuoted, actor, reason, at, &quote.ExpiresAt, &quote.ID,
		map[string]any{"terms": string(snapshot)})
	return quote, err
}

func ConfirmCapacityQuote(ctx context.Context, sub *models.Subscription, actor *models.User, id string, at time.Time, ip string) error {
	if err := requireCapacityBillingPermission(ctx, sub, actor, at); err != nil {
		return err
	}
	event, err := model.Query[models.SubscriptionLifecycleEvent]().
		WhereEq("idempotency_key", id).WhereEq("event_type", capacityQuoted).
		WhereEq("organization_id", sub.OrganizationID).WhereEq("subscription_id", sub.ID).
		WhereEq("actor_user_id", actor.ID).First(ctx)
	if db.IsNotFound(err) {
		return ErrCapacityQuote
	}
	if err != nil {
		return err
	}
	if event.Metadata == nil || event.EffectiveOn == nil {
		return ErrCapacityQuote
	}
	snapshot, _ := (*event.Metadata)["terms"].(string)
	var quoted CapacityQuoteTerms
	if err := json.Unmarshal([]byte(snapshot), &quoted); err != nil {
		return ErrCapacityQuote
	}
	reason := ""
	if event.Reason != nil {
		reason = *event.Reason
	}
	// La clave de consumo difiere de la clave de creación del evento.
	key := "confirm:" + id
	_, _, err = expandCapacity(ctx, sub, quoted.Delta, actor, reason, &key, at, ip,
		func(tx context.Context, locked *models.Subscription) error {
			if err := requireCapacityBillingPermission(tx, locked, actor, at); err != nil {
				return err
			}
			if !at.Before(*event.EffectiveOn) || at.Before(event.OccurredAt) {
				return ErrCapacityQuote
			}
			current, err := capacityQuoteTerms(tx, locked, quoted.Delta, at)
			if err != nil {
				return err
			}
			encoded, err := json.Marshal(current)
			if err != nil {
				return err
			}
			if string(encoded) != snapshot {
				return ErrCapacityQuote
			}
			return nil
		}, func(record *models.BillingRecord) error {
			if quoted.Annual && (record == nil || record.SourceRecordID == nil || record.NetAmount != quoted.Net ||
				record.DiscountAmount != quoted.Discount || record.TaxAmount != quoted.Tax || record.TotalAmount != quoted.Total) {
				return ErrCapacityQuote
			}
			return nil
		})
	return err
}

func civilBillingDate(value time.Time) time.Time {
	year, month, day := value.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, asuncionLocation)
}

// monthlyQuotesMatch prevents issuing a regular record with a different price
// or tax from the expansions authorized for the same period.
func monthlyQuotesMatch(ctx context.Context, period models.BillingPeriod, amount Amount, terms Terms, taxRate int64) (bool, error) {
	changes, err := model.Query[models.CapacityChange]().WhereEq("subscription_id", period.SubscriptionID).
		WhereEq("event_type", models.CapacityEventExpansion).
		WhereGe("effective_on", civilBillingDate(period.StartsOn)).WhereLt("effective_on", civilBillingDate(period.EndsOn).AddDate(0, 0, 1)).
		OrderByDesc("id").Get(ctx)
	if err != nil {
		return false, err
	}
	var latest *CapacityQuoteTerms
	for _, change := range changes {
		if change.IdempotencyKey == nil || !strings.HasPrefix(*change.IdempotencyKey, "confirm:capacity-quote:") {
			continue
		}
		event, err := model.Query[models.SubscriptionLifecycleEvent]().
			WhereEq("subscription_id", period.SubscriptionID).WhereEq("event_type", capacityQuoted).
			WhereEq("idempotency_key", strings.TrimPrefix(*change.IdempotencyKey, "confirm:")).First(ctx)
		if err != nil {
			return false, err
		}
		if event.Metadata == nil {
			return false, ErrCapacityQuote
		}
		snapshot, _ := (*event.Metadata)["terms"].(string)
		var quote CapacityQuoteTerms
		if err := json.Unmarshal([]byte(snapshot), &quote); err != nil {
			return false, err
		}
		if quote.Annual || !civilBillingDate(quote.PeriodStart).Equal(civilBillingDate(period.StartsOn)) ||
			!quote.Terms.Equal(terms) || quote.TaxRate != taxRate {
			return false, nil
		}
		if latest == nil {
			latest = &quote
		}
	}
	return latest == nil || (latest.MonthlyNet == amount.Net && amount.Tax == amount.Net*taxRate/100), nil
}
