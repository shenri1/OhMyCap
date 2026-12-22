package ui

import (
	"cmp"
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/shenri1/ohmycap/internal/apply"
)

// pageState is what the interface remembers of a tab.
type pageState struct {
	sel     string // the name under the cursor when the tab was left
	entries []apply.Entry
	err     error
	seq     int // of the newest List; older answers are dropped
	loading bool
	fresh   bool // nothing changed since the newest List
}

type listed struct {
	tab, seq int
	entries  []apply.Entry
	err      error
}

// changed is the end of a change to an entry. No title: lazymanager was closed.
type changed struct {
	title string
	err   error
}

// After the command, the terminal stays until its output has been read. The
// trap lets ctrl+c stop the command and not this.
const wait = `trap : INT
"$@"
code=$?
if [ $code -eq 0 ]; then printf '\nDone.\n'; else printf '\nFailed with exit code %s.\n' $code; fi
read -rp 'Press Enter to go back. '
exit $code`

func (m Model) tabName(tab int) string {
	if tab == 0 {
		return "Themes"
	}
	return m.pages[tab-1].Title
}

func (m Model) greeting() string {
	if m.sys.Current() == "" {
		return "Pick your theme: enter applies it, z takes it back"
	}
	return ""
}

// entries returns those of the current page that match the filter.
func (m Model) entries() []apply.Entry {
	return matching(m.tabs[m.tab].entries, m.filter, func(e apply.Entry) string { return e.Title })
}

// names lists what panel 1 has, to keep the cursor on the same one.
func (m Model) names() []string {
	var out []string
	if m.tab == 0 {
		for _, t := range m.visible() {
			out = append(out, t.Name)
		}
		return out
	}
	for _, e := range m.entries() {
		out = append(out, e.Name)
	}
	return out
}

func (m Model) selectedName() string {
	if names := m.names(); m.cursor[mainPanel] < len(names) {
		return names[m.cursor[mainPanel]]
	}
	return ""
}

func (m *Model) selectName(name string) {
	m.cursor[mainPanel] = max(0, slices.Index(m.names(), name))
}

// entry returns the one under the cursor.
func (m Model) entry() (apply.Entry, bool) {
	if m.tab == 0 || m.tabs[m.tab].loading {
		return apply.Entry{}, false
	}
	list := m.entries()
	if m.cursor[mainPanel] >= len(list) {
		return apply.Entry{}, false
	}
	return list[m.cursor[mainPanel]], true
}

// show goes to another tab, around the ends.
func (m *Model) show(tab int) tea.Cmd {
	if name := m.selectedName(); name != "" {
		m.tabs[m.tab].sel = name
	}
	m.tab = (tab + len(m.tabs)) % len(m.tabs)
	m.filter, m.focus = "", mainPanel
	m.selectName(m.tabs[m.tab].sel)
	m.say("")
	if m.tab == 0 {
		m.say(m.greeting())
		return nil
	}
	if m.tabs[m.tab].fresh {
		return nil
	}
	return m.load()
}

// load asks the current page for its entries. It can take a second.
func (m *Model) load() tea.Cmd {
	s := &m.tabs[m.tab]
	s.seq++
	s.loading, s.fresh = true, true
	tab, seq, list := m.tab, s.seq, m.pages[m.tab-1].List
	return func() tea.Msg {
		entries, err := list()
		return listed{tab, seq, entries, err}
	}
}

func (m *Model) listed(msg listed) {
	s := &m.tabs[msg.tab]
	if msg.seq != s.seq {
		return
	}
	name := m.selectedName()
	s.entries, s.err, s.loading = msg.entries, msg.err, false
	if msg.tab == m.tab {
		if name == "" {
			name = s.sel
		}
		m.selectName(name)
	}
}

// stale makes every page look again on its next visit.
func (m *Model) stale() {
	for i := range m.tabs {
		m.tabs[i].fresh = false
	}
}

// changedPage reloads what is on screen after a change.
func (m *Model) changedPage() tea.Cmd {
	m.stale()
	if m.tab == 0 {
		return nil
	}
	return m.load()
}

func (m *Model) enter() tea.Cmd {
	e, ok := m.entry()
	if !ok {
		return nil
	}
	page := m.pages[m.tab-1]
	if e.Locked != "" {
		m.say(e.Locked)
		return nil
	}
	var do tea.Cmd
	switch {
	case e.Command != nil:
		args := append([]string{"-c", wait, "ohmycap"}, e.Command...)
		do = tea.ExecProcess(exec.Command("bash", args...), func(err error) tea.Msg { return changed{e.Title, err} })
	case page.Set != nil:
		do = func() tea.Msg { return changed{e.Title, page.Set(e.Name, !e.On)} }
	default: // its check failed, so there is nothing to run
		m.fail(fmt.Errorf("%s can't be changed: its check failed", e.Title))
		return nil
	}
	doing := "Changing " + e.Title + "..."
	if e.Ask != "" {
		m.ask = &question{e.Ask, doing, do}
		return nil
	}
	m.busy = true
	m.say(doing)
	return do
}

func (m *Model) changed(msg changed) tea.Cmd {
	m.busy = false
	m.reloadHistory()
	var exit *exec.ExitError
	switch {
	case errors.As(msg.err, &exit):
		m.fail(fmt.Errorf("%s failed with exit code %d", cmp.Or(msg.title, "lazymanager"), exit.ExitCode()))
	case msg.err != nil:
		m.fail(msg.err)
	case msg.title != "":
		m.say(msg.title + ": done")
	}
	return m.changedPage()
}

// opens reports whether o opens lazymanager from this entry.
func (m Model) opens(e apply.Entry) bool {
	return m.pages[m.tab-1].Name == "programs" && e.Name == "lazymanager" && e.On
}

// tabBar names the pages. When they don't fit, the first ones leave until the
// current one is in sight.
func (m Model) tabBar(ui ink) string {
	first, used := m.tab, len(m.tabName(m.tab))+4
	for first > 0 && used+len(m.tabName(first-1))+2 <= m.width {
		first--
		used += len(m.tabName(first)) + 2
	}
	line := ui.text("foreground", " ")
	if first > 0 {
		line = ui.faint("‹")
	}
	for tab := first; tab < len(m.tabs); tab++ {
		name := " " + m.tabName(tab) + " "
		if tab == m.tab {
			bg := m.active.Palette.Get("accent")
			line += ui.on(bg, m.active.Palette.Get("background"), name)
		} else {
			line += ui.faint(name)
		}
	}
	return line
}

// plain makes text from outside safe to measure and draw.
func plain(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(ansi.Strip(s), "\t", "    "), "\r", "")
}

func (m Model) entriesBox(ui ink, width, height int) string {
	s, list, rows := m.tabs[m.tab], m.entries(), height-2
	var lines []string
	cursorLine, group := 0, ""
	for n, e := range list {
		if e.Group != group {
			group = e.Group
			lines = append(lines, ui.faint(" "+group))
		}
		mark := "   "
		if e.On {
			mark = "✓  "
		} else if e.Locked != "" {
			mark = "🔒 "
		}
		if n == m.cursor[mainPanel] {
			cursorLine = len(lines)
		}
		lines = append(lines, m.row(ui, mainPanel, n, mark+e.Title, "", width-2))
	}
	var head []string
	switch {
	case s.loading:
		lines = []string{ui.faint("  looking...")}
	case s.err != nil:
		head = []string{ui.text("red", "  "+strings.ReplaceAll(plain(s.err.Error()), "\n", "; "))}
		rows--
	case len(list) == 0 && m.filter != "":
		lines = []string{ui.faint("  nothing matches")}
	case len(list) == 0:
		lines = []string{ui.faint("  nothing here")}
	}
	first := window(cursorLine, len(lines), rows)
	lines = append(head, lines[first:min(first+rows, len(lines))]...)
	return ui.box(m.mainTitle(len(list)), m.focus == mainPanel, lines, width, height, ui)
}

// detailBox tells about the entry under the cursor and what enter does.
func (m Model) detailBox(ui ink, width, height int) string {
	var lines []string
	add := func(color, text string) {
		for _, line := range strings.Split(ansi.Wrap(plain(text), width-6, ""), "\n") {
			lines = append(lines, ui.text("foreground", "  ")+ui.text(color, line))
		}
	}
	blank := func() { lines = append(lines, "") }
	title := "Details"
	if s := m.tabs[m.tab]; s.err != nil && !s.loading {
		blank()
		add("red", s.err.Error())
	}
	if e, ok := m.entry(); ok {
		title = e.Title
		blank()
		lines = append(lines, ui.text("foreground", "  ")+ui.bold("bright_foreground", e.Title))
		state := e.State
		if state == "" {
			state = "off"
			if e.On {
				state = "on"
			}
		}
		if e.On {
			add("green", "✓ "+state)
		} else {
			add("foreground", state)
		}
		for _, about := range e.About {
			blank()
			add("foreground", about)
		}
		blank()
		action := "enter " + e.Does
		switch {
		case e.Does != "":
		case e.On:
			action = "enter turns it off"
		default:
			action = "enter turns it on"
		}
		switch {
		case e.Locked != "":
			add("orange", "Locked: "+e.Locked)
		case e.Command != nil:
			add("accent", action+", in the terminal")
		case m.pages[m.tab-1].Set != nil:
			add("accent", action)
		}
		if m.opens(e) {
			add("accent", "o opens lazymanager")
		}
	}
	if rows := height - 2; len(lines) > rows {
		lines = append(lines[:rows-1], ui.faint("  …"))
	}
	return ui.box(title, false, lines, width, height, ui)
}
