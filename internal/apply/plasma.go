package apply

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/shenri1/ohmycap/internal/history"
	"github.com/shenri1/ohmycap/internal/render"
	"github.com/shenri1/ohmycap/internal/theme"
)

const (
	schemeKey = "General/ColorScheme"
	// absent stands for a setting that isn't in the file. No real value has it.
	absent = "\x00"
)

// overrides are the settings that would repaint over a color scheme.
var overrides = []struct{ key, value string }{
	{"General/AccentColor", absent}, // an accent picked in System Settings
	{"General/accentColorFromWallpaper", "false"},
	{"KDE/AutomaticLookAndFeel", "false"}, // the day and night switch
}

func (s System) readGlobal(key string) (string, error) {
	group, name, _ := strings.Cut(key, "/")
	out, err := s.Run("kreadconfig6", "--file", "kdeglobals", "--group", group, "--key", name, "--default", "ohmycap-absent")
	if out == "ohmycap-absent" {
		out = absent
	}
	return out, err
}

// splitKey reads a history key: "Group/Key" in kdeglobals, or "file:Group/Key".
func splitKey(key string) (file, setting string) {
	if file, setting, ok := strings.Cut(key, ":"); ok {
		return file, setting
	}
	return "kdeglobals", key
}

func isFont(setting string) bool {
	return strings.HasSuffix(strings.ToLower(setting), "font") || setting == "General/fixed"
}

func (s System) writeGlobal(key, value string) error {
	file, setting := splitKey(key)
	group, name, _ := strings.Cut(setting, "/")
	args := []string{"--file", file, "--group", group, "--key", name}
	if setting == animationKey || isFont(setting) {
		args = append(args, "--notify") // open programs, and GTK's settings, follow at once
	}
	if value == absent {
		args = append(args, "--delete")
	} else {
		args = append(args, "--", value)
	}
	_, err := s.Run("kwriteconfig6", args...)
	return err
}

// restoreGlobal writes back a setting of the user's own file. Where the system
// has a default, --delete leaves a "key[$d]" line that hides the default too, so
// a setting that wasn't in the file needs that line gone.
func (s System) restoreGlobal(key, value string) error {
	if err := s.writeGlobal(key, value); err != nil || value != absent {
		return err
	}
	file, setting := splitKey(key)
	group, name, _ := strings.Cut(setting, "/")
	path, err := filepath.EvalSymlinks(filepath.Join(s.Config, file))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var text strings.Builder
	inside := false
	for line := range strings.Lines(string(data)) {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "[") {
			inside = trimmed == "["+group+"]"
		}
		if !inside || trimmed != name+"[$d]" {
			text.WriteString(line)
		}
	}
	if text.Len() == len(data) {
		return nil
	}
	return history.Replace(path, []byte(text.String()), info.Mode().Perm())
}

func schemeID(name string) string {
	id := "OhMyCap"
	for _, part := range strings.FieldsFunc(name, func(r rune) bool { return r == '-' || r == '_' }) {
		id += strings.ToUpper(part[:1]) + part[1:]
	}
	return id
}

func (s System) plasma(r *history.Recorder, t theme.Theme) error {
	if !s.Has("plasma-apply-colorscheme") {
		return nil
	}
	id := schemeID(t.Name)
	file := filepath.Join(s.Data, "color-schemes", id+".colors")
	text := render.Plasma(t.Palette, id, "OhMyCap "+t.Title)
	old, err := readOptional(file)
	if err != nil {
		return err
	}
	if err := r.WriteFile(file, []byte(text)); err != nil {
		return err
	}
	before, err := s.readGlobal(schemeKey)
	if err != nil {
		return err
	}
	repaint := before != id || old != text
	if repaint {
		if err := r.Desktop(schemeKey, before); err != nil {
			return err
		}
	}
	for _, o := range overrides {
		value, err := s.readGlobal(o.key)
		if err != nil {
			return err
		}
		if value == o.value {
			continue
		}
		if err := r.Desktop(o.key, value); err != nil {
			return err
		}
		if err := s.writeGlobal(o.key, o.value); err != nil {
			return err
		}
	}
	if !repaint {
		return nil
	}
	return s.setScheme(id, before == id)
}

// setScheme changes Plasma's colors. Plasma does nothing when told to use the
// scheme it already has, so after the file changed it has to leave it first.
func (s System) setScheme(id string, changed bool) error {
	if changed {
		if _, err := s.Run("plasma-apply-colorscheme", "BreezeDark"); err != nil {
			return err
		}
	}
	_, err := s.Run("plasma-apply-colorscheme", id)
	return err
}

// Undo takes back the newest change.
func (s System) Undo(force bool) (history.Operation, error) {
	op, err := s.History().Undo(force, s.restoreDesktop)
	if err == nil {
		s.reloadKitty()
	}
	return op, err
}

// restoreDesktop puts back all it can and reports everything that failed.
func (s System) restoreDesktop(settings map[string]string) error {
	var errs []error
	fail := func(key string, err error) {
		if err != nil {
			errs = append(errs, fmt.Errorf("restoring %s: %w", key, err))
		}
	}
	effects := map[string]bool{}
	var fonts, kwin bool
	for key, value := range settings {
		switch key {
		case schemeKey:
		case panelKey:
			var list []panel
			err := json.Unmarshal([]byte(value), &list)
			if err == nil {
				err = s.writePanels(list)
			}
			fail(key, err)
		case iconsKey, cursorKey:
			fail(key, s.restoreTheme(key, value))
		default:
			fail(key, s.restoreGlobal(key, value))
			file, setting := splitKey(key)
			group, name, _ := strings.Cut(setting, "/")
			switch {
			case file == "kwinrc" && group == "Plugins":
				id := strings.TrimSuffix(name, "Enabled")
				effects[id] = value == "true" || value == absent && effectDefaults[id]
			case file == "kwinrc" || setting == animationKey:
				kwin = true
			case isFont(setting):
				fonts = true
			}
		}
	}
	if fonts {
		fail("fonts", s.refreshFonts())
	}
	if len(effects) > 0 {
		fail("effects", s.reloadEffects(effects))
	} else if kwin {
		fail("window manager", s.reconfigureKWin())
	}
	// Last: applying a scheme repaints with the settings above.
	if scheme, ok := settings[schemeKey]; ok {
		if scheme == absent || scheme == "" {
			scheme = "BreezeLight" // Plasma's own default
		}
		now, err := s.readGlobal(schemeKey)
		if err == nil {
			err = s.setScheme(scheme, now == scheme)
		}
		fail(schemeKey, err)
	}
	return errors.Join(errs...)
}
