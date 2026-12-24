// Package access decides which pages a user may open and what they may do there.
//
// # Adding a page
//
//  1. Register its route in routes/ inside the signed-in group, with a name.
//  2. Add the page to Pages in this package under that name. Give a resource its
//     other routes with actions(...), which follow the page's access. A route
//     that isn't listed is open to the Super Admin only, and a test fails.
//  3. Run "laravel access:sync", then enable the page in Company Pages. Set
//     Standard to enable it for companies that are added later.
//
// The middleware asks for READ on GET, EDIT on POST, PUT and PATCH, and FULL on
// DELETE. Set Needs on a child route whose method says otherwise.
//
// When a company's subscription lapses, every page drops to READ. Set
// KeepsWhenLapsed only on a page people need to renew it or to manage their own
// account.
//
// # Keeping companies apart
//
// Give the table company_id (and branch_id when a branch owns the record) and
// index it first. Point to other records with a composite key, such as
//
//	table.Foreign("company_id", "product_id").References("products", "company_id", "id")
//
// Read through tenant.Owned or tenant.InBranch, and find a record from the URL
// through the same scope, so another company's record is a 404:
//
//	model.Query[models.Sale]().Scope(tenant.InBranch[models.Sale](r)).FromRoute(r)
//
// Add tenant.InDataPeriod to lists of dated records. Fill company_id and
// branch_id from tenant.From(r), never from the form.
//
// Add every table with a company_id to actions.CompanyTables, so deleting a
// company counts and removes its rows. A test fails when one is missing.
//
// # Props
//
// bootstrap/share.go gives every page some props, such as auth, menu and
// currentAnnouncements. Don't use their names for a page's own props: the page's
// would replace them and break the header. A test checks the registered pages.
//
// # Fields, sections and buttons
//
// List the ones an administrator may restrict in the page's Elements. Then use
// FieldsOf: Hide removes hidden values before they're sent, Keep puts stored
// values back over fields the user may not change, and Check skips the rules of
// those fields. Name an action's button in its child route, so the server refuses
// the action when the button is restricted.
//
// # Broadcasting
//
// The framework's /broadcasting/auth route has no name, so only the Super Admin
// may call it. Let it through in Enforce before giving other users private
// channels.
package access
