package apply

import (
	"fmt"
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

func (s System) writeGlobal(key, value string) error {
	group, name, _ := strings.Cut(key, "/")
	args := []string{"--file", "kdeglobals", "--group", group, "--key", name}
	if value == absent {
		args = append(args, "--delete")
	} else {
		args = append(args, "--", value)
	}
	_, err := s.Run("kwriteconfig6", args...)
	return err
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

func (s System) restoreDesktop(settings map[string]string) error {
	for key, value := range settings {
		if key == schemeKey {
			continue
		}
		if err := s.writeGlobal(key, value); err != nil {
			return fmt.Errorf("restoring %s: %w", key, err)
		}
	}
	// Last: applying a scheme repaints with the settings above.
	if scheme, ok := settings[schemeKey]; ok {
		if scheme == absent || scheme == "" {
			scheme = "BreezeLight" // Plasma's own default
		}
		now, err := s.readGlobal(schemeKey)
		if err != nil {
			return err
		}
		return s.setScheme(scheme, now == scheme)
	}
	return nil
}
