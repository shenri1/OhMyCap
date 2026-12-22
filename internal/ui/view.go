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
	listWidth     = 34
	historyHeight = 8
	minWidth      = listWidth
	minHeight     = historyHeight + 7
	minPreview    = 30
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

// box draws a titled panel. inner colors what is inside it.
func (i ink) box(title string, focused bool, lines []string, width, height int, inner ink) string {
	border := func(s string) string {
		if focused {
			return i.text("accent", s)
		}
		return i.faint(s)
	}
	name := i.faint(title)
	if focused {
		name = i.bold("accent", title)
	}
	name = ansi.Truncate(name, width-5, "…")
	top := border("╭─ ") + name + border(" "+strings.Repeat("─", max(0, width-5-ansi.StringWidth(name)))+"╮")
	out := []string{top}
	for n := range height - 2 {
		line := ""
		if n < len(lines) {
			line = lines[n]
		}
		out = append(out, border("│")+inner.fit(line, width-2)+border("│"))
	}
	return strings.Join(append(out, border("╰"+strings.Repeat("─", width-2)+"╯")), "\n")
}

// window returns the first row to show so that the cursor stays in sight.
func window(cursor, length, rows int) int {
	return max(0, min(cursor-rows/2, length-rows))
}

func (m Model) View() string {
	if m.width == 0 {
		return ""
	}
	ui := ink{m.active.Palette, m.active.Palette.Get("background")}
	if m.width < minWidth || m.height < minHeight {
		return fmt.Sprintf("The terminal is too small: %dx%d needed", minWidth, minHeight)
	}
	body := m.height - 2 // the tabs and the status line
	left, preview := listWidth, m.width-listWidth
	if preview < minPreview {
		left, preview = m.width, 0
	}
	column := lipgloss.JoinVertical(lipgloss.Left,
		m.mainBox(ui, left, body-historyHeight),
		m.historyBox(ui, left, historyHeight))
	switch {
	case m.help:
		column = ui.box("Keys", true, m.helpLines(ui), m.width, body, ui)
	case preview > 0 && m.tab > 0:
		column = lipgloss.JoinHorizontal(lipgloss.Top, column, m.detailBox(ui, preview, body))
	case preview > 0:
		column = lipgloss.JoinHorizontal(lipgloss.Top, column, m.previewBox(ui, preview, body))
	}
	return ui.fit(m.tabBar(ui), m.width) + "\n" + column + "\n" + ui.fit(m.statusLine(ui), m.width)
}

func (m Model) row(ui ink, p panel, n int, text, extra string, width int) string {
	if n != m.cursor[p] {
		return ui.text("foreground", "  "+text) + ui.faint(extra)
	}
	bg := m.active.Palette.Get("selection")
	if m.focus != p {
		bg = m.active.Palette.Get("lighter_background")
	}
	line := ansi.Truncate("▸ "+text+extra, width, "…")
	line += strings.Repeat(" ", max(0, width-ansi.StringWidth(line)))
	return ui.on(bg, palette.Readable(m.active.Palette.Get("bright_foreground"), bg, 4.5), line)
}

// mainTitle names panel 1, with how many it lists or the filter typed.
func (m Model) mainTitle(count int) string {
	if !m.typing && m.filter == "" {
		return fmt.Sprintf("1 %s (%d)", m.tabName(m.tab), count)
	}
	title := "1 " + m.tabName(m.tab) + " /" + m.filter
	if m.typing {
		title += "█"
	}
	return title
}

func (m Model) mainBox(ui ink, width, height int) string {
	if m.tab > 0 {
		return m.entriesBox(ui, width, height)
	}
	list, rows := m.visible(), height-2
	var lines []string
	first := window(m.cursor[mainPanel], len(list), rows)
	for n := first; n < min(first+rows, len(list)); n++ {
		extra := ""
		if list[n].Name == m.sys.Current() {
			extra = "  ✓ in use"
		}
		lines = append(lines, m.row(ui, mainPanel, n, list[n].Title, extra, width-2))
	}
	if len(list) == 0 {
		lines = []string{ui.faint("  no theme matches")}
	}
	return ui.box(m.mainTitle(len(list)), m.focus == mainPanel, lines, width, height, ui)
}

func (m Model) historyBox(ui ink, width, height int) string {
	rows := height - 2
	var lines []string
	first := window(m.cursor[historyPanel], len(m.ops), rows)
	for n := first; n < min(first+rows, len(m.ops)); n++ {
		op := m.ops[n]
		lines = append(lines, m.row(ui, historyPanel, n, op.Time.Format("02/01 15:04"), "  "+op.Title, width-2))
	}
	if len(m.ops) == 0 {
		lines = []string{ui.faint("  no changes yet")}
	}
	return ui.box(fmt.Sprintf("2 History (%d)", len(m.ops)), m.focus == historyPanel, lines, width, height, ui)
}

func (m Model) previewBox(ui ink, width, height int) string {
	t, ok := m.selected()
	if !ok {
		return ui.box("Preview", false, nil, width, height, ui)
	}
	inner := ink{t.Palette, t.Palette.Get("background")}
	return ui.box("Preview: "+t.Title, false, previewLines(t, inner, width-2), width, height, inner)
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
		{"tab 1 2", "switch panel"},
		{"/", "filter the list; enter keeps the filter, esc clears it"},
	}
	switch {
	case m.tab == 0:
		keys = append(keys, [2]string{"enter", "apply the selected theme"})
	default:
		keys = append(keys, [2]string{"enter", "turn the selected entry on or off"},
			[2]string{"r", "look at the machine again"})
	}
	if m.tab > 0 && m.pages[m.tab-1].Name == "programs" {
		keys = append(keys, [2]string{"o", "open lazymanager, on its entry"})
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
	if m.tab > 0 {
		return ui.faint(" enter change · z undo · r reload · / filter · [ ] page · ? help · q quit")
	}
	return ui.faint(" enter apply · z undo · / filter · [ ] page · tab panel · ? help · q quit")
}
