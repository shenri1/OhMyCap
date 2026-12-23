package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/shenri1/ohmycap/internal/palette"
	"github.com/shenri1/ohmycap/internal/theme"
)

const (
	minList = 30
	maxList = 70
	sideBy  = 80 // narrower than this, the details go under the list
	stacked = 14 // the rows that takes; with fewer there is only the list
)

// ink writes in one palette's colors. Every piece of text sets its background,
// because a reset in the middle of a line would let the terminal's show.
type ink struct {
	p  palette.Palette
	bg string
}

func (i ink) text(color, s string) string {
	return lipgloss.NewStyle().Background(lipgloss.Color(i.bg)).Foreground(lipgloss.Color(i.p.Get(color))).Render(s)
}

func (i ink) bold(color, s string) string {
	return lipgloss.NewStyle().Bold(true).Background(lipgloss.Color(i.bg)).Foreground(lipgloss.Color(i.p.Get(color))).Render(s)
}

func (i ink) on(bg, fg, s string) string {
	return lipgloss.NewStyle().Background(lipgloss.Color(bg)).Foreground(lipgloss.Color(fg)).Render(s)
}

// faint is for secondary text that still has to be read.
func (i ink) faint(s string) string {
	return i.on(i.bg, palette.Readable(i.p.Get("muted"), i.bg, 3), s)
}

// fit cuts or pads a line to a width.
func (i ink) fit(line string, width int) string {
	line = ansi.Truncate(line, width, "…")
	return line + i.text("foreground", strings.Repeat(" ", max(0, width-ansi.StringWidth(line))))
}

// window returns the first row to show so that the cursor stays in sight.
func window(cursor, length, rows int) int {
	return max(0, min(cursor-rows/2, length-rows))
}

// View draws the tabs, a rule, the list with what is under its cursor, and the
// status line. A small terminal leaves out the rule first, then the tabs.
func (m Model) View() string {
	if m.width == 0 || m.height == 0 {
		return ""
	}
	ui := ink{m.active.Palette, m.active.Palette.Get("background")}
	var out []string
	if m.height > 1 {
		out = append(out, ui.fit(m.tabBar(ui), m.width))
	}
	rows := max(0, m.height-len(out)-1)
	list := m.width
	side := !m.help && !m.onHistory() && m.width >= sideBy
	if side {
		list = max(minList, min(maxList, m.width*45/100))
	}
	if m.height > 3 {
		rows--
		out = append(out, m.rule(ui, list, side))
	}
	switch {
	case m.help:
		out = append(out, column(ui, clip(ui, m.helpLines(ui), rows), m.width, rows)...)
	case m.onHistory():
		out = append(out, column(ui, m.historyLines(ui, m.width, rows), m.width, rows)...)
	case side:
		left := column(ui, m.listLines(ui, list, rows), list, rows)
		inner, lines := m.sideLines(ui, m.width-list-1)
		right := column(inner, clip(inner, lines, rows), m.width-list-1, rows)
		for n := range left {
			out = append(out, left[n]+ui.faint("│")+right[n])
		}
	case rows >= stacked:
		below := rows * 2 / 5
		above := rows - below - 1
		out = append(out, column(ui, m.listLines(ui, m.width, above), m.width, above)...)
		out = append(out, ui.faint(strings.Repeat("─", m.width)))
		inner, lines := m.sideLines(ui, m.width)
		out = append(out, column(inner, clip(inner, lines, below), m.width, below)...)
	default:
		out = append(out, column(ui, m.listLines(ui, m.width, rows), m.width, rows)...)
	}
	return strings.Join(append(out, ui.fit(m.statusLine(ui), m.width)), "\n")
}

// column makes exactly rows lines of a width.
func column(i ink, lines []string, width, rows int) []string {
	out := make([]string, rows)
	for n := range out {
		line := ""
		if n < len(lines) {
			line = lines[n]
		}
		out[n] = i.fit(line, width)
	}
	return out
}

// clip marks that there is more than what fits.
func clip(i ink, lines []string, rows int) []string {
	if len(lines) > rows && rows > 0 {
		return append(lines[:rows-1], i.faint("  …"))
	}
	return lines
}

// rule separates the tabs from the list, and holds the filter and where the
// cursor is.
func (m Model) rule(ui ink, width int, side bool) string {
	position, filter := "", ""
	if !m.help {
		if !m.onPage() || !m.tabs[m.tab].loading {
			count := len(m.names())
			position = fmt.Sprintf(" %d/%d ", min(m.cursor+1, count), count)
		}
		if m.typing || m.filter != "" {
			filter = " /" + m.filter
			if m.typing {
				filter += "█"
			}
			filter = ansi.Truncate(filter+" ", max(0, width-len(position)-2), "…")
		}
	}
	fill := max(0, width-ansi.StringWidth(filter)-len(position)-2)
	line := ui.faint("─") + ui.bold("accent", filter) + ui.faint(strings.Repeat("─", fill)+position+"─")
	if side {
		line = ui.fit(line, width) + ui.faint("┬"+strings.Repeat("─", m.width-width-1))
	}
	return ui.fit(line, m.width)
}

func (m Model) row(ui ink, n int, text, extra string, width int) string {
	if n != m.cursor {
		return ui.text("foreground", "  "+text) + ui.faint(extra)
	}
	bg := m.active.Palette.Get("selection")
	line := ansi.Truncate("▸ "+text+extra, width, "…")
	line += strings.Repeat(" ", max(0, width-ansi.StringWidth(line)))
	return ui.on(bg, palette.Readable(m.active.Palette.Get("bright_foreground"), bg, 4.5), line)
}

// listLines is the list of Themes or of a page.
func (m Model) listLines(ui ink, width, rows int) []string {
	if m.tab > 0 {
		return m.entryLines(ui, width, rows)
	}
	list := m.visible()
	if len(list) == 0 {
		return []string{ui.faint("  no theme matches")}
	}
	var lines []string
	first := window(m.cursor, len(list), rows)
	for n := first; n < min(first+rows, len(list)); n++ {
		extra := ""
		if list[n].Name == m.sys.Current() {
			extra = "  ✓ in use"
		}
		lines = append(lines, m.row(ui, n, list[n].Title, extra, width))
	}
	return lines
}

func (m Model) historyLines(ui ink, width, rows int) []string {
	list := m.changes()
	switch {
	case len(m.ops) == 0:
		return []string{ui.faint("  no changes yet")}
	case len(list) == 0:
		return []string{ui.faint("  nothing matches")}
	}
	var lines []string
	first := window(m.cursor, len(list), rows)
	for n := first; n < min(first+rows, len(list)); n++ {
		op := list[n]
		lines = append(lines, m.row(ui, n, op.Time.Format("02/01/2006 15:04")+"  "+op.Title, "", width))
	}
	return lines
}

// sideLines is what is beside the list: the theme under the cursor in its own
// colors, or the details of the entry.
func (m Model) sideLines(ui ink, width int) (ink, []string) {
	if m.tab > 0 {
		return ui, m.detailLines(ui, width)
	}
	t, ok := m.selected()
	if !ok {
		return ui, nil
	}
	inner := ink{t.Palette, t.Palette.Get("background")}
	return inner, previewLines(t, inner, width)
}

// previewLines shows a theme the way it will look: a shell, some code and the
// controls of a window.
func previewLines(t theme.Theme, i ink, width int) []string {
	p := i.p
	kind := "dark"
	if p.Light {
		kind = "light"
	}
	if t.User {
		kind += ", yours"
	}
	accent, selection := p.Get("accent"), p.Get("selection")
	button := palette.Mix(p.Get("background"), p.Get("foreground"), 0.11)
	var normal, bright strings.Builder
	for n, c := range p.ANSI() {
		b := &normal
		if n > 7 {
			b = &bright
		}
		b.WriteString(i.on(c, c, "    "))
	}
	lines := []string{
		"",
		i.bold("bright_foreground", t.Title) + i.faint("  "+kind),
		"",
		i.text("cyan", "~/projects/ohmycap") + i.text("magenta", "  main") + i.text("yellow", " !2"),
		i.text("green", "❯ ") + i.text("foreground", "eza"),
		i.text("blue", "internal/") + i.text("foreground", "  go.mod  main.go  ") + i.text("green", "ohmycap*"),
		"",
		i.faint("// greet says hello"),
		i.text("magenta", "func ") + i.text("blue", "greet") + i.text("foreground", "(name ") + i.text("yellow", "string") + i.text("foreground", ") {"),
		i.text("foreground", "    fmt.") + i.text("blue", "Println") + i.text("foreground", "(") + i.text("green", `"hello, "`) + i.text("foreground", " + name)"),
		i.text("foreground", "}"),
		"",
		i.on(accent, palette.Strongest(accent, "#ffffff", "#000000"), "  Apply  ") + i.text("foreground", "  ") +
			i.on(button, palette.Readable(p.Get("foreground"), button, 4.5), "  Cancel  ") + i.text("foreground", "  ") +
			i.on(selection, palette.Readable(p.Get("bright_foreground"), selection, 4.5), " selected text "),
		"",
		i.text("green", "✓ done") + i.text("orange", "   ! warning") + i.text("red", "   ✗ error"),
		"",
		normal.String(),
		bright.String(),
	}
	for n := range lines {
		lines[n] = i.text("foreground", "  ") + ansi.Truncate(lines[n], max(0, width-3), "…")
	}
	return lines
}

func (m Model) helpLines(ui ink) []string {
	keys := [][2]string{
		{"j k ↑ ↓", "move"},
		{"pgup pgdown", "move half a screen"},
		{"g G", "first, last"},
		{"[ ] h l ← →", "previous, next page"},
		{"shift+tab tab", "previous, next page"},
		{"/", "filter the list; enter keeps the filter, esc clears it"},
	}
	switch {
	case m.onHistory():
	case m.tab == 0:
		keys = append(keys, [2]string{"enter", "apply the selected theme"})
	default:
		keys = append(keys, [2]string{"enter", "turn the selected entry on or off"},
			[2]string{"r", "look at the machine again"})
	}
	if m.onPage() {
		switch m.pages[m.tab-1].Name {
		case "programs":
			keys = append(keys, [2]string{"o", "open lazymanager, on its entry"})
		case "debloat":
			keys = append(keys, [2]string{"o", "open lazymanager, to search, install and update"})
		}
	}
	keys = append(keys, [][2]string{
		{"z", "undo the last change"},
		{"?", "this help; any key closes it"},
		{"q ctrl+c", "quit"},
	}...)
	var lines []string
	for _, k := range keys {
		lines = append(lines, ui.text("accent", fmt.Sprintf("  %-14s", k[0]))+ui.text("foreground", k[1]))
	}
	return lines
}

func (m Model) statusLine(ui ink) string {
	switch {
	case m.ask != nil:
		return ui.bold("orange", " "+m.ask.text) + ui.text("foreground", " y/n")
	case m.failed:
		return ui.text("red", " "+m.status)
	case m.status != "":
		return ui.text("foreground", " "+m.status)
	}
	switch {
	case m.onHistory():
		return ui.faint(" z undo the newest · / filter · [ ] page · ? help · q quit")
	case m.tab > 0:
		return ui.faint(" enter change · z undo · r reload · / filter · [ ] page · ? help · q quit")
	}
	return ui.faint(" enter apply · z undo · / filter · [ ] page · ? help · q quit")
}
