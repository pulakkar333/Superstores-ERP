package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/handlers/announcements"
	"app/handlers/applicationpages"
	"app/handlers/auditexports"
	"app/handlers/audithistory"
	"app/handlers/branches"
	"app/handlers/companies"
	"app/handlers/companypages"
	"app/handlers/companysessions"
	"app/handlers/companystatuses"
	"app/handlers/companysubscriptions"
	"app/handlers/currentbranches"
	"app/handlers/dashboard"
	"app/handlers/emailoutbox"
	"app/handlers/forgottenpasswords"
	"app/handlers/mainbranches"
	"app/handlers/navigation"
	"app/handlers/navigationcopies"
	"app/handlers/pageaccess"
	"app/handlers/passwords"
	"app/handlers/paymenttokens"
	"app/handlers/profile"
	"app/handlers/profilepasswords"
	"app/handlers/readannouncements"
	"app/handlers/rolecopies"
	"app/handlers/roleduplicates"
	"app/handlers/rolemembers"
	"app/handlers/roles"
	"app/handlers/sessions"
	"app/handlers/settings"
	"app/handlers/subscriptionpayments"
	"app/handlers/subscriptions"
	"app/handlers/subscriptiontokens"
	"app/handlers/thememodes"
	"app/handlers/themes"
	"app/handlers/userlocks"
	"app/handlers/userresetlinks"
	"app/handlers/users"
	"app/handlers/usersessions"
	"app/handlers/userstatuses"
)

func admin(route *routing.Router) {
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store).Name("login.store")
		route.Get("/forgot-password", forgottenpasswords.Create).Name("password.request")
		route.Post("/forgot-password", forgottenpasswords.Store).Name("password.email").
			Middleware(middleware.ThrottlePerMinute(6))
		route.Get("/reset-password/{token}", passwords.Edit).Name("password.reset")
		route.Post("/reset-password", passwords.Update).Name("password.update").
			Middleware(middleware.ThrottlePerMinute(6))
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")

		route.Get("/dashboard", dashboard.Index).Name("dashboard")

		route.Get("/profile", profile.Edit).Name("profile.edit")
		route.Put("/profile", profile.Update).Name("profile.update")
		route.Put("/profile/password", profilepasswords.Update).Name("profile.password")
		route.Put("/profile/branch", currentbranches.Update).Name("profile.branch")
		route.Put("/profile/theme", thememodes.Update).Name("profile.theme")
		route.Post("/profile/announcements", readannouncements.Store).Name("profile.announcements")

		route.Resource("users", routing.Resource{
			Index:   users.Index,
			Create:  users.Create,
			Store:   users.Store,
			Edit:    users.Edit,
			Update:  users.Update,
			Destroy: users.Destroy,
		})
		route.Prefix("/users/{user}").Name("users.").Group(func(route *routing.Router) {
			route.Put("/status", userstatuses.Update).Name("status.update")
			route.Delete("/lock", userlocks.Destroy).Name("lock.destroy")
			route.Post("/reset-link", userresetlinks.Store).Name("reset-link.store")
			route.Delete("/sessions", usersessions.Destroy).Name("sessions.destroy")
		})
		route.Delete("/company-sessions", companysessions.Destroy).Name("company-sessions.destroy")

		route.Resource("roles", routing.Resource{
			Index:   roles.Index,
			Create:  roles.Create,
			Store:   roles.Store,
			Edit:    roles.Edit,
			Update:  roles.Update,
			Destroy: roles.Destroy,
		})
		route.Prefix("/roles/{role}").Name("roles.").Group(func(route *routing.Router) {
			route.Post("/members", rolemembers.Store).Name("members.store")
			route.Delete("/members/{user}", rolemembers.Destroy).Name("members.destroy")
			route.Post("/duplicate", roleduplicates.Store).Name("duplicate.store")
			route.Post("/copies", rolecopies.Store).Name("copies.store")
		})

		route.Get("/page-access", pageaccess.Index).Name("page-access.index")
		route.Get("/page-access/{page}/edit", pageaccess.Edit).Name("page-access.edit")
		route.Put("/page-access/{page}", pageaccess.Update).Name("page-access.update")

		route.Resource("branches", routing.Resource{
			Index:   branches.Index,
			Store:   branches.Store,
			Update:  branches.Update,
			Destroy: branches.Destroy,
		})
		route.Put("/branches/{branch}/main", mainbranches.Update).Name("branches.main.update")

		route.Get("/audit-history", audithistory.Index).Name("audit-history.index")
		route.Get("/audit-history/export", auditexports.Show).Name("audit-history.export")

		route.Get("/subscription", companysubscriptions.Show).Name("subscription.show")
		route.Post("/subscription/token", subscriptiontokens.Store).Name("subscription.token.store").
			Middleware(middleware.ThrottlePerMinute(5))

		route.Resource("companies", routing.Resource{
			Index:   companies.Index,
			Create:  companies.Create,
			Store:   companies.Store,
			Edit:    companies.Edit,
			Update:  companies.Update,
			Destroy: companies.Destroy,
		})
		route.Put("/companies/{company}/status", companystatuses.Update).Name("companies.status.update")

		route.Get("/company-pages", companypages.Index).Name("company-pages.index")
		route.Get("/company-pages/{company}/edit", companypages.Edit).Name("company-pages.edit")
		route.Put("/company-pages/{company}", companypages.Update).Name("company-pages.update")

		route.Get("/application-pages", applicationpages.Index).Name("application-pages.index")
		route.Get("/application-pages/{page}/edit", applicationpages.Edit).Name("application-pages.edit")
		route.Put("/application-pages/{page}", applicationpages.Update).Name("application-pages.update")

		route.Get("/navigation", navigation.Index).Name("navigation.index")
		route.Get("/navigation/{company}/edit", navigation.Edit).Name("navigation.edit")
		route.Put("/navigation/{company}", navigation.Update).Name("navigation.update")
		route.Delete("/navigation/{company}", navigation.Destroy).Name("navigation.destroy")
		route.Post("/navigation/{company}/copies", navigationcopies.Store).Name("navigation.copies.store")

		route.Get("/subscriptions", subscriptions.Index).Name("subscriptions.index")
		route.Get("/subscriptions/{company}/edit", subscriptions.Edit).Name("subscriptions.edit")
		route.Put("/subscriptions/{company}", subscriptions.Update).Name("subscriptions.update")
		route.Prefix("/subscriptions/{company}/payments").Name("subscriptions.payments.").Group(func(route *routing.Router) {
			route.Post("/", subscriptionpayments.Store).Name("store")
			route.Delete("/{payment}", subscriptionpayments.Destroy).Name("destroy")
			route.Post("/{payment}/token", paymenttokens.Store).Name("token.store")
		})

		route.Resource("announcements", routing.Resource{
			Index:   announcements.Index,
			Store:   announcements.Store,
			Update:  announcements.Update,
			Destroy: announcements.Destroy,
		})

		route.Get("/themes", themes.Index).Name("themes.index")
		route.Get("/themes/{company}/edit", themes.Edit).Name("themes.edit")
		route.Put("/themes/{company}", themes.Update).Name("themes.update")

		route.Get("/email-outbox", emailoutbox.Index).Name("email-outbox.index")

		route.Get("/settings", settings.Edit).Name("settings.edit")
		route.Put("/settings", settings.Update).Name("settings.update")
	})
}
