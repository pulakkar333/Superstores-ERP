package access

import (
	"net/http"
	"slices"
)

type Mode string

const (
	// Public pages are open to guests.
	Public Mode = "public"
	// Always pages are open to every signed-in user.
	Always Mode = "always"
	// Super pages are open to the Super Admin only.
	Super Mode = "super"
	// Controlled pages follow each company's rules.
	Controlled Mode = "controlled"
	// Child routes follow the page they belong to.
	Child Mode = "child"
)

// Page is a page of the application, keyed by its route's name.
type Page struct {
	Route   string
	Title   string
	Section string
	Mode    Mode
	// Locked keeps the Super Admin from changing the mode.
	Locked bool
	// Standard pages are enabled for every new company.
	Standard bool
	// KeepsWhenLapsed leaves the page as it is when the company's subscription
	// lapses. Every other page becomes read-only.
	KeepsWhenLapsed bool
	// Tenant pages are of no use to the system company, so its default menu
	// leaves them out.
	Tenant bool
	// Icon puts the page in the default menu.
	Icon     string
	Children []Action
	Elements []Element
}

// Action is a route that belongs to a page.
type Action struct {
	Route string
	Title string
	// Needs replaces the level that the HTTP method asks for.
	Needs Level
	// Button names the element that must also be usable.
	Button string
	// SuperOnly keeps the route for the Super Admin, whatever the page allows.
	SuperOnly bool
}

type Kind string

const (
	Field   Kind = "field"
	Section Kind = "section"
	Button  Kind = "button"
)

// Element is a part of a page that an administrator may restrict.
type Element struct {
	Name  string
	Label string
	Kind  Kind
	// In names the section the element sits in.
	In string
	// Fields lists the form fields the element covers, when that isn't only the
	// one it's named after.
	Fields []string
}

func (e Element) fields() []string {
	if e.Kind == Button {
		return nil
	}
	if len(e.Fields) > 0 {
		return e.Fields
	}

	return []string{e.Name}
}

// ModeOptions lists the modes a Super Admin may give a page that isn't locked.
var ModeOptions = []Mode{Controlled, Always, Super}

type route struct {
	page   *Page
	action *Action
}

var routes = index(Pages)

func index(pages []Page) map[string]route {
	routes := map[string]route{}
	for i := range pages {
		page := &pages[i]
		routes[page.Route] = route{page: page}
		for j := range page.Children {
			routes[page.Children[j].Route] = route{page: page, action: &page.Children[j]}
		}
	}

	return routes
}

// Find returns the registered page with this route name.
func Find(name string) (Page, bool) {
	found, ok := routes[name]
	if !ok || found.action != nil {
		return Page{}, false
	}

	return *found.page, true
}

// PageOf returns the page a route belongs to, which may be the route itself.
func PageOf(name string) (Page, bool) {
	found, ok := routes[name]
	if !ok {
		return Page{}, false
	}

	return *found.page, true
}

// InMenu reports whether a menu may link to the page.
func (p Page) InMenu() bool {
	return p.Icon != ""
}

func (p Page) Element(name string) (Element, bool) {
	index := slices.IndexFunc(p.Elements, func(element Element) bool { return element.Name == name })
	if index < 0 {
		return Element{}, false
	}

	return p.Elements[index], true
}

func (r route) title() string {
	if r.action != nil && r.action.Title != "" {
		return r.action.Title
	}

	return r.page.Title
}

func (r route) needs(method string) Level {
	if r.action != nil && r.action.Needs != "" {
		return r.action.Needs
	}

	switch method {
	case http.MethodGet, http.MethodHead:
		return Read
	case http.MethodDelete:
		return Full
	}

	return Edit
}

// needed is the page level that makes a button usable.
func (p Page) needed(button string) Level {
	level := Read
	for _, action := range p.Children {
		if action.Button != button {
			continue
		}
		if action.Needs == "" {
			return Edit
		}
		level = highest(level, action.Needs)
	}

	return level
}

// actions names the usual routes of a resource beside its index page.
func actions(resource, singular string, extra ...Action) []Action {
	return append([]Action{
		{Route: resource + ".create", Title: "New " + singular, Needs: Edit},
		{Route: resource + ".store"},
		{Route: resource + ".edit", Title: "Edit " + singular},
		{Route: resource + ".update"},
		{Route: resource + ".destroy"},
	}, extra...)
}
