// Package render turns a palette into the files other programs read.
package render

import (
	"fmt"
	"strings"

	"github.com/shenri1/ohmycap/internal/palette"
)

func rgb(color string) string {
	r, g, b := palette.RGB(color)
	return fmt.Sprintf("%d,%d,%d", r, g, b)
}

type pair struct{ key, value string }

// Plasma returns a .colors file, the kind System Settings lists under Colors.
//
// Lists and text sit on the theme's background. Window frames, headers and
// buttons step away from it, so the parts of a window stay apart.
func Plasma(p palette.Palette, id, title string) string {
	mix, readable := palette.Mix, palette.Readable
	view, accent := p.Get("background"), p.Get("accent")
	fg := readable(p.Get("foreground"), view, 7)

	window, button, header, tooltip := mix(view, fg, 0.05), mix(view, fg, 0.11), mix(view, fg, 0.02), mix(view, fg, 0.05)
	dark, onDark := p.Get("darker_background"), p.Get("foreground")
	if p.Light {
		button, header, tooltip = mix(view, fg, 0.02), mix(view, fg, 0.09), view
		dark, onDark = mix(fg, "#000000", 0.2), view
	}

	set := func(bg, alternate, fg, accent string) []pair {
		return []pair{
			{"BackgroundAlternate", alternate},
			{"BackgroundNormal", bg},
			{"DecorationFocus", accent},
			{"DecorationHover", accent},
			{"ForegroundActive", readable(accent, bg, 4.5)},
			{"ForegroundInactive", readable(mix(fg, bg, 0.35), bg, 4.5)},
			{"ForegroundLink", readable(p.Get("blue"), bg, 4.5)},
			{"ForegroundNegative", readable(p.Get("red"), bg, 4.5)},
			{"ForegroundNeutral", readable(p.Get("orange"), bg, 4.5)},
			{"ForegroundNormal", readable(fg, bg, 4.5)},
			{"ForegroundPositive", readable(p.Get("green"), bg, 4.5)},
			{"ForegroundVisited", readable(p.Get("magenta"), bg, 4.5)},
		}
	}
	sections := []struct {
		name   string
		colors []pair
	}{
		{"Colors:Button", set(button, mix(button, accent, 0.25), readable(fg, button, 7), accent)},
		{"Colors:Complementary", set(dark, mix(dark, onDark, 0.08), readable(onDark, dark, 7), accent)},
		{"Colors:Header", set(header, window, readable(fg, header, 7), accent)},
		{"Colors:Header][Inactive", set(window, header, mix(fg, window, 0.2), accent)},
		{"Colors:Selection", set(accent, mix(accent, view, 0.25), palette.Strongest(accent, view, fg, "#ffffff", "#000000"), accent)},
		{"Colors:Tooltip", set(tooltip, mix(tooltip, fg, 0.06), readable(fg, tooltip, 7), accent)},
		{"Colors:View", set(view, mix(view, fg, 0.03), fg, accent)},
		{"Colors:Window", set(window, mix(window, fg, 0.05), readable(fg, window, 7), accent)},
	}

	var b strings.Builder
	fmt.Fprintf(&b, `[ColorEffects:Disabled]
Color=%s
ColorAmount=0
ColorEffect=0
ContrastAmount=0.65
ContrastEffect=1
IntensityAmount=0.1
IntensityEffect=2

[ColorEffects:Inactive]
ChangeSelectionColor=true
Color=%s
ColorAmount=0.025
ColorEffect=2
ContrastAmount=0.1
ContrastEffect=2
Enable=false
IntensityAmount=0
IntensityEffect=0

`, rgb(window), rgb(p.Get("muted")))
	for _, s := range sections {
		fmt.Fprintf(&b, "[%s]\n", s.name)
		for _, c := range s.colors {
			fmt.Fprintf(&b, "%s=%s\n", c.key, rgb(c.value))
		}
		b.WriteByte('\n')
	}
	fmt.Fprintf(&b, "[General]\nColorScheme=%s\nName=%s\nshadeSortColumn=true\n\n[KDE]\ncontrast=4\n\n[WM]\n", id, title)
	for _, c := range []pair{
		{"activeBackground", header}, {"activeBlend", header}, {"activeForeground", readable(fg, header, 7)},
		{"inactiveBackground", window}, {"inactiveBlend", window},
		{"inactiveForeground", readable(mix(fg, window, 0.35), window, 4.5)},
	} {
		fmt.Fprintf(&b, "%s=%s\n", c.key, rgb(c.value))
	}
	return b.String()
}

// Kitty returns the color settings of a kitty.conf.
func Kitty(p palette.Palette) string {
	accent, raised, selection := p.Get("accent"), p.Get("lighter_background"), p.Get("selection")
	lines := []pair{
		{"foreground", p.Get("foreground")},
		{"background", p.Get("background")},
		{"selection_foreground", palette.Readable(p.Get("bright_foreground"), selection, 4.5)},
		{"selection_background", selection},
		{"cursor", p.Get("cursor")},
		{"cursor_text_color", p.Get("background")},
		{"url_color", accent},
		{"active_border_color", accent},
		{"inactive_border_color", p.Get("muted")},
		{"active_tab_foreground", palette.Strongest(accent, "#ffffff", "#000000")},
		{"active_tab_background", accent},
		{"inactive_tab_foreground", palette.Readable(p.Get("foreground"), raised, 4.5)},
		{"inactive_tab_background", raised},
	}
	for i, c := range p.ANSI() {
		lines = append(lines, pair{fmt.Sprintf("color%d", i), c})
	}
	var b strings.Builder
	for _, l := range lines {
		fmt.Fprintf(&b, "%s %s\n", l.key, l.value)
	}
	return b.String()
}

// Lazymanager returns a lazymanager theme file.
func Lazymanager(p palette.Palette, name string) string {
	bg, selection := p.Get("background"), p.Get("selection")
	var b strings.Builder
	fmt.Fprintf(&b, "name = %q\n\n[colors]\n", name)
	for _, c := range []pair{
		{"background", bg},
		{"foreground", p.Get("foreground")},
		{"accent", p.Get("accent")},
		{"border_active", p.Get("accent")},
		{"border_inactive", p.Get("muted")},
		{"title", p.Get("blue")},
		{"selected_bg", selection},
		{"selected_fg", palette.Readable(p.Get("bright_foreground"), selection, 4.5)},
		{"dim", palette.Readable(p.Get("muted"), bg, 3)},
		{"success", p.Get("green")},
		{"warning", p.Get("orange")},
		{"error", p.Get("red")},
	} {
		fmt.Fprintf(&b, "%s = %q\n", c.key, c.value)
	}
	return b.String()
}
