// Package render turns a palette into the files other programs read.
package render

import (
	"encoding/json"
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

// Starship returns the [palettes.ohmycap] table of a starship.toml. The names
// are the segments of the prompt, from left to right.
func Starship(p palette.Palette) string {
	bg, fg, accent := p.Get("background"), p.Get("foreground"), p.Get("accent")
	os := palette.Mix(bg, fg, 0.7)
	git, lang, time := palette.Mix(bg, accent, 0.25), palette.Mix(bg, fg, 0.12), palette.Mix(bg, fg, 0.06)
	on := func(color string) string {
		return palette.Readable(palette.Strongest(color, bg, "#ffffff", "#000000"), color, 4.5)
	}
	var b strings.Builder
	b.WriteString("[palettes.ohmycap]\n")
	for _, c := range []pair{
		{"os_bg", os}, {"os_fg", on(os)},
		{"dir_bg", accent}, {"dir_fg", on(accent)},
		{"git_bg", git}, {"git_fg", palette.Readable(accent, git, 4.5)},
		{"lang_bg", lang}, {"lang_fg", palette.Readable(accent, lang, 4.5)},
		{"time_bg", time}, {"time_fg", palette.Readable(palette.Mix(fg, time, 0.3), time, 4.5)},
	} {
		fmt.Fprintf(&b, "%s = %q\n", c.key, c.value)
	}
	return b.String()
}

// Btop returns a btop theme file.
func Btop(p palette.Palette) string {
	bg, selection, accent := p.Get("background"), p.Get("selection"), p.Get("accent")
	fg := palette.Readable(p.Get("foreground"), bg, 4.5)
	dim, line := palette.Readable(p.Get("muted"), bg, 3), palette.Mix(bg, fg, 0.25)
	colors := []pair{
		{"main_bg", bg}, {"main_fg", fg}, {"title", fg}, {"hi_fg", palette.Readable(accent, bg, 4.5)},
		{"selected_bg", selection}, {"selected_fg", palette.Readable(p.Get("bright_foreground"), selection, 4.5)},
		{"inactive_fg", dim}, {"graph_text", dim}, {"meter_bg", line}, {"proc_misc", p.Get("cyan")},
		{"cpu_box", p.Get("blue")}, {"mem_box", p.Get("green")}, {"net_box", p.Get("magenta")},
		{"proc_box", accent}, {"div_line", line},
	}
	// Gradients of the graphs, from idle to busy.
	for _, graph := range []string{"temp", "cpu", "used", "process"} {
		colors = append(colors, pair{graph + "_start", p.Get("green")}, pair{graph + "_mid", p.Get("yellow")}, pair{graph + "_end", p.Get("red")})
	}
	for _, g := range []pair{{"free", "green"}, {"cached", "cyan"}, {"available", "yellow"}, {"download", "blue"}, {"upload", "magenta"}} {
		c := p.Get(g.value)
		colors = append(colors, pair{g.key + "_start", palette.Mix(c, bg, 0.4)}, pair{g.key + "_mid", palette.Mix(c, bg, 0.2)}, pair{g.key + "_end", c})
	}
	var b strings.Builder
	for _, c := range colors {
		fmt.Fprintf(&b, "theme[%s]=%q\n", c.key, c.value)
	}
	return b.String()
}

// Neovim returns a colorscheme. Tree-sitter and LSP groups link to these by
// default.
func Neovim(p palette.Palette) string {
	bg, selection, accent := p.Get("background"), p.Get("selection"), p.Get("accent")
	text := func(color string) string { return palette.Readable(color, bg, 4.5) }
	fg, dim := text(p.Get("foreground")), palette.Readable(p.Get("muted"), bg, 3)
	raised, line := p.Get("lighter_background"), palette.Mix(bg, p.Get("foreground"), 0.06)
	red, green, yellow := text(p.Get("red")), text(p.Get("green")), text(p.Get("yellow"))
	blue, magenta, cyan := text(p.Get("blue")), text(p.Get("magenta")), text(p.Get("cyan"))
	orange := text(p.Get("orange"))
	onSelection := palette.Readable(p.Get("bright_foreground"), selection, 4.5)
	onAccent := palette.Strongest(accent, bg, "#ffffff", "#000000")

	background := "dark"
	if p.Light {
		background = "light"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "-- Written by ohmycap from the theme. Changing the theme rewrites it.\n"+
		"vim.cmd.highlight('clear')\nvim.o.background = '%s'\nvim.g.colors_name = 'ohmycap'\n\n"+
		"local function hi(group, spec) vim.api.nvim_set_hl(0, group, spec) end\n", background)
	group := func(name, fg, bg, extra string) {
		var fields []string
		if fg != "" {
			fields = append(fields, fmt.Sprintf("fg = '%s'", fg))
		}
		if bg != "" {
			fields = append(fields, fmt.Sprintf("bg = '%s'", bg))
		}
		if extra != "" {
			fields = append(fields, extra+" = true")
		}
		fmt.Fprintf(&b, "hi('%s', { %s })\n", name, strings.Join(fields, ", "))
	}
	group("Normal", fg, bg, "")
	group("NormalFloat", fg, raised, "")
	group("Comment", dim, "", "italic")
	group("Constant", orange, "", "")
	group("String", green, "", "")
	group("Identifier", fg, "", "")
	group("@variable", fg, "", "")
	group("Function", blue, "", "")
	group("Statement", magenta, "", "")
	group("Operator", cyan, "", "")
	group("PreProc", magenta, "", "")
	group("Type", yellow, "", "")
	group("Special", cyan, "", "")
	group("Delimiter", fg, "", "")
	group("Underlined", blue, "", "underline")
	group("Error", red, "", "")
	group("Todo", yellow, "", "bold")
	group("Title", accent, "", "bold")
	group("Directory", blue, "", "")
	group("NonText", dim, "", "")
	group("Visual", onSelection, selection, "")
	group("Search", onSelection, selection, "")
	group("CurSearch", onAccent, accent, "")
	group("IncSearch", onAccent, accent, "")
	group("MatchParen", accent, "", "bold")
	group("LineNr", dim, "", "")
	group("CursorLineNr", accent, "", "bold")
	group("CursorLine", "", line, "")
	group("ColorColumn", "", line, "")
	group("SignColumn", "", bg, "")
	group("StatusLine", fg, raised, "")
	group("StatusLineNC", dim, line, "")
	group("WinSeparator", raised, "", "")
	group("Pmenu", fg, raised, "")
	group("PmenuSel", onSelection, selection, "")
	group("PmenuSbar", "", raised, "")
	group("PmenuThumb", "", dim, "")
	group("DiagnosticError", red, "", "")
	group("DiagnosticWarn", orange, "", "")
	group("DiagnosticInfo", blue, "", "")
	group("DiagnosticHint", cyan, "", "")
	group("DiagnosticOk", green, "", "")
	group("Added", green, "", "")
	group("Changed", yellow, "", "")
	group("Removed", red, "", "")
	group("DiffAdd", "", palette.Mix(bg, green, 0.2), "")
	group("DiffChange", "", palette.Mix(bg, blue, 0.15), "")
	group("DiffDelete", "", palette.Mix(bg, red, 0.2), "")
	group("DiffText", "", palette.Mix(bg, blue, 0.35), "")
	for i, c := range p.ANSI() {
		fmt.Fprintf(&b, "vim.g.terminal_color_%d = '%s'\n", i, c)
	}
	return b.String()
}

// Zed returns a theme file with one theme of this name.
func Zed(p palette.Palette, name string) string {
	bg, selection, accent := p.Get("background"), p.Get("selection"), p.Get("accent")
	text := func(color string) string { return palette.Readable(color, bg, 4.5) }
	fg, dim := text(p.Get("foreground")), palette.Readable(p.Get("muted"), bg, 3)
	raised, line := p.Get("lighter_background"), palette.Mix(bg, p.Get("foreground"), 0.06)
	border := palette.Mix(bg, p.Get("foreground"), 0.18)

	style := map[string]any{"syntax": map[string]any{}}
	set := func(value string, keys ...string) {
		for _, k := range keys {
			style[k] = value
		}
	}
	set(bg, "background", "editor.background", "editor.gutter.background", "toolbar.background",
		"tab.active_background", "terminal.background", "terminal.ansi.background")
	set(line, "surface.background", "panel.background", "tab_bar.background", "tab.inactive_background",
		"status_bar.background", "title_bar.background", "title_bar.inactive_background",
		"editor.active_line.background", "editor.highlighted_line.background", "editor.subheader.background")
	set(raised, "elevated_surface.background", "element.background", "element.hover", "ghost_element.hover")
	set(selection, "element.active", "element.selected", "ghost_element.active", "ghost_element.selected")
	set(border, "border", "border.variant", "pane_group.border", "scrollbar.track.border",
		"editor.wrap_guide", "editor.indent_guide", "panel.indent_guide")
	set(accent, "border.focused", "border.selected", "panel.focused_border", "pane.focused_border",
		"text.accent", "icon.accent", "editor.indent_guide_active", "panel.indent_guide_active")
	set(fg, "text", "icon", "editor.foreground", "editor.active_line_number", "terminal.foreground")
	set(text(p.Get("bright_foreground")), "terminal.bright_foreground")
	set(dim, "text.muted", "text.placeholder", "text.disabled", "icon.muted", "icon.disabled",
		"editor.line_number", "editor.invisible", "terminal.dim_foreground")
	set(selection+"80", "search.match_background", "editor.document_highlight.read_background",
		"editor.document_highlight.write_background", "drop_target.background")
	set(dim+"60", "scrollbar.thumb.background")
	for _, s := range []pair{
		{"error", "red"}, {"deleted", "red"}, {"conflict", "orange"}, {"warning", "orange"},
		{"modified", "yellow"}, {"created", "green"}, {"success", "green"}, {"info", "blue"},
		{"renamed", "blue"}, {"hint", "cyan"}, {"hidden", "muted"}, {"ignored", "muted"},
		{"predictive", "muted"}, {"unreachable", "muted"},
	} {
		c := palette.Readable(p.Get(s.value), bg, 3)
		set(c, s.key)
		set(palette.Mix(bg, c, 0.15), s.key+".background")
		set(palette.Mix(bg, c, 0.4), s.key+".border")
	}
	ansi := p.ANSI()
	for i, n := range []string{"black", "red", "green", "yellow", "blue", "magenta", "cyan", "white"} {
		set(ansi[i], "terminal.ansi."+n)
		set(ansi[i+8], "terminal.ansi.bright_"+n)
		set(palette.Mix(ansi[i], bg, 0.3), "terminal.ansi.dim_"+n)
	}
	style["players"] = []map[string]string{{"cursor": p.Get("cursor"), "background": accent, "selection": selection + "a0"}}

	syntax := style["syntax"].(map[string]any)
	color := func(value string, keys ...string) {
		for _, k := range keys {
			syntax[k] = map[string]string{"color": value}
		}
	}
	color(fg, "variable", "punctuation", "embedded", "emphasis")
	color(dim, "comment", "comment.doc")
	color(text(p.Get("red")), "variable.special", "tag")
	color(text(p.Get("orange")), "number", "boolean", "constant")
	color(text(p.Get("yellow")), "type", "enum", "constructor", "attribute", "namespace")
	color(text(p.Get("green")), "string")
	color(text(p.Get("cyan")), "operator", "string.escape", "property", "link_uri")
	color(text(p.Get("blue")), "function", "label", "link_text", "title")
	color(text(p.Get("magenta")), "keyword", "preproc")

	appearance := "dark"
	if p.Light {
		appearance = "light"
	}
	data, err := json.MarshalIndent(map[string]any{
		"$schema": "https://zed.dev/schema/themes/v0.2.0.json",
		"name":    name,
		"author":  "ohmycap",
		"themes":  []any{map[string]any{"name": name, "appearance": appearance, "style": style}},
	}, "", "  ")
	if err != nil {
		panic(err) // only strings and maps: it can't fail
	}
	return string(data) + "\n"
}
