package routes

import (
	"net/http"

	goauth "go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	adminhandlers "app/handlers/admin"
	authhandlers "app/handlers/auth"
	"app/handlers/welcome"
	appmiddleware "app/middleware"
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

	admin := route.
		Middleware(goauth.Authenticate{}, goauth.RequireVerifiedEmail{}, web.MiddlewareFunc(appmiddleware.Superadmin)).
		Prefix("/admin").
		Name("admin.")

	admin.Get("", adminhandlers.MerchantsIndex).Name("home")

	admin.Get("/comercios", adminhandlers.MerchantsIndex).Name("merchants.index")
	admin.Get("/comercios/crear", adminhandlers.MerchantsCreate).Name("merchants.create")
	admin.Post("/comercios", adminhandlers.MerchantsStore).Name("merchants.store")
	admin.Get("/comercios/{merchant}", adminhandlers.MerchantsShow).Name("merchants.show")
	admin.Get("/comercios/{merchant}/editar", adminhandlers.MerchantsEdit).Name("merchants.edit")
	admin.Put("/comercios/{merchant}", adminhandlers.MerchantsUpdate).Name("merchants.update")

	admin.Post("/comercios/{merchant}/sucursales", adminhandlers.BranchesStore).Name("branches.store")
	admin.Put("/comercios/{merchant}/sucursales/{branch}", adminhandlers.BranchesUpdate).Name("branches.update")
	admin.Delete("/comercios/{merchant}/sucursales/{branch}", adminhandlers.BranchesDestroy).Name("branches.destroy")

	admin.Post("/comercios/{merchant}/usuarios", adminhandlers.MerchantUsersStore).Name("merchant-users.store")
	admin.Delete("/comercios/{merchant}/usuarios/{user}", adminhandlers.MerchantUsersDestroy).Name("merchant-users.destroy")

	admin.Get("/categorias", adminhandlers.CategoriesIndex).Name("categories.index")
	admin.Post("/categorias", adminhandlers.CategoriesStore).Name("categories.store")
	admin.Put("/categorias/{category}", adminhandlers.CategoriesUpdate).Name("categories.update")
	admin.Delete("/categorias/{category}", adminhandlers.CategoriesDestroy).Name("categories.destroy")

	admin.Get("/beneficios", adminhandlers.BenefitsIndex).Name("benefits.index")
	admin.Get("/beneficios/{benefit}", adminhandlers.BenefitsShow).Name("benefits.show")
	admin.Post("/beneficios/{benefit}/aprobar", adminhandlers.BenefitsApprove).Name("benefits.approve")
	admin.Post("/beneficios/{benefit}/rechazar", adminhandlers.BenefitsReject).Name("benefits.reject")
	admin.Post("/beneficios/{benefit}/suspender", adminhandlers.BenefitsSuspend).Name("benefits.suspend")
	admin.Post("/beneficios/{benefit}/reactivar", adminhandlers.BenefitsReactivate).Name("benefits.reactivate")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
