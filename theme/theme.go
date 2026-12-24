// Package theme turns the two colors chosen for a company into the interface's
// colors. It adjusts them until text on them is readable, in light and dark mode.
package theme

import (
	"fmt"
	"html/template"
	"math"
	"strconv"
	"strings"

	"app/models"
)

// Default colors are the ones in resources/css/app.css.
const (
	DefaultAccent  = "#147a43"
	DefaultSidebar = "#101d17"
)

const (
	readable = 4.5
	// strong leaves room for the sidebar's fainter headings.
	strong = 9
)

var (
	white       = color{255, 255, 255}
	black       = color{0, 0, 0}
	canvas      = parse("#f5f7f5")
	darkSurface = parse("#121b16")
	sideInk     = parse("#d0d8d2")
)

type color [3]float64

// Variables holds CSS variables for each mode.
type Variables struct {
	Light map[string]string `json:"light"`
	Dark  map[string]string `json:"dark"`
}

// Of returns the variables for a pair of colors written as "#rrggbb".
func Of(accent, sidebar string) Variables {
	base := parse(accent)
	light := until(base, black, func(c color) bool {
		return contrast(c, canvas) >= readable && contrast(c, mix(white, c, 0.1)) >= readable
	})
	dark := until(base, white, func(c color) bool {
		return contrast(c, darkSurface) >= readable && contrast(c, mix(darkSurface, c, 0.15)) >= readable
	})
	side := until(parse(sidebar), black, func(c color) bool { return contrast(c, sideInk) >= strong })

	return Variables{
		Light: map[string]string{
			"--accent":      light.String(),
			"--accent-ink":  white.String(),
			"--accent-soft": mix(white, light, 0.1).String(),
			"--side":        side.String(),
			"--side-active": light.String(),
		},
		Dark: map[string]string{
			"--accent":      dark.String(),
			"--accent-ink":  mix(black, dark, 0.08).String(),
			"--accent-soft": mix(darkSurface, dark, 0.15).String(),
			"--side":        mix(side, black, 0.2).String(),
			"--side-active": light.String(),
		},
	}
}

// CSS returns a company's style sheet, which is empty for the default colors.
func CSS(company models.Company) template.CSS {
	if company.ThemeAccent == nil && company.ThemeSidebar == nil {
		return ""
	}

	variables := Of(Colors(company))

	return template.CSS("html:root{" + declare(variables.Light) + "}html:root.dark{" + declare(variables.Dark) + "}")
}

// Colors returns the accent and sidebar chosen for a company, or the defaults.
func Colors(company models.Company) (accent, sidebar string) {
	accent, sidebar = DefaultAccent, DefaultSidebar
	if company.ThemeAccent != nil {
		accent = *company.ThemeAccent
	}
	if company.ThemeSidebar != nil {
		sidebar = *company.ThemeSidebar
	}

	return accent, sidebar
}

func declare(variables map[string]string) string {
	names := []string{"--accent", "--accent-ink", "--accent-soft", "--side", "--side-active"}
	declarations := []string{}
	for _, name := range names {
		declarations = append(declarations, name+":"+variables[name])
	}

	return strings.Join(declarations, ";")
}

// until moves a color towards another in small steps until it's good enough.
func until(c, towards color, enough func(color) bool) color {
	const steps = 50
	for step := range steps {
		if candidate := mix(c, towards, float64(step)/steps); enough(candidate) {
			return candidate
		}
	}

	return towards
}

// mix returns a color with this share of another in it.
func mix(a, b color, share float64) color {
	var mixed color
	for i := range mixed {
		mixed[i] = math.Round(a[i] + (b[i]-a[i])*share)
	}

	return mixed
}

// contrast is the ratio that WCAG 2 defines, from 1 to 21.
func contrast(a, b color) float64 {
	lighter, darker := luminance(a), luminance(b)
	if lighter < darker {
		lighter, darker = darker, lighter
	}

	return (lighter + 0.05) / (darker + 0.05)
}

func luminance(c color) float64 {
	weights := color{0.2126, 0.7152, 0.0722}
	sum := 0.0
	for i, value := range c {
		value /= 255
		if value <= 0.04045 {
			value /= 12.92
		} else {
			value = math.Pow((value+0.055)/1.055, 2.4)
		}
		sum += value * weights[i]
	}

	return sum
}

// parse reads "#rrggbb". Anything else is black, which every rule can lighten.
func parse(text string) color {
	value, err := strconv.ParseUint(strings.TrimPrefix(text, "#"), 16, 24)
	if err != nil {
		return black
	}

	return color{float64(value >> 16 & 0xff), float64(value >> 8 & 0xff), float64(value & 0xff)}
}

func (c color) String() string {
	return fmt.Sprintf("#%02x%02x%02x", int(c[0]), int(c[1]), int(c[2]))
}
