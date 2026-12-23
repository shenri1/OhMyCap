// Package ui is the terminal interface.
package ui

import (
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/shenri1/ohmycap/internal/apply"
	"github.com/shenri1/ohmycap/internal/history"
	"github.com/shenri1/ohmycap/internal/theme"
)

// System is what the interface can do to the desktop.
type System interface {
	Current() string
	Theme(theme.Theme) error
	Undo(force bool) (history.Operation, error)
	Operations() ([]history.Operation, error)
	Pages() []apply.Page
}

// question is a pending yes or no. While one is open, other keys wait.
type question struct {
	text  string
	doing string // the status while yes runs
	yes   tea.Cmd
}

type Model struct {
	sys    System
	themes []theme.Theme
	ops    []history.Operation
	pages  []apply.Page
	tab    int         // 0 is Themes, then the pages, then History
	tabs   []pageState // one for each tab
	active theme.Theme // colors the interface itself

	width, height int
	cursor        int
	filter        string
	typing        bool // the filter has the keyboard
	help          bool
	busy          bool
	ask           *question
	status        string
	failed        bool // the status is an error
}

func New(sys System, themes []theme.Theme, problems []error) Model {
	m := Model{sys: sys, themes: themes, pages: sys.Pages()}
	m.tabs = make([]pageState, len(m.pages)+2)
	current := sys.Current()
	m.status = m.greeting()
	// Until the first choice the default only colors this window.
	m.active, _ = theme.Find(themes, theme.Default)
	if t, ok := theme.Find(themes, current); ok {
		m.active = t
	}
	m.selectName(m.active.Name)
	m.reloadHistory()
	if err := errors.Join(problems...); err != nil {
		m.fail(err)
	}
	return m
}

func (m Model) Init() tea.Cmd { return nil }

type themeApplied struct {
	theme theme.Theme
	err   error
}

type undone struct {
	op  history.Operation
	err error
}

func (m Model) undo(force bool) tea.Cmd {
	return func() tea.Msg {
		op, err := m.sys.Undo(force)
		return undone{op, err}
	}
}

func (m *Model) fail(err error) {
	m.status, m.failed = strings.ReplaceAll(err.Error(), "\n", "; "), true
}

func (m *Model) say(text string) { m.status, m.failed = text, false }

func (m *Model) reloadHistory() {
	ops, err := m.sys.Operations()
	if err != nil {
		m.fail(err)
	}
	m.ops = ops
	if m.onHistory() {
		m.cursor = min(m.cursor, max(0, len(m.changes())-1))
	}
}

// matching returns the items whose title has the filter in it.
func matching[T any](list []T, filter string, title func(T) string) []T {
	if filter == "" {
		return list
	}
	var out []T
	for _, item := range list {
		if strings.Contains(strings.ToLower(title(item)), strings.ToLower(filter)) {
			out = append(out, item)
		}
	}
	return out
}

// visible returns the themes that match the filter.
func (m Model) visible() []theme.Theme {
	return matching(m.themes, m.filter, func(t theme.Theme) string { return t.Title })
}

// selected returns the theme under the cursor.
func (m Model) selected() (theme.Theme, bool) {
	list := m.visible()
	if m.tab != 0 || len(list) == 0 {
		return theme.Theme{}, false
	}
	return list[m.cursor], true
}

// onPage is true on the tabs that list entries of the machine.
func (m Model) onPage() bool { return m.tab > 0 && m.tab <= len(m.pages) }

func (m Model) onHistory() bool { return m.tab > len(m.pages) }

// changes returns the operations that match the filter, newest first.
func (m Model) changes() []history.Operation {
	return matching(m.ops, m.filter, func(op history.Operation) string { return op.Title })
}

func (m *Model) move(by int) {
	m.cursor = max(0, min(len(m.names())-1, m.cursor+by))
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case themeApplied:
		m.busy = false
		m.reloadHistory()
		m.stale()
		if m.sys.Current() == msg.theme.Name {
			m.active = msg.theme
		}
		if msg.err != nil {
			m.fail(msg.err)
		} else {
			m.say(msg.theme.Title + " applied")
		}
	case undone:
		m.busy = false
		m.reloadHistory()
		var changed *history.ChangedError
		switch {
		case errors.As(msg.err, &changed):
			names := make([]string, len(changed.Paths))
			for i, p := range changed.Paths {
				names[i] = filepath.Base(p)
			}
			m.ask = &question{text: fmt.Sprintf("You edited %s since. Undo and lose those edits?", strings.Join(names, ", ")), yes: m.undo(true)}
		case msg.err != nil:
			m.fail(msg.err)
			return m, m.changedPage()
		default:
			m.say("Undone: " + msg.op.Title)
			name := m.sys.Current()
			if name == "" {
				name = theme.Default
			}
			if t, ok := theme.Find(m.themes, name); ok {
				m.active = t
			}
			return m, m.changedPage()
		}
	case listed:
		m.listed(msg)
	case changed:
		return m, m.changed(msg)
	case tea.KeyMsg:
		return m.key(msg)
	}
	return m, nil
}

func (m Model) key(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	switch {
	case key == "ctrl+c":
		return m, tea.Quit
	case m.busy: // a change is being written; let it finish
		return m, nil
	case m.ask != nil:
		ask := *m.ask
		m.ask = nil
		if key == "y" {
			m.busy = true
			m.say(ask.doing)
			return m, ask.yes
		}
		m.say("Nothing changed")
		return m, nil
	case m.typing:
		m.typeFilter(msg)
		return m, nil
	case m.help:
		m.help = false
		return m, nil
	}

	page := max(1, m.height/2)
	switch key {
	case "q":
		return m, tea.Quit
	case "?":
		m.help = true
	case "j", "down":
		m.move(1)
	case "k", "up":
		m.move(-1)
	case "pgdown":
		m.move(page)
	case "pgup":
		m.move(-page)
	case "g", "home":
		m.move(-len(m.names()))
	case "G", "end":
		m.move(len(m.names()))
	case "]", "l", "right", "tab":
		return m, m.show(m.tab + 1)
	case "[", "h", "left", "shift+tab":
		return m, m.show(m.tab - 1)
	case "r":
		if m.onPage() {
			m.say("")
			return m, m.load()
		}
	case "o":
		if e, ok := m.entry(); ok && m.opens(e) != nil {
			m.busy = true
			command := m.opens(e)
			return m, tea.ExecProcess(exec.Command(command[0], command[1:]...), func(err error) tea.Msg { return changed{err: err} })
		}
	case "/":
		m.typing = true
	case "esc":
		name := m.selectedName()
		m.filter = ""
		m.selectName(name)
	case "enter":
		if m.onPage() {
			return m, m.enter()
		} else if t, ok := m.selected(); ok {
			m.busy = true
			m.say("Applying " + t.Title + "...")
			return m, func() tea.Msg { return themeApplied{t, m.sys.Theme(t)} }
		}
	case "z":
		if len(m.ops) == 0 {
			m.say("Nothing to undo")
			break
		}
		m.ask = &question{text: fmt.Sprintf("Undo %q?", m.ops[0].Title), yes: m.undo(false)}
	}
	return m, nil
}

func (m *Model) typeFilter(msg tea.KeyMsg) {
	switch msg.Type {
	case tea.KeyEnter:
		m.typing = false
		return
	case tea.KeyEsc:
		m.typing, m.filter = false, ""
	case tea.KeyBackspace:
		if r := []rune(m.filter); len(r) > 0 {
			m.filter = string(r[:len(r)-1])
		}
	case tea.KeyRunes, tea.KeySpace:
		m.filter += string(msg.Runes)
	default:
		return
	}
	m.cursor = 0
}
