package billing

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/model"

	"app/models"
)

var ErrInvalidRule = errors.New("configuración de regla comercial inválida")

// RuleValue es el valor efectivo tipado de una regla. Approved indica si puede
// tener efecto económico real; las reglas pending quedan inertes.
type RuleValue struct {
	Key       string
	Status    string
	Integer   int64
	Text      string
	Boolean   bool
	HasInt    bool
	HasText   bool
	HasBool   bool
	SourceRef string
}

func (r RuleValue) Approved() bool { return r.Status == models.BillingRuleApproved }

func defaultRules() map[string]RuleValue {
	approved := models.BillingRuleApproved
	pending := models.BillingRulePending
	return map[string]RuleValue{
		models.RuleBillingAnchor:              {Key: models.RuleBillingAnchor, Status: approved, Text: models.AnchorContractAnniv, HasText: true},
		models.RuleAdditionalChargeMode:       {Key: models.RuleAdditionalChargeMode, Status: approved, Text: models.ChargeActivationPeriod, HasText: true},
		models.RuleReplacementChargeMode:      {Key: models.RuleReplacementChargeMode, Status: approved, Text: models.ReplacementReusePaid, HasText: true},
		models.RuleAnnualAdditionalChargeMode: {Key: models.RuleAnnualAdditionalChargeMode, Status: approved, Text: models.AnnualComplementRemaining, HasText: true},
		models.RuleTaxRatePercent:             {Key: models.RuleTaxRatePercent, Status: pending, Integer: 10, HasInt: true},
		models.RuleOverdueNoticeDays:          {Key: models.RuleOverdueNoticeDays, Status: pending, Integer: 10, HasInt: true},
		models.RuleOverdueSuspendDays:         {Key: models.RuleOverdueSuspendDays, Status: pending, Integer: 30, HasInt: true},
	}
}

// ValidateRule comprueba tipo y valores permitidos por rule_key.
func ValidateRule(key string) error {
	switch key {
	case models.RuleBillingAnchor, models.RuleAdditionalChargeMode, models.RuleReplacementChargeMode, models.RuleAnnualAdditionalChargeMode,
		models.RuleTaxRatePercent, models.RuleOverdueNoticeDays, models.RuleOverdueSuspendDays:
		return nil
	default:
		return ErrInvalidRule
	}
}

func validateRuleValue(key string, r RuleValue) error {
	switch key {
	case models.RuleBillingAnchor:
		if !r.HasText || (r.Text != models.AnchorDayOne && r.Text != models.AnchorContractAnniv) {
			return ErrInvalidRule
		}
	case models.RuleAdditionalChargeMode:
		if !r.HasText || (r.Text != models.ChargeActivationPeriod && r.Text != models.ChargeNextCutoff) {
			return ErrInvalidRule
		}
	case models.RuleReplacementChargeMode:
		if !r.HasText || (r.Text != models.ReplacementReusePaid && r.Text != models.ReplacementChargeNew) {
			return ErrInvalidRule
		}
	case models.RuleAnnualAdditionalChargeMode:
		if !r.HasText || (r.Text != models.AnnualComplementRemaining && r.Text != models.AnnualComplementNextYear) {
			return ErrInvalidRule
		}
	case models.RuleTaxRatePercent:
		if !r.HasInt || r.Integer < 0 || r.Integer > 100 {
			return ErrInvalidRule
		}
	case models.RuleOverdueNoticeDays:
		if !r.HasInt || r.Integer <= 0 {
			return ErrInvalidRule
		}
	case models.RuleOverdueSuspendDays:
		if !r.HasInt || r.Integer <= 0 {
			return ErrInvalidRule
		}
	}
	return nil
}

// ValidateRuleSetting valida una fila antes de persistirla, impidiendo
// configuraciones inválidas o tipos incorrectos.
func ValidateRuleSetting(row *models.BillingRuleSetting) error {
	if row == nil || ValidateRule(row.RuleKey) != nil {
		return ErrInvalidRule
	}
	if row.Status != models.BillingRuleApproved && row.Status != models.BillingRulePending {
		return ErrInvalidRule
	}
	value := RuleValue{Key: row.RuleKey, Status: row.Status}
	if row.TextValue != nil {
		value.Text = *row.TextValue
		value.HasText = true
	}
	if row.IntegerValue != nil {
		value.Integer = *row.IntegerValue
		value.HasInt = true
	}
	if row.BooleanValue != nil {
		value.Boolean = *row.BooleanValue
		value.HasBool = true
	}
	if err := validateRuleValue(row.RuleKey, value); err != nil {
		return err
	}
	if row.Status == models.BillingRuleApproved && (row.ApprovedBy == nil || row.ApprovedAt == nil) {
		return ErrInvalidRule
	}
	return nil
}

// ResolveRule devuelve la versión vigente de una regla o su default seguro.
func ResolveRule(ctx context.Context, key string, at time.Time) (RuleValue, error) {
	defaults := defaultRules()
	def, ok := defaults[key]
	if !ok {
		return RuleValue{}, ErrInvalidRule
	}
	rows, err := model.Query[models.BillingRuleSetting]().
		WhereEq("rule_key", key).
		OrderByDesc("effective_from").
		OrderByDesc("id").
		Get(ctx)
	if err != nil {
		return RuleValue{}, err
	}
	for i := range rows {
		row := &rows[i]
		if !row.IsEffective(at) {
			continue
		}
		value := RuleValue{Key: key, Status: row.Status}
		if row.TextValue != nil {
			value.Text = *row.TextValue
			value.HasText = true
		}
		if row.IntegerValue != nil {
			value.Integer = *row.IntegerValue
			value.HasInt = true
		}
		if row.BooleanValue != nil {
			value.Boolean = *row.BooleanValue
			value.HasBool = true
		}
		if row.SourceRef != nil {
			value.SourceRef = *row.SourceRef
		}
		if err := validateRuleValue(key, value); err != nil {
			return RuleValue{}, err
		}
		return value, nil
	}
	return def, nil
}

// EffectiveText devuelve el valor textual solo si la regla está aprobada.
func EffectiveText(ctx context.Context, key string, at time.Time) (string, bool, error) {
	rule, err := ResolveRule(ctx, key, at)
	if err != nil {
		return "", false, err
	}
	if !rule.Approved() || !rule.HasText {
		return "", false, nil
	}
	return rule.Text, true, nil
}

// EffectiveInt devuelve el valor entero solo si la regla está aprobada.
func EffectiveInt(ctx context.Context, key string, at time.Time) (int64, bool, error) {
	rule, err := ResolveRule(ctx, key, at)
	if err != nil {
		return 0, false, err
	}
	if !rule.Approved() || !rule.HasInt {
		return 0, false, nil
	}
	return rule.Integer, true, nil
}

// TaxRatePercent devuelve la alícuota efectiva; 0 mientras esté pendiente.
func TaxRatePercent(ctx context.Context, at time.Time) (int64, error) {
	rate, ok, err := EffectiveInt(ctx, models.RuleTaxRatePercent, at)
	if err != nil {
		return 0, err
	}
	if !ok {
		return 0, nil
	}
	return rate, nil
}

// RulesSnapshot registra el estado y valores de las reglas usadas en un cierre.
func RulesSnapshot(ctx context.Context, at time.Time) models.JSON {
	defaults := defaultRules()
	out := models.JSON{}
	for key, def := range defaults {
		rule, err := ResolveRule(ctx, key, at)
		if err != nil {
			rule = def
		}
		entry := models.JSON{"status": rule.Status}
		if rule.HasText {
			entry["text"] = rule.Text
		}
		if rule.HasInt {
			entry["integer"] = rule.Integer
		}
		if rule.HasBool {
			entry["boolean"] = rule.Boolean
		}
		if rule.SourceRef != "" {
			entry["source_ref"] = rule.SourceRef
		}
		out[key] = entry
	}
	return out
}
