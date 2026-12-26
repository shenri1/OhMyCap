package apply

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/shenri1/ohmycap/dotfiles"
	"github.com/shenri1/ohmycap/internal/palette"
	"github.com/shenri1/ohmycap/internal/render"
	"github.com/shenri1/ohmycap/internal/theme"
)

type dotfile struct {
	path string
	data []byte
	edit bool // a file of the user where only some lines are ours
}

// dotfileSet is one entry of the page that writes files.
type dotfileSet struct {
	name, title, group string
	binary, about      string
	files              func(palette.Palette) ([]dotfile, error)
}

func (s System) dotfileSets() []dotfileSet {
	config := func(name ...string) string { return filepath.Join(append([]string{s.Config}, name...)...) }
	whole := func(path, name string) dotfile { return dotfile{path: path, data: dotfiles.Read(name)} }
	return []dotfileSet{
		{"fish", "fish", "Programs", "fish", "Aliases, functions and vi keys; pnpm, Go, Rust, OpenCode and ~/.local/bin go on PATH; config.fish is left alone",
			func(palette.Palette) ([]dotfile, error) {
				return []dotfile{whole(config("fish", "conf.d", "ohmycap.fish"), "config.fish")}, nil
			}},
		{"starship", "Starship", "Programs", "starship", "The prompt, in the colors of the theme",
			func(p palette.Palette) ([]dotfile, error) {
				data := append(dotfiles.Read("starship.toml"), render.Starship(p)...)
				return []dotfile{{path: s.starshipFile(), data: data}}, nil
			}},
		{"kitty", "kitty", "Programs", "kitty", "Font (OpenMono Nerd, icons of JetBrainsMono), cursor, keys and window, with a title bar", s.kittyFiles},
		{"zed", "Zed", "Programs", "zed", "Editor settings and the OhMyCap theme",
			func(p palette.Palette) ([]dotfile, error) {
				return []dotfile{s.colorFile("zed", p), whole(config("zed", "settings.json"), "zed.json")}, nil
			}},
		{"neovim", "Neovim", "Programs", "nvim", "LazyVim, in the colors of the theme, with the language servers of Languages. The first start downloads the plugins; Tree-sitter, in Languages, builds the parsers",
			func(p palette.Palette) ([]dotfile, error) {
				files := []dotfile{s.colorFile("neovim", p)}
				for _, name := range []string{"init.lua", "lua/config/lazy.lua", "lua/config/options.lua", "lua/plugins/ohmycap.lua"} {
					files = append(files, whole(config("nvim", name), "nvim/"+name))
				}
				return files, nil
			}},
		{"btop", "btop", "Programs", "btop", "Theme colors, true color and vim keys",
			func(p palette.Palette) ([]dotfile, error) {
				path := config("btop", "btop.conf")
				text, err := readOptional(path)
				for _, l := range []pair{{"color_theme", `"ohmycap"`}, {"truecolor", "true"}, {"vim_keys", "true"}} {
					text = setLine(text, l.key, l.key+" = "+l.value)
				}
				return []dotfile{s.colorFile("btop", p), {path: path, data: []byte(text), edit: true}}, err
			}},
		{"fastfetch", "fastfetch", "Programs", "fastfetch", "System summary with the loboguara logo",
			func(palette.Palette) ([]dotfile, error) {
				logo := config("fastfetch", "loboguara.png")
				data := bytes.Replace(dotfiles.Read("fastfetch.jsonc"), []byte("@LOGO@"), []byte(logo), 1)
				return []dotfile{whole(logo, "loboguara.png"), {path: config("fastfetch", "config.jsonc"), data: data}}, nil
			}},
		{"fonts", "OpenMono as monospace", "Defaults", "fc-list", "Programs that ask for a monospace font get OpenMono Nerd, then JetBrainsMono; both fonts are in Programs",
			func(palette.Palette) ([]dotfile, error) {
				return []dotfile{whole(config("fontconfig", "conf.d", "50-ohmycap.conf"), "fonts.conf")}, nil
			}},
		{"editor", "Zed opens text files", "Defaults", "zed", "Text and code files open in Zed",
			func(palette.Palette) ([]dotfile, error) {
				path := config("mimeapps.list")
				text, err := readOptional(path)
				return []dotfile{{path: path, data: []byte(setDefaultApp(text, "dev.zed.Zed.desktop", textTypes)), edit: true}}, err
			}},
	}
}

type pair struct{ key, value string }

// Canonical names, as /usr/share/mime has them.
var textTypes = []string{
	"text/plain", "text/markdown", "application/json", "application/toml", "application/yaml",
	"text/x-python", "text/x-go", "text/rust", "text/x-csrc", "text/x-c++src", "text/x-java",
	"text/javascript", "application/x-shellscript",
}

// colorFile is the part of a program's dotfile that follows the theme.
func (s System) colorFile(program string, p palette.Palette) dotfile {
	switch program {
	case "btop":
		return dotfile{path: filepath.Join(s.Config, "btop", "themes", "ohmycap.theme"), data: []byte(render.Btop(p))}
	case "zed":
		return dotfile{path: filepath.Join(s.Config, "zed", "themes", "ohmycap.json"), data: []byte(render.Zed(p, "OhMyCap"))}
	default:
		return dotfile{path: filepath.Join(s.Config, "nvim", "colors", "ohmycap.lua"), data: []byte(render.Neovim(p))}
	}
}

var starshipColors = regexp.MustCompile(`(?m)^\[palettes\.ohmycap\]\n(?:\w+ = .*\n)*`)

func (s System) starshipFile() string {
	if v := os.Getenv("STARSHIP_CONFIG"); filepath.IsAbs(v) {
		return v
	}
	return filepath.Join(s.Config, "starship.toml")
}

var kittySettings = regexp.MustCompile(`(?m)^include\s+(\./)?ohmycap-settings\.conf\s*$`)

func (s System) kittyFiles(p palette.Palette) ([]dotfile, error) {
	dir := filepath.Join(s.Config, "kitty")
	files := []dotfile{{path: filepath.Join(dir, "ohmycap-settings.conf"), data: dotfiles.Read("kitty.conf")}}
	main := filepath.Join(dir, "kitty.conf")
	text, err := readOptional(main)
	if err != nil {
		return nil, err
	}
	if !kittySettings.MatchString(text) {
		const include = "# Settings of ohmycap\ninclude ohmycap-settings.conf\n"
		// The colors stay last: go before them when they are already there.
		if at := kittyInclude.FindStringIndex(text); at != nil {
			i := at[0]
			if before, ok := strings.CutSuffix(text[:i], "# Colors of the ohmycap theme\n"); ok {
				i = len(before)
			}
			text = text[:i] + include + "\n" + text[i:]
		} else {
			text = appendBlock(text, include)
		}
	}
	if s.Current() != "" {
		files = append(files, dotfile{path: filepath.Join(dir, "ohmycap.conf"), data: []byte(render.Kitty(p))})
		text = withKittyColors(text)
	}
	return append(files, dotfile{path: main, data: []byte(text), edit: true}), nil
}

// setLine replaces the "key = value" line of key, or adds it at the end.
func setLine(text, key, line string) string {
	re := regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(key) + `[ \t]*=.*$`)
	if re.MatchString(text) {
		return re.ReplaceAllLiteralString(text, line)
	}
	if text != "" && !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	return text + line + "\n"
}

// setDefaultApp makes app open the types, and keeps every other line of a
// mimeapps.list.
func setDefaultApp(text, app string, types []string) string {
	const header = "[Default Applications]"
	missing := make(map[string]bool, len(types))
	for _, t := range types {
		missing[t] = true
	}
	var lines []string
	if text != "" {
		lines = strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	}
	inside, end := false, -1 // end: where the section takes more lines
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "[") {
			inside = trimmed == header
		}
		if !inside || trimmed == "" {
			continue
		}
		end = i + 1
		key, _, ok := strings.Cut(trimmed, "=")
		if key = strings.TrimSpace(key); ok && slices.Contains(types, key) {
			lines[i] = key + "=" + app
			delete(missing, key)
		}
	}
	var added []string
	for _, t := range types {
		if missing[t] {
			added = append(added, t+"="+app)
		}
	}
	if end < 0 && len(added) > 0 {
		if len(lines) > 0 {
			lines = append(lines, "")
		}
		lines = append(lines, header)
		end = len(lines)
	}
	if len(added) > 0 {
		lines = append(lines[:end], append(added, lines[end:]...)...)
	}
	return strings.Join(lines, "\n") + "\n"
}

// palette of the theme in use, or of the default one before the first choice.
func (s System) palette() (palette.Palette, error) {
	themes, errs := theme.List(s.ThemesDir())
	t, ok := theme.Find(themes, s.Current())
	if !ok {
		t, ok = theme.Find(themes, theme.Default)
	}
	if !ok {
		return palette.Palette{}, errors.Join(errs...)
	}
	return t.Palette, nil
}

func (s System) dotfilesPage() Page {
	return Page{Name: "dotfiles", Title: "Dotfiles", List: s.dotfileEntries, Set: s.setDotfile}
}

func (s System) dotfileEntries() ([]Entry, error) {
	p, err := s.palette()
	if err != nil {
		return nil, err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	short := func(path string) string {
		if rest, ok := strings.CutPrefix(path, home+"/"); ok {
			return "~/" + rest
		}
		return path
	}
	var entries []Entry
	var errs []error // one unreadable file doesn't hide the other entries
	for _, set := range s.dotfileSets() {
		files, err := set.files(p)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", set.name, err))
			continue
		}
		e := Entry{Name: set.name, Title: set.title, Group: set.group, About: []string{set.about}, On: true,
			Does: "writes these files", State: "written"}
		var replaced []string
		var failed error
		for _, f := range files {
			e.About = append(e.About, "Writes "+short(f.path))
			now, err := os.ReadFile(f.path)
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				failed = fmt.Errorf("%s: %w", set.name, err)
				break
			}
			if err != nil || !bytes.Equal(now, f.data) {
				e.On, e.State = false, "not written"
				if err == nil && !f.edit {
					replaced = append(replaced, short(f.path))
				}
			}
		}
		if failed != nil {
			errs = append(errs, failed)
			continue
		}
		if !s.Has(set.binary) {
			e.About = append(e.About, "Not installed: get it in Programs")
		}
		switch {
		case e.On:
			e.Locked = "already in use; z takes back the last change"
		case len(replaced) > 0:
			e.Ask = "Replace your " + strings.Join(replaced, " and ") + "? z brings it back."
		}
		entries = append(entries, e)
	}
	if shell, err := s.loginShellEntry(); err != nil {
		errs = append(errs, err)
	} else {
		entries = append(entries, shell)
	}
	return entries, errors.Join(errs...)
}

func (s System) setDotfile(name string, on bool) error {
	for _, set := range s.dotfileSets() {
		if set.name != name {
			continue
		}
		if !on {
			return errors.New("z takes back the last change")
		}
		p, err := s.palette()
		if err != nil {
			return err
		}
		files, err := set.files(p)
		if err != nil {
			return err
		}
		r := s.History().Begin("Dotfiles: " + name)
		for _, f := range files {
			if err := r.WriteFile(f.path, f.data); err != nil {
				return err
			}
		}
		if name == "kitty" {
			s.reloadKitty()
		}
		return nil
	}
	return fmt.Errorf("unknown dotfile %q", name)
}

const fish = "/usr/bin/fish"

// The login shell is not a file of the user, so z does not cover it.
func (s System) loginShellEntry() (Entry, error) {
	e := Entry{Name: "login-shell", Title: "fish as login shell", Group: "Defaults",
		About: []string{"Changes your login shell with chsh, from the next login on"}}
	shell, err := loginShell()
	if err != nil {
		return e, err
	}
	e.On = shell == fish
	if e.On {
		e.Command, e.Ask = []string{"chsh", "-s", "/bin/bash"}, "Go back to bash as your login shell?"
		return e, nil
	}
	e.Command, e.Ask = []string{"chsh", "-s", fish}, "Make fish your login shell?"
	if _, err := os.Stat(fish); err != nil {
		e.Locked = "install fish first, in Programs"
	}
	return e, nil
}

// ponytail: reads /etc/passwd only; use getent if network accounts matter.
func loginShell() (string, error) {
	u, err := user.Current()
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile("/etc/passwd")
	if err != nil {
		return "", err
	}
	for line := range strings.Lines(string(data)) {
		if f := strings.Split(strings.TrimSuffix(line, "\n"), ":"); len(f) == 7 && f[0] == u.Username {
			return f[6], nil
		}
	}
	return "", nil
}
