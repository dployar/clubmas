package routes

import (
	"net/http"

	goauth "go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/head"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	adminhandlers "app/handlers/admin"
	authhandlers "app/handlers/auth"
	beneficiaryhandlers "app/handlers/beneficiary"
	merchanthandlers "app/handlers/merchant"
	orghandlers "app/handlers/organization"
	publichandlers "app/handlers/public"
	appmiddleware "app/middleware"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", publichandlers.Home).Name("home")

	route.Get("/comercios/{merchant}", publichandlers.MerchantShow).Name("public.merchants.show")
	route.Get("/beneficios/{benefit}", publichandlers.BenefitShow).Name("public.benefits.show")
	route.Get("/sitemap.xml", publichandlers.Sitemap).Name("public.sitemap")
	route.Get("/robots.txt", publichandlers.Robots).Name("public.robots")
	route.Post("/solicitud", publichandlers.LeadsStore).Name("public.leads.store").
		Middleware(middleware.ThrottlePerMinute(6).WithBucket("commercial-leads"))
	route.Post("/solicitar-demo", publichandlers.LeadsStore).Name("public.leads.demo").
		Middleware(middleware.ThrottlePerMinute(6).WithBucket("commercial-leads"))

	route.Get("/afiliar/{token}", orghandlers.EnrollmentShow).Name("enrollment.show")
	route.Post("/afiliar/{token}", orghandlers.EnrollmentStore).Name("enrollment.store")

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

	route.Middleware(goauth.Authenticate{}, goauth.RequireVerifiedEmail{}, web.MiddlewareFunc(appmiddleware.ActiveMembership)).
		WithHead(head.Head{Robots: "noindex, nofollow"}).
		Group(func(route *routing.Router) {
			route.Get("/app", beneficiaryhandlers.Home).Name("beneficiary.home")
			route.Get("/app/beneficios", beneficiaryhandlers.BenefitsIndex).Name("beneficiary.benefits.index")
			route.Get("/app/beneficios/{benefit}", beneficiaryhandlers.BenefitsShow).Name("beneficiary.benefits.show")
			route.Get("/app/comercios/{merchant}", beneficiaryhandlers.MerchantsShow).Name("beneficiary.merchants.show")
			route.Get("/app/favoritos", beneficiaryhandlers.FavoritesIndex).Name("beneficiary.favorites.index")
			route.Post("/app/favoritos/{benefit}", beneficiaryhandlers.FavoritesStore).Name("beneficiary.favorites.store")
			route.Delete("/app/favoritos/{benefit}", beneficiaryhandlers.FavoritesDestroy).Name("beneficiary.favorites.destroy")

			route.Post("/app/beneficios/{benefit}/obtener", beneficiaryhandlers.CouponsIssue).Name("beneficiary.coupons.issue")
			route.Get("/app/cupones", beneficiaryhandlers.CouponsIndex).Name("beneficiary.coupons.index")
			route.Get("/app/cupones/{coupon}", beneficiaryhandlers.CouponsShow).Name("beneficiary.coupons.show")
			route.Get("/app/cupones/{coupon}/qr", beneficiaryhandlers.CouponsQR).Name("beneficiary.coupons.qr")
			route.Post("/app/cupones/{coupon}/cancelar", beneficiaryhandlers.CouponsCancel).Name("beneficiary.coupons.cancel")

			route.Get("/app/perfil", authhandlers.ShowProfile)
			route.Put("/app/perfil", authhandlers.UpdateProfileHandler)
			route.Put("/app/perfil/contrasena", authhandlers.UpdatePasswordHandler)
			route.Post("/app/sesiones/{session}/cerrar", authhandlers.DestroySession)
		})

	organization := route.
		Middleware(goauth.Authenticate{}, goauth.RequireVerifiedEmail{}).
		WithHead(head.Head{Robots: "noindex, nofollow"}).
		Prefix("/empresa").
		Name("organization.")

	organization.Get("", orghandlers.Dashboard).Name("dashboard")

	organization.Get("/beneficiarios", orghandlers.MembersIndex).Name("members.index")
	organization.Get("/beneficiarios/exportar", orghandlers.MembersExport).Name("members.export")
	organization.Get("/beneficiarios/importar", orghandlers.ImportsCreate).Name("members.import")
	organization.Post("/beneficiarios/importar", orghandlers.ImportsStore).Name("members.import.store")
	organization.Post("/beneficiarios/importar/{preview}/confirmar", orghandlers.ImportsConfirm).Name("members.import.confirm")
	organization.Post("/beneficiarios/baja-masiva", orghandlers.MembersBulkDeactivate).Name("members.bulk-deactivate")
	organization.Post("/beneficiarios/{membership}/suspender", orghandlers.MembersSuspend).Name("members.suspend")
	organization.Post("/beneficiarios/{membership}/activar", orghandlers.MembersActivate).Name("members.activate")
	organization.Post("/beneficiarios/{membership}/desactivar", orghandlers.MembersDeactivate).Name("members.deactivate")

	organization.Get("/invitaciones", orghandlers.InvitationsIndex).Name("invitations.index")
	organization.Get("/invitaciones/crear", orghandlers.InvitationsCreate).Name("invitations.create")
	organization.Post("/invitaciones", orghandlers.InvitationsStore).Name("invitations.store")

	organization.Get("/solicitudes", orghandlers.EnrollmentRequests).Name("enrollment.requests")
	organization.Post("/solicitudes/{enrollment}/aprobar", orghandlers.EnrollmentApprove).Name("enrollment.approve")
	organization.Post("/solicitudes/{enrollment}/rechazar", orghandlers.EnrollmentReject).Name("enrollment.reject")

	organization.Get("/suscripcion", orghandlers.Subscription).Name("subscription")
	organization.Get("/informes", orghandlers.Reports).Name("reports")

	merchantPortal := route.
		Middleware(goauth.Authenticate{}, goauth.RequireVerifiedEmail{}, web.MiddlewareFunc(appmiddleware.MerchantMember)).
		WithHead(head.Head{Robots: "noindex, nofollow"}).
		Prefix("/comercio").
		Name("merchant.")

	merchantPortal.Get("", merchanthandlers.Dashboard).Name("dashboard")
	merchantPortal.Get("/cupones", merchanthandlers.CouponsScan).Name("coupons.scan")
	merchantPortal.Post("/cupones/validar", merchanthandlers.CouponsValidate).Name("coupons.validate")
	merchantPortal.Post("/cupones/canjear", merchanthandlers.CouponsRedeem).Name("coupons.redeem")

	merchantPortal.Get("/beneficios", merchanthandlers.BenefitsIndex).Name("benefits.index")
	merchantPortal.Get("/beneficios/crear", merchanthandlers.BenefitsCreate).Name("benefits.create")
	merchantPortal.Post("/beneficios", merchanthandlers.BenefitsStore).Name("benefits.store")
	merchantPortal.Get("/beneficios/{benefit}/editar", merchanthandlers.BenefitsEdit).Name("benefits.edit")
	merchantPortal.Put("/beneficios/{benefit}", merchanthandlers.BenefitsUpdate).Name("benefits.update")
	merchantPortal.Post("/beneficios/{benefit}/suspender", merchanthandlers.BenefitsSuspend).Name("benefits.suspend")

	merchantPortal.Get("/perfil", merchanthandlers.ProfileShow).Name("profile")
	merchantPortal.Put("/perfil", merchanthandlers.ProfileUpdate).Name("profile.update")
	merchantPortal.Get("/sucursales", merchanthandlers.BranchesIndex).Name("branches.index")
	merchantPortal.Post("/sucursales", merchanthandlers.BranchesStore).Name("branches.store")
	merchantPortal.Put("/sucursales/{branch}", merchanthandlers.BranchesUpdate).Name("branches.update")
	merchantPortal.Delete("/sucursales/{branch}", merchanthandlers.BranchesDestroy).Name("branches.destroy")
	merchantPortal.Post("/operadores", merchanthandlers.OperatorsStore).Name("operators.store")
	merchantPortal.Delete("/operadores/{operator}", merchanthandlers.OperatorsDestroy).Name("operators.destroy")

	admin := route.
		Middleware(goauth.Authenticate{}, goauth.RequireVerifiedEmail{}, web.MiddlewareFunc(appmiddleware.Superadmin)).
		WithHead(head.Head{Robots: "noindex, nofollow"}).
		Prefix("/admin").
		Name("admin.")

	admin.Get("", adminhandlers.Dashboard).Name("home")

	admin.Get("/solicitudes", adminhandlers.LeadsIndex).Name("leads.index")
	admin.Post("/solicitudes/{lead}/aprobar", adminhandlers.LeadsApprove).Name("leads.approve")
	admin.Post("/solicitudes/{lead}/rechazar", adminhandlers.LeadsReject).Name("leads.reject")

	admin.Get("/contenido", adminhandlers.ContentShow).Name("content")
	admin.Put("/contenido", adminhandlers.ContentUpdate).Name("content.update")

	admin.Get("/suscripciones", adminhandlers.SubscriptionsIndex).Name("subscriptions")
	admin.Post("/suscripciones/{organization}/prueba", adminhandlers.SubscriptionsEnable).Name("subscriptions.trial")
	admin.Post("/suscripciones/{organization}/aceptar", adminhandlers.SubscriptionsAccept).Name("subscriptions.accept")
	admin.Post("/suscripciones/{organization}/suspender", adminhandlers.SubscriptionsSuspend).Name("subscriptions.suspend")
	admin.Post("/suscripciones/{organization}/cancelar", adminhandlers.SubscriptionsCancel).Name("subscriptions.cancel")
	admin.Post("/suscripciones/{organization}/tarifas", adminhandlers.PricingStore).Name("pricing.store")

	admin.Get("/facturacion", adminhandlers.BillingIndex).Name("billing")
	admin.Post("/facturacion/{record}/pagos", adminhandlers.PaymentsStore).Name("payments.store")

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
