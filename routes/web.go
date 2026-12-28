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
	legalhandlers "app/handlers/legal"
	merchanthandlers "app/handlers/merchant"
	orghandlers "app/handlers/organization"
	publichandlers "app/handlers/public"
	appmiddleware "app/middleware"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", publichandlers.Home).Name("home")

	route.Get("/merchants/{merchant}", publichandlers.MerchantShow).Name("public.merchants.show")
	route.Get("/benefits/{benefit}", publichandlers.BenefitShow).Name("public.benefits.show")
	route.Get("/empresas", publichandlers.Empresas).Name("public.empresas")
	route.Get("/comercios", publichandlers.Comercios).Name("public.comercios")
	route.Get("/colaboradores", publichandlers.Colaboradores).Name("public.colaboradores")
	route.Get("/precios", publichandlers.Precios).Name("public.pricing")
	route.Get("/preguntas-frecuentes", publichandlers.FAQ).Name("public.faq")
	route.Get("/contacto", publichandlers.Contact).Name("public.contact")
	route.Get("/privacidad", publichandlers.Privacy).Name("public.privacy")
	route.Get("/terminos", publichandlers.Terms).Name("public.terms")
	route.Get("/recursos", publichandlers.ResourcesIndex).Name("public.resources.index")
	route.Get("/recursos/{slug}", publichandlers.ResourceShow).Name("public.resources.show")
	route.Get("/llms.txt", publichandlers.LlmsTxt).Name("public.llms")
	route.Get("/sitemap.xml", publichandlers.Sitemap).Name("public.sitemap")
	route.Get("/robots.txt", publichandlers.Robots).Name("public.robots")
	route.Post("/demo-request", publichandlers.LeadsStore).Name("public.leads.store").
		Middleware(middleware.ThrottlePerMinute(6).WithBucket("commercial-leads"))
	route.Post("/request-demo", publichandlers.LeadsStore).Name("public.leads.demo").
		Middleware(middleware.ThrottlePerMinute(6).WithBucket("commercial-leads"))

	route.Get("/enroll/{token}", orghandlers.EnrollmentShow).Name("enrollment.show").
		WithHead(head.Head{Robots: "noindex, nofollow"})
	route.Post("/enroll/{token}", orghandlers.EnrollmentStore).Name("enrollment.store").
		WithHead(head.Head{Robots: "noindex, nofollow"})

	route.Middleware(web.MiddlewareFunc(appmiddleware.RedirectAuthenticated)).
		WithHead(head.Head{Robots: "noindex, nofollow"}).
		Group(func(route *routing.Router) {
			route.Get("/login", authhandlers.Create).Name("login")
			route.Post("/login", authhandlers.Store)

			route.Get("/forgot-password", authhandlers.ShowForgotPassword).Name("password.request")
			route.Post("/forgot-password", authhandlers.SendResetLink)

			route.Get("/reset-password/{token}", authhandlers.ShowResetPassword).Name("password.reset")
			route.Post("/reset-password", authhandlers.ResetPassword)

			route.Get("/register", authhandlers.ShowRegister).Name("register")
			route.Get("/register/{token}", authhandlers.ShowRegistration).Name("register.invitation")
			route.Post("/register", authhandlers.StoreRegistration).Name("register.store")
		})

	route.Middleware(goauth.Authenticate{}).
		WithHead(head.Head{Robots: "noindex, nofollow"}).
		Group(func(route *routing.Router) {
			route.Post("/logout", authhandlers.Destroy)

			route.Get("/verify-email", authhandlers.Notice).Name("verification.notice")
			route.Post("/email/verification-notification", authhandlers.Resend).Name("verification.send").
				Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-resend"))
			route.Get("/verify-email/{id}/{hash}", authhandlers.Verify).Name("verification.verify").
				Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-verify"))
		})

	route.Middleware(goauth.Authenticate{}, goauth.RequireVerifiedEmail{}).
		WithHead(head.Head{Robots: "noindex, nofollow"}).
		Group(func(route *routing.Router) {
			route.Get("/media/avatars/{kind}/{id}/{size}", authhandlers.AvatarMedia).Name("avatars.media").
				Middleware(middleware.ThrottlePerMinute(120).WithBucket("avatar-media"))
		})

	legal := route.
		Middleware(goauth.Authenticate{}, goauth.RequireVerifiedEmail{}).
		WithHead(head.Head{Robots: "noindex, nofollow"}).
		Prefix("/legal").
		Name("legal.")

	legal.Get("/consents", legalhandlers.ConsentCenterPage).Name("consents.page")
	legal.Get("/documents/{documentId}", legalhandlers.AcceptPage).Name("documents.page")
	legal.Get("/documents/{documentId}/current", legalhandlers.DocumentCurrent).Name("documents.current")
	legal.Get("/acceptances/history", legalhandlers.History).Name("acceptances.history")
	legal.Post("/acceptances", legalhandlers.Accept).Name("acceptances.store")
	legal.Post("/consents/{event}/withdraw", legalhandlers.Withdraw).Name("consents.withdraw")
	legal.Post("/acceptances/export", legalhandlers.ExportCreate).Name("acceptances.export")
	legal.Get("/acceptances/exports/{export}/download", legalhandlers.ExportDownload).Name("acceptances.download")

	route.Middleware(goauth.Authenticate{}, goauth.RequireVerifiedEmail{}, web.MiddlewareFunc(appmiddleware.ActiveMembership)).
		WithHead(head.Head{Robots: "noindex, nofollow"}).
		Group(func(route *routing.Router) {
			// Los cupones ya emitidos y el perfil siguen accesibles aunque la
			// suscripción de la institución esté vencida.
			route.Get("/app/coupons", beneficiaryhandlers.CouponsIndex).Name("beneficiary.coupons.index")
			route.Get("/app/coupons/{coupon}", beneficiaryhandlers.CouponsShow).Name("beneficiary.coupons.show")
			route.Get("/app/coupons/{coupon}/qr", beneficiaryhandlers.CouponsQR).Name("beneficiary.coupons.qr")
			route.Get("/app/coupons/{coupon}/voucher.pdf", beneficiaryhandlers.CouponsVoucher).Name("beneficiary.coupons.voucher")
			route.Post("/app/coupons/{coupon}/cancel", beneficiaryhandlers.CouponsCancel).Name("beneficiary.coupons.cancel")

			route.Get("/app/profile", authhandlers.ShowProfile)
			route.Put("/app/profile", authhandlers.UpdateProfileHandler)
			route.Post("/app/profile/avatar", authhandlers.AvatarStore)
			route.Delete("/app/profile/avatar", authhandlers.AvatarDestroy)
			route.Put("/app/profile/password", authhandlers.UpdatePasswordHandler)
			route.Post("/app/sessions/{session}/logout", authhandlers.DestroySession)

			route.Middleware(web.MiddlewareFunc(appmiddleware.SubscriptionActive)).
				Group(func(route *routing.Router) {
					route.Get("/app", beneficiaryhandlers.Home).Name("beneficiary.home")
					route.Get("/app/benefits", beneficiaryhandlers.BenefitsIndex).Name("beneficiary.benefits.index")
					route.Get("/app/benefits/{benefit}", beneficiaryhandlers.BenefitsShow).Name("beneficiary.benefits.show")
					route.Get("/app/merchants/{merchant}", beneficiaryhandlers.MerchantsShow).Name("beneficiary.merchants.show")
					route.Get("/app/favorites", beneficiaryhandlers.FavoritesIndex).Name("beneficiary.favorites.index")
					route.Post("/app/favorites/{benefit}", beneficiaryhandlers.FavoritesStore).Name("beneficiary.favorites.store")
					route.Delete("/app/favorites/{benefit}", beneficiaryhandlers.FavoritesDestroy).Name("beneficiary.favorites.destroy")

					route.Post("/app/benefits/{benefit}/claim", beneficiaryhandlers.CouponsIssue).Name("beneficiary.coupons.issue")
				})
		})

	organization := route.
		Middleware(goauth.Authenticate{}, goauth.RequireVerifiedEmail{}).
		WithHead(head.Head{Robots: "noindex, nofollow"}).
		Prefix("/organization").
		Name("organization.")

	organization.Get("", orghandlers.Dashboard).Name("dashboard")

	organization.Get("/members", orghandlers.MembersIndex).Name("members.index")
	organization.Get("/members/export", orghandlers.MembersExport).Name("members.export")
	organization.Get("/members/import", orghandlers.ImportsCreate).Name("members.import")
	organization.Post("/members/import", orghandlers.ImportsStore).Name("members.import.store")
	organization.Post("/members/import/{preview}/confirm", orghandlers.ImportsConfirm).Name("members.import.confirm")
	organization.Post("/members/bulk-deactivate", orghandlers.MembersBulkDeactivate).Name("members.bulk-deactivate")
	organization.Post("/members/{membership}/suspend", orghandlers.MembersSuspend).Name("members.suspend")
	organization.Post("/members/{membership}/activate", orghandlers.MembersActivate).Name("members.activate")
	organization.Post("/members/{membership}/deactivate", orghandlers.MembersDeactivate).Name("members.deactivate")

	organization.Get("/invitations", orghandlers.InvitationsIndex).Name("invitations.index")
	organization.Get("/invitations/create", orghandlers.InvitationsCreate).Name("invitations.create")
	organization.Post("/invitations", orghandlers.InvitationsStore).Name("invitations.store")
	organization.Post("/invitations/{invitation}/resend", orghandlers.InvitationsResend).Name("invitations.resend")

	organization.Get("/enrollment-requests", orghandlers.EnrollmentRequests).Name("enrollment.requests")
	organization.Post("/enrollment-requests/{enrollment}/approve", orghandlers.EnrollmentApprove).Name("enrollment.approve")
	organization.Post("/enrollment-requests/{enrollment}/reject", orghandlers.EnrollmentReject).Name("enrollment.reject")

	organization.Get("/subscription", orghandlers.Subscription).Name("subscription")
	organization.Post("/subscription/capacity/quote", orghandlers.SubscriptionQuoteCapacity).Name("subscription.capacity.quote")
	organization.Post("/subscription/capacity/expand", orghandlers.SubscriptionExpandCapacity).Name("subscription.capacity.expand")
	organization.Post("/subscription/capacity/reduce", orghandlers.SubscriptionReduceCapacity).Name("subscription.capacity.reduce")
	organization.Post("/subscription/cancel", orghandlers.SubscriptionRequestCancel).Name("subscription.cancel")
	organization.Post("/subscription/cancel/withdraw", orghandlers.SubscriptionWithdrawCancel).Name("subscription.cancel.withdraw")
	organization.Get("/reports", orghandlers.Reports).Name("reports")

	organization.Post("/avatar", orghandlers.AvatarStore).Name("avatar.store")
	organization.Delete("/avatar", orghandlers.AvatarDestroy).Name("avatar.destroy")

	merchantPortal := route.
		Middleware(goauth.Authenticate{}, goauth.RequireVerifiedEmail{}, web.MiddlewareFunc(appmiddleware.MerchantMember)).
		WithHead(head.Head{Robots: "noindex, nofollow"}).
		Prefix("/merchant").
		Name("merchant.")

	merchantPortal.Get("", merchanthandlers.Dashboard).Name("dashboard")
	merchantPortal.Get("/coupons", merchanthandlers.CouponsScan).Name("coupons.scan")
	merchantPortal.Get("/coupons/{coupon}", merchanthandlers.CouponsShow).Name("coupons.show")
	merchantPortal.Post("/coupons/validate", merchanthandlers.CouponsValidate).Name("coupons.validate")
	merchantPortal.Post("/coupons/redeem", merchanthandlers.CouponsRedeem).Name("coupons.redeem")

	merchantPortal.Get("/benefits", merchanthandlers.BenefitsIndex).Name("benefits.index")
	merchantPortal.Get("/benefits/create", merchanthandlers.BenefitsCreate).Name("benefits.create")
	merchantPortal.Post("/benefits", merchanthandlers.BenefitsStore).Name("benefits.store")
	merchantPortal.Get("/benefits/{benefit}/edit", merchanthandlers.BenefitsEdit).Name("benefits.edit")
	merchantPortal.Put("/benefits/{benefit}", merchanthandlers.BenefitsUpdate).Name("benefits.update")
	merchantPortal.Post("/benefits/{benefit}/suspend", merchanthandlers.BenefitsSuspend).Name("benefits.suspend")

	merchantPortal.Get("/profile", merchanthandlers.ProfileShow).Name("profile")
	merchantPortal.Put("/profile", merchanthandlers.ProfileUpdate).Name("profile.update")
	merchantPortal.Post("/avatar", merchanthandlers.AvatarStore).Name("avatar.store")
	merchantPortal.Delete("/avatar", merchanthandlers.AvatarDestroy).Name("avatar.destroy")
	merchantPortal.Get("/branches", merchanthandlers.BranchesIndex).Name("branches.index")
	merchantPortal.Post("/branches", merchanthandlers.BranchesStore).Name("branches.store")
	merchantPortal.Put("/branches/{branch}", merchanthandlers.BranchesUpdate).Name("branches.update")
	merchantPortal.Delete("/branches/{branch}", merchanthandlers.BranchesDestroy).Name("branches.destroy")
	merchantPortal.Post("/operators", merchanthandlers.OperatorsStore).Name("operators.store")
	merchantPortal.Delete("/operators/{operator}", merchanthandlers.OperatorsDestroy).Name("operators.destroy")

	admin := route.
		Middleware(goauth.Authenticate{}, goauth.RequireVerifiedEmail{}, web.MiddlewareFunc(appmiddleware.Superadmin)).
		WithHead(head.Head{Robots: "noindex, nofollow"}).
		Prefix("/admin").
		Name("admin.")

	admin.Get("", adminhandlers.Dashboard).Name("home")

	admin.Get("/leads", adminhandlers.LeadsIndex).Name("leads.index")
	admin.Post("/leads/{lead}/approve", adminhandlers.LeadsApprove).Name("leads.approve")
	admin.Post("/leads/{lead}/reject", adminhandlers.LeadsReject).Name("leads.reject")
	admin.Post("/leads/{lead}/status", adminhandlers.LeadsStatus).Name("leads.status")

	admin.Get("/content", adminhandlers.ContentShow).Name("content")
	admin.Put("/content", adminhandlers.ContentUpdate).Name("content.update")

	admin.Get("/subscriptions", adminhandlers.SubscriptionsIndex).Name("subscriptions")
	admin.Post("/subscriptions/{organization}/trial", adminhandlers.SubscriptionsEnable).Name("subscriptions.trial")
	admin.Post("/subscriptions/{organization}/accept", adminhandlers.SubscriptionsAccept).Name("subscriptions.accept")
	admin.Post("/subscriptions/{organization}/renew", adminhandlers.SubscriptionsRenew).Name("subscriptions.renew")
	admin.Post("/subscriptions/{organization}/reactivate", adminhandlers.SubscriptionsReactivate).Name("subscriptions.reactivate")
	admin.Post("/subscriptions/{organization}/suspend", adminhandlers.SubscriptionsSuspend).Name("subscriptions.suspend")
	admin.Post("/subscriptions/{organization}/cancel", adminhandlers.SubscriptionsCancel).Name("subscriptions.cancel")
	admin.Post("/subscriptions/{organization}/pricing", adminhandlers.PricingStore).Name("pricing.store")
	admin.Post("/subscriptions/{organization}/annual-payment", adminhandlers.SubscriptionsAnnualPayment).Name("subscriptions.annual-payment")
	admin.Post("/pricing", adminhandlers.PricingGlobalStore).Name("pricing.global.store")
	admin.Post("/pricing/{plan}/end", adminhandlers.PricingEnd).Name("pricing.end")
	admin.Get("/pricing/history", adminhandlers.PricingHistory).Name("pricing.history")

	admin.Get("/representations", adminhandlers.RepresentationsIndex).Name("representations.index")
	admin.Post("/representations", adminhandlers.RepresentationsStore).Name("representations.store")
	admin.Post("/representations/{representation}/revoke", adminhandlers.RepresentationsRevoke).Name("representations.revoke")

	admin.Get("/billing", adminhandlers.BillingIndex).Name("billing")
	admin.Get("/billing/rules", adminhandlers.BillingRulesIndex).Name("billing.rules")
	admin.Post("/billing/exports", adminhandlers.BillingExportCreate).Name("billing.exports.store")
	admin.Get("/billing/exports/{export}/download", adminhandlers.BillingExportDownload).Name("billing.exports.download")
	admin.Post("/billing/payments/{payment}/reconcile", adminhandlers.PaymentsReconcile).Name("payments.reconcile")
	admin.Post("/billing/payments/{payment}/reverse", adminhandlers.PaymentsReverse).Name("payments.reverse")
	admin.Post("/billing/{record}/payments", adminhandlers.PaymentsStore).Name("payments.store")
	admin.Post("/billing/{record}/adjustments", adminhandlers.AdjustmentsStore).Name("billing.adjustments.store")
	admin.Post("/billing/{record}/confirm", adminhandlers.BillingConfirm).Name("billing.confirm")

	admin.Get("/merchants", adminhandlers.MerchantsIndex).Name("merchants.index")
	admin.Get("/merchants/create", adminhandlers.MerchantsCreate).Name("merchants.create")
	admin.Post("/merchants", adminhandlers.MerchantsStore).Name("merchants.store")
	admin.Get("/merchants/{merchant}", adminhandlers.MerchantsShow).Name("merchants.show")
	admin.Get("/merchants/{merchant}/edit", adminhandlers.MerchantsEdit).Name("merchants.edit")
	admin.Put("/merchants/{merchant}", adminhandlers.MerchantsUpdate).Name("merchants.update")

	admin.Post("/merchants/{merchant}/branches", adminhandlers.BranchesStore).Name("branches.store")
	admin.Put("/merchants/{merchant}/branches/{branch}", adminhandlers.BranchesUpdate).Name("branches.update")
	admin.Delete("/merchants/{merchant}/branches/{branch}", adminhandlers.BranchesDestroy).Name("branches.destroy")

	admin.Post("/organizations/{organization}/avatar", adminhandlers.OrganizationAvatarStore).Name("organizations.avatar.store")
	admin.Delete("/organizations/{organization}/avatar", adminhandlers.OrganizationAvatarDestroy).Name("organizations.avatar.destroy")
	admin.Post("/merchants/{merchant}/avatar", adminhandlers.MerchantAvatarStore).Name("merchants.avatar.store")
	admin.Delete("/merchants/{merchant}/avatar", adminhandlers.MerchantAvatarDestroy).Name("merchants.avatar.destroy")

	admin.Post("/merchants/{merchant}/users", adminhandlers.MerchantUsersStore).Name("merchant-users.store")
	admin.Delete("/merchants/{merchant}/users/{user}", adminhandlers.MerchantUsersDestroy).Name("merchant-users.destroy")

	admin.Get("/categories", adminhandlers.CategoriesIndex).Name("categories.index")
	admin.Post("/categories", adminhandlers.CategoriesStore).Name("categories.store")
	admin.Put("/categories/{category}", adminhandlers.CategoriesUpdate).Name("categories.update")
	admin.Delete("/categories/{category}", adminhandlers.CategoriesDestroy).Name("categories.destroy")

	admin.Get("/benefits", adminhandlers.BenefitsIndex).Name("benefits.index")
	admin.Get("/benefits/{benefit}", adminhandlers.BenefitsShow).Name("benefits.show")
	admin.Post("/benefits/{benefit}/approve", adminhandlers.BenefitsApprove).Name("benefits.approve")
	admin.Post("/benefits/{benefit}/reject", adminhandlers.BenefitsReject).Name("benefits.reject")
	admin.Post("/benefits/{benefit}/suspend", adminhandlers.BenefitsSuspend).Name("benefits.suspend")
	admin.Post("/benefits/{benefit}/reactivate", adminhandlers.BenefitsReactivate).Name("benefits.reactivate")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
