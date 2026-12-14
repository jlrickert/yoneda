package ui_test

import (
	"fmt"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/jlrickert/yoneda/internal/ui"
)

// These tests hold the stylesheet, the templates and the gallery to the
// rules DESIGN.md states.

func stylesheet(t *testing.T) string {
	t.Helper()
	css, err := os.ReadFile("static/app.css")
	require.NoError(t, err)
	// Comments mention classes and colors that are not rules.
	return regexp.MustCompile(`(?s)/\*.*?\*/`).ReplaceAllString(string(css), "")
}

var (
	classAttr     = regexp.MustCompile(`class="([^"]*)"`)
	classSelector = regexp.MustCompile(`\.([a-z][a-z0-9-]*)`)
	// declaration is a property and its value. A selector has no colon
	// followed by a space.
	declaration = regexp.MustCompile(`(?m)^\s*[a-z-]+:\s[^;{}]*;`)
	fontFace    = regexp.MustCompile(`(?s)@font-face \{.*?\}`)
	action      = regexp.MustCompile(`\{\{.*?\}\}`)
)

// classesIn returns the class names used in markup, with a template's
// actions removed.
func classesIn(markup string) []string {
	var out []string
	markup = action.ReplaceAllString(markup, " ")
	for _, m := range classAttr.FindAllStringSubmatch(markup, -1) {
		out = append(out, strings.Fields(m[1])...)
	}
	return out
}

// styled returns the class names the stylesheet has a rule for: what is
// left of it once the declarations are taken out is selectors.
func styled(t *testing.T) []string {
	t.Helper()
	selectors := declaration.ReplaceAllString(fontFace.ReplaceAllString(stylesheet(t), ""), "")
	var out []string
	for _, m := range classSelector.FindAllStringSubmatch(selectors, -1) {
		out = append(out, m[1])
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func templateFiles(t *testing.T) map[string]string {
	t.Helper()
	files, err := filepath.Glob("templates/*.html")
	require.NoError(t, err)
	require.NotEmpty(t, files)
	out := map[string]string{}
	for _, file := range files {
		markup, err := os.ReadFile(file) //nolint:gosec // a file of this package
		require.NoError(t, err)
		out[file] = string(markup)
	}
	return out
}

// Rule: a template uses only classes the stylesheet has.
func TestTemplatesUseOnlyStyledClasses(t *testing.T) {
	known := styled(t)
	require.Contains(t, known, "unit")
	require.Contains(t, known, "rail-close")
	for file, markup := range templateFiles(t) {
		for _, class := range classesIn(markup) {
			require.Contains(t, known, class, "%s uses a class the stylesheet does not have", file)
		}
	}
}

// Rule: the gallery shows every class the stylesheet has.
func TestGalleryShowsEveryComponent(t *testing.T) {
	rec := get(t, ui.Options{Gallery: true}, ui.GalleryPath)
	require.Equal(t, http.StatusOK, rec.Code)
	shown := classesIn(rec.Body.String())
	for _, class := range styled(t) {
		require.Contains(t, shown, class, "the stylesheet has a class the gallery does not show")
	}
}

// Rule: the gallery is for development. Off, there is no such page and
// nothing links to it.
func TestGalleryIsForDevelopment(t *testing.T) {
	require.Equal(t, http.StatusNotFound, get(t, ui.Options{}, ui.GalleryPath).Code)
	require.NotContains(t, get(t, ui.Options{}, "/admin").Body.String(), ui.GalleryPath)
	require.Contains(t, get(t, ui.Options{Gallery: true}, "/admin").Body.String(), `href="`+ui.GalleryPath+`"`)
}

// Rule: nothing is inline. The Content-Security-Policy refuses a script
// body, a style element, a style attribute and an event attribute, so a
// template has none.
func TestTemplatesHaveNothingInline(t *testing.T) {
	inline := map[string]*regexp.Regexp{
		"a style element":         regexp.MustCompile(`(?i)<style\b`),
		"a style attribute":       regexp.MustCompile(`(?i)\sstyle\s*=`),
		"an event attribute":      regexp.MustCompile(`(?i)\son[a-z]+\s*=`),
		"a script with a body":    regexp.MustCompile(`(?i)<script\b[^>]*>\s*[^<\s]`),
		"a script from elsewhere": regexp.MustCompile(`(?i)<(script|link)\b[^>]*(src|href)="(https?:)?//`),
	}
	for file, markup := range templateFiles(t) {
		for what, re := range inline {
			require.NotRegexp(t, re, markup, "%s has %s", file, what)
		}
	}
}

// tokenBlock is a block of tokens: the sizes, or one theme's colors.
var tokenBlock = regexp.MustCompile(`(?s):root(?:\[data-theme="([a-z-]+)"\])? \{(.*?)\}`)

// Rule: past the tokens, a color is a token.
func TestStylesheetUsesTokens(t *testing.T) {
	rest := tokenBlock.ReplaceAllString(stylesheet(t), "")
	require.NotRegexp(t, `#[0-9a-fA-F]{3,8}\b`, rest, "a color outside the tokens")
	require.NotRegexp(t, `\brgba?\(|\bhsla?\(|\boklch\(`, rest, "a color outside the tokens")
}

var (
	layerOrder = regexp.MustCompile(`@layer ([a-z, ]+);`)
	layerBlock = regexp.MustCompile(`(?m)^@layer ([a-z]+) \{`)
)

// Rule: the layers are declared once, in order, and every rule is in one.
func TestEveryRuleIsInADeclaredLayer(t *testing.T) {
	css := stylesheet(t)
	order := layerOrder.FindAllStringSubmatch(css, -1)
	require.Len(t, order, 1, "the layers are declared once")
	declared := strings.Split(order[0][1], ", ")
	require.Equal(t, []string{"tokens", "base", "layout", "components", "overrides"}, declared)
	for _, m := range layerBlock.FindAllStringSubmatch(css, -1) {
		require.Contains(t, declared, m[1])
	}
	// Outside a layer there is only the order and the fonts: a rule there
	// would win over every layer.
	for _, line := range strings.Split(css, "\n") {
		if strings.HasPrefix(line, ".") || strings.HasPrefix(line, ":root") {
			// A token block is written at the margin, inside its layer.
			require.True(t, strings.HasPrefix(line, ":root"), "a rule outside every layer: %s", line)
		}
	}
}

var (
	propertyRead = regexp.MustCompile(`var\(--([a-z0-9-]+)`)
	propertySet  = regexp.MustCompile(`(?m)^\s*--([a-z0-9-]+):`)
)

// Rule: a custom property a rule reads is a token, or a component's own:
// named for its component and given a value on the component's root, so
// that it never comes from outside by accident.
func TestEveryPropertyReadIsATokenOrAComponents(t *testing.T) {
	css := stylesheet(t)
	tokens := map[string]bool{}
	for _, block := range tokenBlock.FindAllStringSubmatch(css, -1) {
		for _, m := range propertySet.FindAllStringSubmatch(block[2], -1) {
			tokens[m[1]] = true
		}
	}
	require.NotEmpty(t, tokens)
	classes := styled(t)
	for _, m := range propertyRead.FindAllStringSubmatch(css, -1) {
		name := m[1]
		if tokens[name] {
			continue
		}
		component, _, _ := strings.Cut(name, "-")
		require.Contains(t, classes, component, "--%s is read, and is neither a token nor named for a component", name)
		root := regexp.MustCompile(`(?s)\n  \.` + component + ` \{\n(?:\s*--[a-z0-9-]+:[^;]*;\n)*?\s*--` + name + `:`)
		require.Regexp(t, root, css, "--%s is not given a value first thing on .%s", name, component)
	}
}

var tokenColor = regexp.MustCompile(`--([a-z-]+): light-dark\(#([0-9a-f]{6}), #([0-9a-f]{6})\);`)

// rgb is an sRGB color, each channel from 0 to 255.
type rgb [3]float64

func parseRGB(t *testing.T, hex string) rgb {
	t.Helper()
	var c rgb
	for i := range c {
		n, err := strconv.ParseUint(hex[2*i:2*i+2], 16, 8)
		require.NoError(t, err)
		c[i] = float64(n)
	}
	return c
}

// luminance is the relative luminance of an sRGB color, as WCAG defines it.
func (c rgb) luminance() float64 {
	var sum float64
	for i, weight := range []float64{0.2126, 0.7152, 0.0722} {
		v := c[i] / 255
		if v <= 0.03928 {
			v /= 12.92
		} else {
			v = math.Pow((v+0.055)/1.055, 2.4)
		}
		sum += weight * v
	}
	return sum
}

func contrast(a, b rgb) float64 {
	x, y := a.luminance(), b.luminance()
	return (max(x, y) + 0.05) / (min(x, y) + 0.05)
}

// themes returns each theme's colors by token, the default theme under "".
// A color is its light and its dark value.
func themes(t *testing.T) map[string]map[string][2]string {
	t.Helper()
	out := map[string]map[string][2]string{}
	for _, block := range tokenBlock.FindAllStringSubmatch(stylesheet(t), -1) {
		colors := map[string][2]string{}
		for _, m := range tokenColor.FindAllStringSubmatch(block[2], -1) {
			colors[m[1]] = [2]string{m[2], m[3]}
		}
		if len(colors) == 0 {
			continue // the sizes
		}
		require.NotContains(t, out, block[1], "a theme with two blocks")
		out[block[1]] = colors
	}
	return out
}

// Rule: a person can choose exactly the themes the stylesheet has colors
// for, and every theme sets every color, so none shows another's.
func TestEveryThemeHasItsColors(t *testing.T) {
	styled := themes(t)
	var names []string
	for _, theme := range ui.Themes() {
		names = append(names, theme.Name)
		require.Contains(t, styled, theme.Name, "a theme the stylesheet has no colors for")
		require.Len(t, styled[theme.Name], len(styled[""]), "the theme %q does not set every color", theme.Name)
	}
	require.Len(t, styled, len(names), "the stylesheet has a theme nobody can choose")
	require.Empty(t, names[0], "the default theme is first")

	menu := get(t, ui.Options{}, "/admin").Body.String()
	for _, theme := range ui.Themes() {
		require.Contains(t, menu, fmt.Sprintf(`<option value="%s">%s</option>`, theme.Name, theme.Title))
	}
}

// Rule: in every theme, light and dark, text can be read: 4.5:1 or more on
// the surfaces it is written on. Words and signal colors are written on
// the page and on a card; words on the high surface too; a filled
// button's words on its fill.
func TestTextColorsHaveContrast(t *testing.T) {
	type pair struct{ fg, bg string }
	var pairs []pair
	for _, fg := range []string{"ink", "ink-dim", "link", "ok", "warn", "err"} {
		pairs = append(pairs, pair{fg, "surface"}, pair{fg, "surface-raised"})
	}
	pairs = append(pairs,
		pair{"ink", "surface-high"}, pair{"ink-dim", "surface-high"},
		pair{"action-ink", "link"}, pair{"action-ink", "err"})
	all := themes(t)
	require.Len(t, all, len(ui.Themes()))
	for name, tokens := range all {
		for _, p := range pairs {
			require.Contains(t, tokens, p.fg)
			require.Contains(t, tokens, p.bg)
			for scheme, label := range []string{"light", "dark"} {
				ratio := contrast(parseRGB(t, tokens[p.fg][scheme]), parseRGB(t, tokens[p.bg][scheme]))
				require.GreaterOrEqual(t, ratio, 4.5, "theme %q, %s: --%s on --%s is %.2f:1", name, label, p.fg, p.bg, ratio)
			}
		}
	}
}
