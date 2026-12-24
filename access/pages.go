package access

const (
	workspace      = "Workspace"
	administration = "Administration"
	system         = "System"
	account        = "Account"
)

const (
	UsersPage      = "users.index"
	RolesPage      = "roles.index"
	PageAccessPage = "page-access.index"
	AuditPage      = "audit-history.index"
	BranchesPage   = "branches.index"

	SubscriptionPage = "subscription.show"
)

// Pages is every page of the application. See the package comment before adding
// one.
var Pages = []Page{
	{Route: "welcome", Title: "Home", Section: workspace, Mode: Public, Locked: true},
	{Route: "missing", Title: "Page not found", Section: account, Mode: Public, Locked: true},
	{Route: "login", Title: "Sign in", Section: account, Mode: Public, Locked: true, Children: []Action{
		{Route: "login.store"},
	}},
	{Route: "password.request", Title: "Forgot password", Section: account, Mode: Public, Locked: true, Children: []Action{
		{Route: "password.email"},
		{Route: "password.reset", Title: "Choose a new password"},
		{Route: "password.update"},
	}},
	{Route: "profile.edit", Title: "Profile", Section: account, Mode: Always, Locked: true, KeepsWhenLapsed: true, Children: []Action{
		{Route: "profile.update"},
		{Route: "profile.password"},
		{Route: "profile.branch"},
		{Route: "profile.theme"},
		{Route: "profile.announcements"},
		{Route: "logout"},
	}},

	{Route: "dashboard", Title: "Dashboard", Section: workspace, Mode: Always, Icon: "layout-dashboard"},

	{
		Route: UsersPage, Title: "Users", Section: administration, Mode: Controlled, Locked: true, Standard: true, Icon: "users",
		Children: actions("users", "user",
			Action{Route: "users.status.update", Button: "status"},
			Action{Route: "users.lock.destroy", Needs: Edit, Button: "unlock"},
			Action{Route: "users.reset-link.store", Button: "reset_link"},
			Action{Route: "users.sessions.destroy", Needs: Edit, Button: "sign_out"},
			Action{Route: "company-sessions.destroy", Needs: Edit, Button: "sign_out"},
		),
		Elements: []Element{
			{Name: "phone", Label: "Phone", Kind: Field},
			{Name: "membership", Label: "Branches and roles", Kind: Section, Fields: []string{"branch_ids", "branches", "role_ids", "roles"}},
			{Name: "branches", Label: "Branches", Kind: Field, In: "membership", Fields: []string{"branch_ids", "branches"}},
			{Name: "roles", Label: "Roles", Kind: Field, In: "membership", Fields: []string{"role_ids", "roles"}},
			{Name: "account", Label: "Account type and access dates", Kind: Section, Fields: []string{"account_type", "access_from", "access_until", "demo_days"}},
			{Name: "data_period", Label: "Data period", Kind: Section, Fields: []string{"data_from", "data_until"}},
			{Name: "status", Label: "Activate, suspend or deactivate", Kind: Button},
			{Name: "unlock", Label: "Unlock", Kind: Button},
			{Name: "reset_link", Label: "Send reset link", Kind: Button},
			{Name: "sign_out", Label: "Sign out", Kind: Button},
		},
	},
	{
		Route: RolesPage, Title: "Roles", Section: administration, Mode: Controlled, Locked: true, Standard: true, Icon: "shield",
		Children: actions("roles", "role",
			Action{Route: "roles.members.store", Button: "members"},
			Action{Route: "roles.members.destroy", Needs: Edit, Button: "members"},
			Action{Route: "roles.duplicate.store", Button: "duplicate"},
			Action{Route: "roles.copies.store", SuperOnly: true},
		),
		Elements: []Element{
			{Name: "landing_page", Label: "Landing page", Kind: Field},
			{Name: "members", Label: "Add and remove members", Kind: Button},
			{Name: "duplicate", Label: "Duplicate", Kind: Button},
		},
	},
	{
		Route: PageAccessPage, Title: "Page Access", Section: administration, Mode: Controlled, Locked: true, Standard: true, Icon: "key",
		Children: []Action{
			{Route: "page-access.edit"},
			{Route: "page-access.update"},
		},
	},
	{
		Route: BranchesPage, Title: "Branches", Section: administration, Mode: Controlled, Standard: true, Icon: "store",
		Children: []Action{
			{Route: "branches.store"},
			{Route: "branches.update"},
			{Route: "branches.destroy"},
			{Route: "branches.main.update", Button: "make_main"},
		},
		Elements: []Element{
			{Name: "contact", Label: "Contact details", Kind: Section, Fields: []string{"phone", "address"}},
			{Name: "phone", Label: "Phone", Kind: Field, In: "contact"},
			{Name: "address", Label: "Address", Kind: Field, In: "contact"},
			{Name: "make_main", Label: "Make main branch", Kind: Button},
		},
	},
	{
		Route: AuditPage, Title: "Audit History", Section: administration, Mode: Controlled, Standard: true, Icon: "history",
		Children: []Action{
			{Route: "audit-history.export", Needs: Read, Button: "export"},
		},
		Elements: []Element{
			{Name: "ip_address", Label: "IP address", Kind: Field},
			{Name: "export", Label: "Export", Kind: Button},
		},
	},
	{
		Route: SubscriptionPage, Title: "Subscription", Section: administration, Mode: Controlled, Standard: true,
		KeepsWhenLapsed: true, Tenant: true, Icon: "receipt",
		Children: []Action{
			{Route: "subscription.token.store"},
		},
	},

	{
		Route: "companies.index", Title: "Companies", Section: system, Mode: Super, Locked: true, Icon: "building",
		Children: actions("companies", "company",
			Action{Route: "companies.status.update"},
		),
	},
	{
		Route: "company-pages.index", Title: "Company Pages", Section: system, Mode: Super, Locked: true, Icon: "list",
		Children: []Action{
			{Route: "company-pages.edit"},
			{Route: "company-pages.update"},
		},
	},
	{
		Route: "application-pages.index", Title: "Application Pages", Section: system, Mode: Super, Locked: true, Icon: "file",
		Children: []Action{
			{Route: "application-pages.edit"},
			{Route: "application-pages.update"},
		},
	},
	{
		Route: "navigation.index", Title: "Navigation", Section: system, Mode: Super, Locked: true, Icon: "menu",
		Children: []Action{
			{Route: "navigation.edit"},
			{Route: "navigation.update"},
			{Route: "navigation.destroy"},
			{Route: "navigation.copies.store"},
		},
	},
	{
		Route: "subscriptions.index", Title: "Subscriptions", Section: system, Mode: Super, Locked: true, Icon: "credit-card",
		Children: []Action{
			{Route: "subscriptions.edit"},
			{Route: "subscriptions.update"},
			{Route: "subscriptions.payments.store"},
			{Route: "subscriptions.payments.destroy"},
			{Route: "subscriptions.payments.token.store"},
		},
	},
	{
		Route: "announcements.index", Title: "Announcements", Section: system, Mode: Super, Locked: true, Icon: "megaphone",
		Children: []Action{
			{Route: "announcements.store"},
			{Route: "announcements.update"},
			{Route: "announcements.destroy"},
		},
	},
	{
		Route: "themes.index", Title: "Themes", Section: system, Mode: Super, Locked: true, Icon: "palette",
		Children: []Action{
			{Route: "themes.edit"},
			{Route: "themes.update"},
		},
	},
	{Route: "email-outbox.index", Title: "Email Outbox", Section: system, Mode: Super, Locked: true, Icon: "mail"},
	{
		Route: "settings.edit", Title: "Settings", Section: system, Mode: Super, Locked: true, Icon: "settings",
		Children: []Action{
			{Route: "settings.update"},
		},
	},
}
