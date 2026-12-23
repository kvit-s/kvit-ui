package phone

// The pages' colours are the desktop's: kvit-ui's light theme, and its dark
// theme when the phone is set to dark, written as CSS variables named after
// the design values (Tokens.TextMuted is --text-muted), so a stylesheet
// names a colour by what it is for and holds no colour of its own.

import (
	"reflect"
	"slices"
	"strings"
	"unicode"

	"github.com/kvit-s/kvit-ui/kvitui/palette"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
)

// ThemeCSS is the stylesheet of the two themes' colours, which every page
// asks for as /theme.css: the light theme's, and the dark theme's while the
// phone is set to dark.
func ThemeCSS() string {
	var b strings.Builder
	b.WriteString(":root{color-scheme:light dark;")
	writeColours(&b, tokens.TokensFor(tokens.Light))
	b.WriteString("}\n@media (prefers-color-scheme: dark){:root{")
	writeColours(&b, tokens.TokensFor(tokens.Dark))
	b.WriteString("}}\n")
	return b.String()
}

// ColoursCSS is one theme's colours alone (tokens.Light, tokens.Dark, …),
// for drawing a page in that theme whatever the browser drawing it is set
// to, as the pictures for checking do.
func ColoursCSS(theme string) string {
	var b strings.Builder
	b.WriteString(":root{")
	writeColours(&b, tokens.TokensFor(theme))
	b.WriteString("}\n")
	return b.String()
}

// writeColours writes the colours of t named, or every one when none is, as
// CSS variables.
func writeColours(b *strings.Builder, t tokens.Tokens, named ...string) {
	value := reflect.ValueOf(t)
	colour := reflect.TypeOf(palette.Color{})
	for i := 0; i < value.NumField(); i++ {
		field := value.Type().Field(i)
		if field.Type != colour || (len(named) > 0 && !slices.Contains(named, field.Name)) {
			continue
		}
		b.WriteString(CSSName(field.Name) + ":" + value.Field(i).Interface().(palette.Color).Hex() + ";")
	}
}

// CSSName is a design value's CSS variable: TextMuted is --text-muted.
func CSSName(name string) string {
	var b strings.Builder
	b.WriteString("--")
	for i, r := range name {
		if unicode.IsUpper(r) {
			if i > 0 {
				b.WriteByte('-')
			}
			r = unicode.ToLower(r)
		}
		b.WriteRune(r)
	}
	return b.String()
}

// Colour is a design value's colour in the light theme, as "#rrggbb", for
// the places that name one colour outside a stylesheet (the manifest's);
// "" for a name that is not a colour of the design values.
func Colour(name string) string {
	value := reflect.ValueOf(tokens.TokensFor(tokens.Light)).FieldByName(name)
	if !value.IsValid() {
		return ""
	}
	c, ok := value.Interface().(palette.Color)
	if !ok {
		return ""
	}
	return c.Hex()
}
