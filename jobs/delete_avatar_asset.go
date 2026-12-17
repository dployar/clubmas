package jobs

import (
	"context"

	"app/services"
)

// DeleteAvatarAsset reintenta la eliminación de un avatar pendiente.
type DeleteAvatarAsset struct {
	PublicID string `json:"public_id"`
}

func (j DeleteAvatarAsset) Handle(ctx context.Context) error {
	return services.From(ctx).Avatars().RetryCleanup(ctx, j.PublicID)
}
