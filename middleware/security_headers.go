package middleware

import "go.laravel.com/web"

// SecurityHeaders añade las cabeceras de seguridad exigidas a la superficie
// pública sin debilitar las que ya aplica el framework.
type SecurityHeaders struct{}

const contentSecurityPolicyReportOnly = "default-src 'self'; script-src 'self' https://www.googletagmanager.com; style-src 'self' 'unsafe-inline' https://fonts.bunny.net; font-src 'self' https://fonts.bunny.net; img-src 'self' data:; connect-src 'self' https://www.google-analytics.com https://region1.google-analytics.com; frame-ancestors 'self'; base-uri 'self'; form-action 'self'; object-src 'none'"

// Handle aplica HSTS solo sobre HTTPS y no habilita includeSubDomains.
func (SecurityHeaders) Handle(r *web.Request, next web.Next) *web.Response {
	response := next(r)

	if r.IsSecure() {
		response.Header.Set("Strict-Transport-Security", "max-age=31536000")
	}
	response.Header.Set("Referrer-Policy", "strict-origin-when-cross-origin")
	response.Header.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=(), usb=()")
	response.Header.Set("Content-Security-Policy-Report-Only", contentSecurityPolicyReportOnly)

	return response
}
