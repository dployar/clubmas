package middleware

import (
	"os"

	"go.laravel.com/head"
	"go.laravel.com/web"
)

// VerificationMeta añade las metas de verificación de buscadores solo cuando
// el propietario configuró el token correspondiente.
func VerificationMeta(r *web.Request, next web.Next) *web.Response {
	meta := map[string]string{}
	if token := os.Getenv("GOOGLE_SITE_VERIFICATION"); token != "" {
		meta["google-site-verification"] = token
	}
	if token := os.Getenv("BING_SITE_VERIFICATION"); token != "" {
		meta["msvalidate.01"] = token
	}
	if len(meta) > 0 {
		head.Merge(r, head.Head{Meta: meta})
	}

	return next(r)
}
