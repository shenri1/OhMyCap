// Package apply puts a theme on the desktop and on the programs that follow it.
package apply

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/shenri1/ohmycap/internal/history"
	"github.com/shenri1/ohmycap/internal/render"
	"github.com/shenri1/ohmycap/internal/theme"
)

// System is where changes happen: the folders and the commands of this machine.
type System struct {
	Config string // ~/.config
	Data   string // ~/.local/share
	State  string // ~/.local/state
	Run    func(name string, args ...string) (string, error)
	Has    func(name string) bool
}

func NewSystem() (System, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return System{}, err
	}
	dir := func(variable, fallback string) string {
		if v := os.Getenv(variable); filepath.IsAbs(v) {
			return v
		}
		return filepath.Join(home, fallback)
	}
	return System{
		Config: dir("XDG_CONFIG_HOME", ".config"),
		Data:   dir("XDG_DATA_HOME", ".local/share"),
		State:  dir("XDG_STATE_HOME", ".local/state"),
		Run:    run,
		Has:    func(name string) bool { _, err := exec.LookPath(name); return err == nil },
	}, nil
}

func run(name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
	text := strings.TrimSpace(string(out))
	if err != nil {
		return text, fmt.Errorf("%s: %w: %s", name, err, text)
	}
	return text, nil
}

func (s System) ThemesDir() string { return filepath.Join(s.Config, "ohmycap", "themes") }
func (s System) History() *history.Log {
	return history.Open(filepath.Join(s.State, "ohmycap", "history"))
}
func (s System) currentFile() string { return filepath.Join(s.State, "ohmycap", "theme") }

// Operations returns what can be undone, newest first.
func (s System) Operations() ([]history.Operation, error) { return s.History().List() }

// Current returns the name of the theme in use, or "" before the first choice.
func (s System) Current() string {
	data, _ := os.ReadFile(s.currentFile())
	return strings.TrimSpace(string(data))
}

// Theme applies a theme everywhere. On an error, what was already done stays
// in the history and can be undone.
func (s System) Theme(t theme.Theme) error {
	r := s.History().Begin("Theme: " + t.Title)
	if err := r.WriteFile(s.currentFile(), []byte(t.Name+"\n")); err != nil {
		return err
	}
	return errors.Join(s.kitty(r, t), s.lazymanager(r, t), s.dotfileColors(r, t), s.plasma(r, t))
}

// dotfileColors rewrites the colors of the programs whose dotfiles were applied
// before, so they follow the theme.
func (s System) dotfileColors(r *history.Recorder, t theme.Theme) error {
	var errs []error
	for _, program := range []string{"btop", "zed", "neovim"} {
		f := s.colorFile(program, t.Palette)
		switch _, err := os.Stat(f.path); {
		case err == nil:
			errs = append(errs, r.WriteFile(f.path, f.data))
		case !errors.Is(err, os.ErrNotExist):
			errs = append(errs, err)
		}
	}
	// starship has one file for everything: only its table of colors changes.
	path := s.starshipFile()
	text, err := readOptional(path)
	if err != nil {
		return errors.Join(append(errs, err)...)
	}
	if starshipColors.MatchString(text) {
		text = starshipColors.ReplaceAllLiteralString(text, render.Starship(t.Palette))
		errs = append(errs, r.WriteFile(path, []byte(text)))
	}
	return errors.Join(errs...)
}

// uses reports whether a program is installed or was configured before.
func (s System) uses(program string) bool {
	_, err := os.Stat(filepath.Join(s.Config, program))
	return err == nil || s.Has(program)
}

func readOptional(path string) (string, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	return string(data), err
}

var kittyInclude = regexp.MustCompile(`(?m)^include\s+(\./)?ohmycap\.conf\s*$`)

func (s System) kitty(r *history.Recorder, t theme.Theme) error {
	if !s.uses("kitty") {
		return nil
	}
	dir := filepath.Join(s.Config, "kitty")
	if err := r.WriteFile(filepath.Join(dir, "ohmycap.conf"), []byte(render.Kitty(t.Palette))); err != nil {
		return err
	}
	main := filepath.Join(dir, "kitty.conf")
	text, err := readOptional(main)
	if err != nil {
		return err
	}
	if colored := withKittyColors(text); colored != text {
		if err := r.WriteFile(main, []byte(colored)); err != nil {
			return err
		}
	}
	s.reloadKitty()
	return nil
}

// withKittyColors adds the include of the colors to a kitty.conf that lacks it.
func withKittyColors(text string) string {
	if kittyInclude.MatchString(text) {
		return text
	}
	// Last, so it wins over colors set above.
	return appendBlock(text, "# Colors of the ohmycap theme\ninclude ohmycap.conf\n")
}

// appendBlock adds lines at the end of a file, apart from what was there.
func appendBlock(text, block string) string {
	if text != "" {
		text = strings.TrimRight(text, "\n") + "\n\n"
	}
	return text + block
}

// Open kitty windows read their configuration again on this signal. pkill
// fails when none is open, which is fine.
func (s System) reloadKitty() {
	_, _ = s.Run("pkill", "-USR1", "-u", fmt.Sprint(os.Getuid()), "-x", "kitty")
}

func (s System) lazymanager(r *history.Recorder, t theme.Theme) error {
	if !s.uses("lazymanager") {
		return nil
	}
	dir := filepath.Join(s.Config, "lazymanager")
	if err := r.WriteFile(filepath.Join(dir, "themes", "ohmycap.toml"), []byte(render.Lazymanager(t.Palette, "ohmycap"))); err != nil {
		return err
	}
	main := filepath.Join(dir, "config.toml")
	text, err := readOptional(main)
	if err != nil {
		return err
	}
	return r.WriteFile(main, []byte(setThemeName(text, "ohmycap")))
}

var themeName = regexp.MustCompile(`^\s*name\s*=`)

// setThemeName sets name in the [theme] table and leaves the rest of the file,
// comments included, as it is.
func setThemeName(text, name string) string {
	setting := fmt.Sprintf("name = %q", name)
	lines := strings.Split(text, "\n")
	header := -1
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		switch {
		case header < 0:
			if key, _, _ := strings.Cut(trimmed, "#"); strings.TrimSpace(key) == "[theme]" {
				header = i
			}
			continue
		case strings.HasPrefix(trimmed, "["):
		case themeName.MatchString(line):
			lines[i] = setting
			return strings.Join(lines, "\n")
		default:
			continue
		}
		break
	}
	if header >= 0 {
		return strings.Join(append(lines[:header+1:header+1], append([]string{setting}, lines[header+1:]...)...), "\n")
	}
	if text != "" {
		text = strings.TrimRight(text, "\n") + "\n\n"
	}
	return text + "[theme]\n" + setting + "\n"
}
