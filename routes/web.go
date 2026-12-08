package routes

import (
	"net/http"

	goauth "go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	authhandlers "app/handlers/auth"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show).Name("home")

	route.Middleware(goauth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/ingresar", authhandlers.Create).Name("login")
		route.Post("/ingresar", authhandlers.Store)

		route.Get("/recuperar-contrasena", authhandlers.ShowForgotPassword).Name("password.request")
		route.Post("/recuperar-contrasena", authhandlers.SendResetLink)

		route.Get("/restablecer-contrasena/{token}", authhandlers.ShowResetPassword).Name("password.reset")
		route.Post("/restablecer-contrasena", authhandlers.ResetPassword)

		route.Get("/registro/{token}", authhandlers.ShowRegistration).Name("register.invitation")
		route.Post("/registro", authhandlers.StoreRegistration).Name("register.store")
	})

	route.Middleware(goauth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/salir", authhandlers.Destroy)

		route.Get("/verificar-correo", authhandlers.Notice).Name("verification.notice")
		route.Post("/reenviar-verificacion", authhandlers.Resend).Name("verification.send").
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-resend"))
		route.Get("/verificar-correo/{id}/{hash}", authhandlers.Verify).Name("verification.verify").
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-verify"))
	})

	route.Middleware(goauth.Authenticate{}, goauth.RequireVerifiedEmail{}).Group(func(route *routing.Router) {
		route.Get("/app/perfil", authhandlers.ShowProfile)
		route.Put("/app/perfil", authhandlers.UpdateProfileHandler)
		route.Put("/app/perfil/contrasena", authhandlers.UpdatePasswordHandler)
		route.Post("/app/sesiones/{session}/cerrar", authhandlers.DestroySession)
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
