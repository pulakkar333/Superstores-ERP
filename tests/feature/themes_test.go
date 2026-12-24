package feature_test

import (
	"math"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
	"app/theme"
)

func brightness(t *testing.T, color string) float64 {
	t.Helper()

	value, err := strconv.ParseUint(color[1:], 16, 24)
	if err != nil {
		t.Fatal(err)
	}
	sum := 0.0
	for i, weight := range []float64{0.2126, 0.7152, 0.0722} {
		part := float64(value>>(16-8*i)&0xff) / 255
		if part <= 0.04045 {
			part /= 12.92
		} else {
			part = math.Pow((part+0.055)/1.055, 2.4)
		}
		sum += part * weight
	}

	return sum
}

func contrast(t *testing.T, a, b string) float64 {
	t.Helper()

	lighter, darker := brightness(t, a), brightness(t, b)

	return (max(lighter, darker) + 0.05) / (min(lighter, darker) + 0.05)
}

func TestAnyThemeStaysReadable(t *testing.T) {
	for _, chosen := range []string{"#ffffff", "#000000", "#ffff00", "#ff0000", "#00ff00", "#0000ff", "#808080", theme.DefaultAccent} {
		variables := theme.Of(chosen, chosen)
		for mode, pairs := range map[string][][2]string{
			"light": {
				{variables.Light["--accent"], variables.Light["--accent-ink"]},
				{variables.Light["--accent"], variables.Light["--accent-soft"]},
				{variables.Light["--accent"], "#f5f7f5"},
				{variables.Light["--side"], "#d0d8d2"},
				{variables.Light["--side-active"], "#ffffff"},
			},
			"dark": {
				{variables.Dark["--accent"], variables.Dark["--accent-ink"]},
				{variables.Dark["--accent"], variables.Dark["--accent-soft"]},
				{variables.Dark["--accent"], "#121b16"},
				{variables.Dark["--side"], "#d0d8d2"},
				{variables.Dark["--side-active"], "#ffffff"},
			},
		} {
			for _, pair := range pairs {
				if ratio := contrast(t, pair[0], pair[1]); ratio < 4.5 {
					t.Errorf("%s in %s mode: %s on %s has a contrast of %.2f", chosen, mode, pair[0], pair[1], ratio)
				}
			}
		}
	}
}

func TestACompanysThemeReachesOnlyItsUsers(t *testing.T) {
	client := tests.New(t)
	company, other := client.Create(factories.Company), client.Create(factories.Company)
	user, stranger := tests.UserIn(client, company), tests.UserIn(client, other)
	superAdmin := tests.SuperAdmin(t, client)
	path := "/themes/" + id(company.ID)

	client.ActingAs(&superAdmin).Put(path, url.Values{"accent": {"red;}body{display:none"}, "sidebar": {"#123"}}).
		AssertInvalid("accent", "sidebar")
	client.ActingAs(&superAdmin).Put(path, url.Values{"accent": {"#1D5FA8"}}).AssertValid()

	client.AssertDatabaseHas("companies", db.Values{"id": company.ID, "theme_accent": "#1d5fa8", "theme_sidebar": nil})
	client.AssertDatabaseHas("audit_entries", db.Values{"action": "company.theme_changed", "company_id": company.ID})
	client.ActingAs(&user).Get("/dashboard").AssertSeeHTML(`>html:root{--accent:#1d5fa8;`)
	client.ActingAs(&stranger).Get("/dashboard").AssertProp("companyTheme", "").AssertDontSee("#1d5fa8")

	client.ActingAs(&superAdmin).Put(path, url.Values{}).AssertValid()
	client.ActingAs(&user).Get("/dashboard").AssertProp("companyTheme", "")
}

func TestAThemeIsPreviewedWithoutSaving(t *testing.T) {
	client := tests.New(t)
	company := client.Create(factories.Company)
	superAdmin := tests.SuperAdmin(t, client)
	path := "/themes/" + id(company.ID) + "/edit"

	want := theme.Of("#8a2be2", theme.DefaultSidebar)
	client.ActingAs(&superAdmin).Get(path+"?accent=%238a2be2&sidebar=nonsense").
		AssertProp("preview.light.--accent", want.Light["--accent"]).
		AssertProp("preview.light.--side", want.Light["--side"]).
		AssertProp("values.accent", nil)
	client.AssertDatabaseHas("companies", db.Values{"id": company.ID, "theme_accent": nil})
}
