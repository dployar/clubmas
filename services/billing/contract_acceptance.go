package billing

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

const subscriptionContractSlug = "contrato-suscripcion"

// requireSubscriptionAcceptance is called while the subscription is locked.
// The representation lock serializes activation with revocation of the grant.
func requireSubscriptionAcceptance(ctx context.Context, sub *models.Subscription, after *time.Time, at time.Time) (*models.LegalAcceptanceEvent, error) {
	query := model.Query[models.LegalAcceptanceEvent]().
		WhereEq("organization_id", sub.OrganizationID).
		WhereEq("event_type", models.EventSubscriptionContract).
		WhereEq("representation_capacity", models.CapacityAuthorizedRepresentative).
		WhereLe("occurred_at", at)
	if after != nil {
		query = query.WhereGt("occurred_at", *after)
	}
	events, err := query.OrderByDesc("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, event := range events {
		if event.ActorUserID == nil {
			continue
		}
		doc, err := model.Query[models.LegalDocumentVersion]().Find(ctx, event.DocumentVersionID)
		if err != nil {
			return nil, err
		}
		if doc.Slug != subscriptionContractSlug || !doc.IsEffective(event.OccurredAt) ||
			!doc.IsEffective(at) || doc.SHA256 != event.PresentedTextSHA256 {
			continue
		}
		_, err = model.Query[models.ContractualRepresentation]().
			WhereEq("organization_id", sub.OrganizationID).WhereEq("user_id", *event.ActorUserID).
			WhereIn("scope", []string{"contractual", models.EventSubscriptionContract}).
			WhereNull("revoked_at").WhereLe("granted_at", event.OccurredAt).LockForUpdate().First(ctx)
		if db.IsNotFound(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		return &event, nil
	}
	return nil, ErrInvalidTransition
}
