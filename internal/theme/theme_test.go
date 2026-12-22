package theme

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBuiltinsLoad(t *testing.T) {
	themes, errs := List(t.TempDir())
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	if len(themes) != 27 {
		t.Errorf("got %d themes, want 27", len(themes))
	}
	if _, ok := Find(themes, Default); !ok {
		t.Errorf("the default theme %q is missing", Default)
	}
}

func TestUserThemes(t *testing.T) {
	dir := t.TempDir()
	write := func(name, text string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("nord.toml", "background = \"#010203\"\nforeground = \"#ffffff\"")
	write("broken.toml", "background = 1")
	write("Bad Name.toml", "background = \"#010203\"\nforeground = \"#ffffff\"")

	themes, errs := List(dir)
	if len(errs) != 2 {
		t.Errorf("got %v, want two errors", errs)
	}
	nord, _ := Find(themes, "nord")
	if !nord.User || nord.Palette.Get("background") != "#010203" {
		t.Errorf("the user's nord didn't replace the built-in one: %+v", nord)
	}
}

func TestTitle(t *testing.T) {
	for name, want := range map[string]string{"catppuccin-latte": "Catppuccin Latte", "ohmycap": "OhMyCap"} {
		if got := title(name); got != want {
			t.Errorf("title(%q) = %q, want %q", name, got, want)
		}
	}
}
