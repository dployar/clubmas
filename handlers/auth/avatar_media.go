package auth

import (
	"errors"
	"net/http"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services"
	"app/services/avatars"
	"app/services/tenancy"
)

// AvatarMedia entrega un avatar privado solo a usuarios autorizados. La imagen
// se obtiene del almacén o de Cloudinary mediante URL firmada y nunca se
// expone la URL original ni el public_id al cliente.
func AvatarMedia(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())
	if user == nil {
		return web.Abort(http.StatusUnauthorized)
	}

	kind := r.PathValue("kind")
	size := avatars.Size(r.PathValue("size"))
	switch size {
	case avatars.SizeSmall, avatars.SizeMedium, avatars.SizeLarge:
	default:
		return web.Abort(http.StatusNotFound)
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}

	var publicID string
	switch kind {
	case string(avatars.KindUser):
		targetUser, err := model.Query[models.User]().Find(r, id)
		if err != nil {
			if db.IsNotFound(err) {
				return web.Abort(http.StatusNotFound)
			}
			return web.Fail(err)
		}
		if !canViewUserAvatar(user, targetUser.ID) {
			return web.Abort(http.StatusForbidden)
		}
		publicID = avatars.PublicIDOf(targetUser.AvatarPublicID)
	case string(avatars.KindOrganization):
		organization, err := model.Query[models.Organization]().Find(r, id)
		if err != nil {
			if db.IsNotFound(err) {
				return web.Abort(http.StatusNotFound)
			}
			return web.Fail(err)
		}
		allowed, err := canViewOrganizationAvatar(r, user, organization.ID)
		if err != nil {
			return web.Fail(err)
		}
		if !allowed {
			return web.Abort(http.StatusForbidden)
		}
		publicID = avatars.PublicIDOf(organization.AvatarPublicID)
	default:
		return web.Abort(http.StatusNotFound)
	}
	if publicID == "" {
		return web.Abort(http.StatusNotFound)
	}

	data, contentType, err := services.From(r).Avatars().FetchAvatar(r, publicID, size)
	if err != nil {
		if errors.Is(err, avatars.ErrMediaNotFound) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Abort(http.StatusBadGateway)
	}

	response := web.Text("")
	response.Header.Set("Content-Type", contentType)
	response.Header.Set("Cache-Control", "private, max-age=300")
	response.Header.Set("Vary", "Cookie")
	response.Header.Set("X-Content-Type-Options", "nosniff")
	response.Body = data
	return response
}

func canViewUserAvatar(current *models.User, targetUserID int64) bool {
	if current == nil {
		return false
	}
	return current.IsSuperadmin || current.ID == targetUserID
}

func canViewOrganizationAvatar(r *web.Request, current *models.User, organizationID int64) (bool, error) {
	if current == nil {
		return false, nil
	}
	if current.IsSuperadmin {
		return true, nil
	}
	hasRole, err := tenancy.HasRoleInOrganization(r.Context(), current.ID, organizationID, "org_admin")
	if err != nil {
		return false, err
	}
	if hasRole {
		return true, nil
	}
	membership, err := model.Query[models.OrganizationMembership]().
		WhereEq("organization_id", organizationID).
		WhereEq("email", current.Email).
		WhereEq("status", models.MembershipActive).
		Exists(r.Context())
	if err != nil {
		return false, err
	}
	return membership, nil
}
