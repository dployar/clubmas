package legal

import (
	"errors"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services/legalacceptance"
	"app/services/representation"
	"app/services/tenancy"
)

// AcceptForm es la solicitud de aceptación o consentimiento.
type AcceptForm struct {
	DocumentID          string  `json:"document_id"`
	Version             string  `json:"version"`
	EventType           string  `json:"event_type"`
	PresentedTextSHA256 string  `json:"presented_text_sha256"`
	Representation      string  `json:"representation_capacity"`
	ConsentScope        *string `json:"consent_scope"`
	AcceptanceMethod    string  `json:"acceptance_method"`
	IdempotencyKey      *string `json:"idempotency_key"`
}

func (f *AcceptForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.DocumentID, rule.Required, rule.Max(32)),
		rule.Field(&f.EventType, rule.Required, rule.Max(48)),
		rule.Field(&f.PresentedTextSHA256, rule.Required, rule.Min(64), rule.Max(64)),
		rule.Field(&f.Version, rule.Max(40)),
		rule.Field(&f.Representation, rule.Max(40)),
		rule.Field(&f.AcceptanceMethod, rule.Max(40)),
	)
}

// WithdrawForm solicita el retiro de un consentimiento.
type WithdrawForm struct {
	IdempotencyKey *string `json:"idempotency_key"`
}

func (f *WithdrawForm) Rules() validation.Rules {
	return validation.For(f)
}

type actorContext struct {
	User         *models.User
	OrgID        *int64
	MerchantID   *int64
	Role         *string
	Capacity     string
	TabletTenant bool
}

func resolveActor(r *web.Request) (*actorContext, error) {
	user := models.CurrentUser(r.Context())
	if user == nil {
		return nil, errors.New("usuario no autenticado")
	}
	ctx := &actorContext{User: user, Capacity: models.CapacityNone}
	org, orgErr := tenancy.CurrentOrganization(r, user)
	if orgErr == nil {
		orgID := org.ID
		ctx.OrgID = &orgID
		ok, err := tenancy.HasRoleInOrganization(r.Context(), user.ID, org.ID, "org_admin")
		if err != nil {
			return nil, err
		}
		if ok {
			role := "org_admin"
			ctx.Role = &role
		}
		ctx.TabletTenant = true
		return ctx, nil
	}
	merchant, merchantErr := tenancy.CurrentMerchant(r, user)
	if merchantErr == nil {
		merchantID := merchant.ID
		ctx.MerchantID = &merchantID
		ok, err := tenancy.HasRoleInMerchant(r.Context(), user.ID, merchant.ID, "merchant_admin")
		if err != nil {
			return nil, err
		}
		if ok {
			role := "merchant_admin"
			ctx.Role = &role
		}
		ctx.TabletTenant = true
		return ctx, nil
	}
	if !db.IsNotFound(orgErr) && !db.IsNotFound(merchantErr) {
		return nil, orgErr
	}
	return ctx, nil
}

func eventAllowedForActor(eventType string, actor *actorContext) bool {
	if !actor.TabletTenant {
		return false
	}
	switch eventType {
	case models.EventMerchantAgreement:
		return actor.MerchantID != nil
	case models.EventContractualTerms, models.EventSubscriptionContract, models.EventContractualReacceptance:
		return actor.OrgID != nil
	case models.EventPrivacyNotice, models.EventSpecificProcessingConsent,
		models.EventMarketingConsent, models.EventCookieConsent:
		return actor.OrgID != nil || actor.MerchantID != nil
	default:
		return false
	}
}

func errorStatus(err error) int {
	switch {
	case errors.Is(err, legalacceptance.ErrDocumentNotFound),
		errors.Is(err, legalacceptance.ErrConsentNotFound):
		return http.StatusNotFound
	case errors.Is(err, legalacceptance.ErrRepresentation),
		errors.Is(err, legalacceptance.ErrTenantMismatch),
		errors.Is(err, legalacceptance.ErrExportUnauthorized):
		return http.StatusForbidden
	case errors.Is(err, legalacceptance.ErrConsentNotActive),
		errors.Is(err, legalacceptance.ErrContractualDuplicate):
		return http.StatusConflict
	case errors.Is(err, legalacceptance.ErrHashMismatch),
		errors.Is(err, legalacceptance.ErrInvalidEvent),
		errors.Is(err, legalacceptance.ErrIdempotencyConflict),
		errors.Is(err, legalacceptance.ErrConsentNotRequired):
		return http.StatusUnprocessableEntity
	case errors.Is(err, legalacceptance.ErrDocumentIntegrity),
		errors.Is(err, legalacceptance.ErrChainBroken),
		errors.Is(err, legalacceptance.ErrExportUnavailable):
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}

// Accept registra una aceptación o consentimiento derivando el tenant del rol.
func Accept(r *web.Request) *web.Response {
	actor, err := resolveActor(r)
	if err != nil {
		return web.Abortf(http.StatusForbidden, "Contexto institucional no disponible.")
	}
	form, err := r.Validate[AcceptForm]()
	if err != nil {
		return web.Fail(err)
	}
	if !eventAllowedForActor(form.EventType, actor) {
		return web.Abortf(http.StatusForbidden, "Tipo de evento no permitido en este contexto.")
	}

	capacity := models.CapacityNone
	if form.EventType == models.EventContractualTerms ||
		form.EventType == models.EventSubscriptionContract ||
		form.EventType == models.EventContractualReacceptance ||
		form.EventType == models.EventMerchantAgreement {
		authorized, authErr := representation.HasActive(r.Context(), actor.User.ID, actor.OrgID, actor.MerchantID, form.EventType, date.Now(r))
		if authErr != nil {
			return web.Fail(authErr)
		}
		if authorized {
			capacity = models.CapacityAuthorizedRepresentative
		}
	}

	event, idempotent, err := legalacceptance.Record(r.Context(), legalacceptance.RecordInput{
		DocumentID:          form.DocumentID,
		Version:             form.Version,
		EventType:           form.EventType,
		PresentedTextSHA256: form.PresentedTextSHA256,
		ActorUserID:         &actor.User.ID,
		OrganizationID:      actor.OrgID,
		MerchantID:          actor.MerchantID,
		RoleAtEvent:         actor.Role,
		Representation:      capacity,
		ConsentScope:        form.ConsentScope,
		AcceptanceMethod:    form.AcceptanceMethod,
		IdempotencyKey:      form.IdempotencyKey,
		IP:                  r.IP(),
		UserAgent:           r.Header.Get("User-Agent"),
	})
	if err != nil {
		return web.Abortf(errorStatus(err), "%s", err.Error())
	}
	status := http.StatusCreated
	if idempotent {
		status = http.StatusOK
	}
	return web.JSON(event).WithStatus(status)
}

// Withdraw registra el retiro de un consentimiento sin borrar el historial.
func Withdraw(r *web.Request) *web.Response {
	actor, err := resolveActor(r)
	if err != nil {
		return web.Abortf(http.StatusForbidden, "Contexto institucional no disponible.")
	}
	form, err := r.Validate[WithdrawForm]()
	if err != nil {
		return web.Fail(err)
	}
	event, idempotent, err := legalacceptance.Withdraw(r.Context(), legalacceptance.WithdrawInput{
		ConsentEventID: idFromRoute(r, "event"),
		ActorUserID:    &actor.User.ID,
		OrganizationID: actor.OrgID,
		MerchantID:     actor.MerchantID,
		IdempotencyKey: form.IdempotencyKey,
		IP:             r.IP(),
		UserAgent:      r.Header.Get("User-Agent"),
	})
	if err != nil {
		return web.Abortf(errorStatus(err), "%s", err.Error())
	}
	status := http.StatusCreated
	if idempotent {
		status = http.StatusOK
	}
	return web.JSON(event).WithStatus(status)
}

// History devuelve el historial del tenant derivado del usuario, nunca de un
// identificador enviado por el cliente.
func History(r *web.Request) *web.Response {
	actor, err := resolveActor(r)
	if err != nil || !actor.TabletTenant {
		return web.Abortf(http.StatusForbidden, "Contexto institucional no disponible.")
	}
	query := model.Query[models.LegalAcceptanceEvent]().OrderByDesc("id")
	if actor.OrgID != nil {
		query = query.WhereEq("organization_id", *actor.OrgID)
	} else {
		query = query.WhereEq("merchant_id", *actor.MerchantID)
	}
	if actor.Role == nil {
		// Sin rol administrativo, solo el propio historial; nunca evidencia de
		// otros miembros del tenant.
		query = query.WhereEq("actor_user_id", actor.User.ID)
	} else {
		actorID := actor.User.ID
		if err := tenancy.Write(r.Context(), &actorID, "legal.evidence.history.viewed",
			"legal_acceptance_event", 0, map[string]any{
				"organization_id": int64Value(actor.OrgID),
				"merchant_id":     int64Value(actor.MerchantID),
			}, legalacceptance.TruncateIPValue(r.IP())); err != nil {
			return web.Fail(err)
		}
	}
	events, err := query.Get(r.Context())
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(events)
}

func int64Value(v *int64) int64 {
	if v == nil {
		return 0
	}
	return *v
}

func idFromRoute(r *web.Request, field string) int64 {
	id, err := r.PathInt(field)
	if err != nil {
		return 0
	}
	return id
}
