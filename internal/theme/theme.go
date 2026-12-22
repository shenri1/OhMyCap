// Package theme finds themes: the ones built in and the user's own.
package theme

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/shenri1/ohmycap/internal/palette"
)

//go:embed themes/*.toml
var builtin embed.FS

// Default is used until the user picks a theme.
const Default = "ayu-dark"

// A name becomes part of file paths.
var validName = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)

type Theme struct {
	Name    string
	Title   string
	User    bool // from the user's folder, not built in
	Palette palette.Palette
}

// List returns every theme by name. A file in userDir replaces the built-in
// theme with its name. Files that can't be read are reported and left out.
func List(userDir string) ([]Theme, []error) {
	found := make(map[string]Theme)
	var errs []error
	add := func(file string, data []byte, err error, user bool) {
		name, ok := strings.CutSuffix(filepath.Base(file), ".toml")
		if !ok {
			return
		}
		if err == nil && !validName.MatchString(name) {
			err = fmt.Errorf("use only a-z, 0-9, - and _ in the name")
		}
		var p palette.Palette
		if err == nil {
			p, err = palette.Parse(data)
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("theme %s: %w", file, err))
			return
		}
		found[name] = Theme{Name: name, Title: title(name), User: user, Palette: p}
	}

	entries, _ := builtin.ReadDir("themes") // embedded: it can't fail
	for _, e := range entries {
		data, err := builtin.ReadFile("themes/" + e.Name())
		add(e.Name(), data, err, false)
	}
	files, _ := filepath.Glob(filepath.Join(userDir, "*.toml")) // no folder, no themes
	for _, f := range files {
		data, err := os.ReadFile(f)
		add(f, data, err, true)
	}

	out := make([]Theme, 0, len(found))
	for _, t := range found {
		out = append(out, t)
	}
	slices.SortFunc(out, func(a, b Theme) int { return strings.Compare(a.Name, b.Name) })
	return out, errs
}

func Find(themes []Theme, name string) (Theme, bool) {
	i := slices.IndexFunc(themes, func(t Theme) bool { return t.Name == name })
	if i < 0 {
		return Theme{}, false
	}
	return themes[i], true
}

func title(name string) string {
	switch name {
	case "ohmycap":
		return "OhMyCap"
	case "ohmydebn":
		return "OhMyDebn"
	}
	words := strings.FieldsFunc(name, func(r rune) bool { return r == '-' || r == '_' })
	for i, w := range words {
		words[i] = strings.ToUpper(w[:1]) + w[1:]
	}
	return strings.Join(words, " ")
}
