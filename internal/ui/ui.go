// Package ui is the terminal interface.
package ui

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/shenri1/ohmycap/internal/history"
	"github.com/shenri1/ohmycap/internal/theme"
)

// System is what the interface can do to the desktop.
type System interface {
	Current() string
	Theme(theme.Theme) error
	Undo(force bool) (history.Operation, error)
	Operations() ([]history.Operation, error)
}

type panel int

const (
	themesPanel panel = iota
	historyPanel
	panels
)

// question is a pending yes or no. While one is open, other keys wait.
type question struct {
	text string
	yes  tea.Cmd
}

type Model struct {
	sys    System
	themes []theme.Theme
	ops    []history.Operation
	active theme.Theme // colors the interface itself

	width, height int
	focus         panel
	cursor        [panels]int
	filter        string
	typing        bool // the filter has the keyboard
	help          bool
	busy          bool
	ask           *question
	status        string
	failed        bool // the status is an error
}

func New(sys System, themes []theme.Theme, problems []error) Model {
	m := Model{sys: sys, themes: themes}
	current := sys.Current()
	m.status = "Pick your theme: enter applies it, z takes it back"
	if current != "" {
		m.status = ""
	}
	// Until the first choice the default only colors this window.
	m.active, _ = theme.Find(themes, theme.Default)
	if t, ok := theme.Find(themes, current); ok {
		m.active = t
	}
	m.selectTheme(m.active.Name)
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
	m.cursor[historyPanel] = min(m.cursor[historyPanel], max(0, len(ops)-1))
}

// visible returns the themes that match the filter.
func (m Model) visible() []theme.Theme {
	if m.filter == "" {
		return m.themes
	}
	var out []theme.Theme
	for _, t := range m.themes {
		if strings.Contains(strings.ToLower(t.Title), strings.ToLower(m.filter)) {
			out = append(out, t)
		}
	}
	return out
}

func (m *Model) selectTheme(name string) {
	i := slices.IndexFunc(m.visible(), func(t theme.Theme) bool { return t.Name == name })
	m.cursor[themesPanel] = max(0, i)
}

// selected returns the theme under the cursor.
func (m Model) selected() (theme.Theme, bool) {
	list := m.visible()
	if len(list) == 0 {
		return theme.Theme{}, false
	}
	return list[m.cursor[themesPanel]], true
}

func (m Model) length(p panel) int {
	if p == historyPanel {
		return len(m.ops)
	}
	return len(m.visible())
}

func (m *Model) move(by int) {
	m.cursor[m.focus] = max(0, min(m.length(m.focus)-1, m.cursor[m.focus]+by))
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case themeApplied:
		m.busy = false
		m.reloadHistory()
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
			m.ask = &question{fmt.Sprintf("You edited %s since. Undo and lose those edits?", strings.Join(names, ", ")), m.undo(true)}
		case msg.err != nil:
			m.fail(msg.err)
		default:
			m.say("Undone: " + msg.op.Title)
			name := m.sys.Current()
			if name == "" {
				name = theme.Default
			}
			if t, ok := theme.Find(m.themes, name); ok {
				m.active = t
			}
		}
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
		yes := m.ask.yes
		m.ask = nil
		if key == "y" {
			m.busy = true
			return m, yes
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
	case "tab", "shift+tab":
		m.focus = (m.focus + 1) % panels
	case "1":
		m.focus = themesPanel
	case "2":
		m.focus = historyPanel
	case "j", "down":
		m.move(1)
	case "k", "up":
		m.move(-1)
	case "pgdown":
		m.move(page)
	case "pgup":
		m.move(-page)
	case "g", "home":
		m.move(-m.length(m.focus))
	case "G", "end":
		m.move(m.length(m.focus))
	case "/":
		m.focus, m.typing = themesPanel, true
	case "esc":
		if t, ok := m.selected(); ok || m.filter != "" {
			m.filter = ""
			m.selectTheme(t.Name)
		}
	case "enter":
		if t, ok := m.selected(); ok && m.focus == themesPanel {
			m.busy = true
			m.say("Applying " + t.Title + "...")
			return m, func() tea.Msg { return themeApplied{t, m.sys.Theme(t)} }
		}
	case "z":
		if len(m.ops) == 0 {
			m.say("Nothing to undo")
			break
		}
		m.ask = &question{fmt.Sprintf("Undo %q?", m.ops[0].Title), m.undo(false)}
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
	m.cursor[themesPanel] = 0
}
