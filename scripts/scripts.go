// Package scripts holds the shell scripts that install and remove things. Each
// one also runs by itself: scripts/programs/docker.sh install|remove|status.
package scripts

import (
	"embed"
	"fmt"
	"path"
	"strings"
)

//go:embed lib.sh debloat.sh languages/*.sh programs/*.sh
var files embed.FS

const sourceLib = `source "$(dirname "$0")/../lib.sh"`

type Script struct {
	Name  string // the file without .sh
	Title string
	Group string
	About []string // where it comes from and what to know before
	text  string
}

// Command returns the program and arguments that run an action of the script:
// install, remove or status.
func (s Script) Command(action string) []string {
	return []string{"bash", "-c", s.text, s.Name + ".sh", action}
}

// Debloat returns the text of debloat.sh, to run with "bash -c". It sits beside
// lib.sh, so its source line differs from the others.
func Debloat() (string, error) {
	lib, err := files.ReadFile("lib.sh")
	if err != nil {
		return "", err
	}
	data, err := files.ReadFile("debloat.sh")
	return strings.Replace(string(data), `source "$(dirname "$0")/lib.sh"`, string(lib), 1), err
}

// List returns the scripts of a folder, by file name.
func List(folder string) ([]Script, error) {
	lib, err := files.ReadFile("lib.sh")
	if err != nil {
		return nil, err
	}
	entries, err := files.ReadDir(folder)
	if err != nil {
		return nil, err
	}
	var out []Script
	for _, e := range entries {
		data, err := files.ReadFile(path.Join(folder, e.Name()))
		if err != nil {
			return nil, err
		}
		// Embedded, the script has no folder to find lib.sh in.
		s := Script{Name: strings.TrimSuffix(e.Name(), ".sh"), text: strings.Replace(string(data), sourceLib, string(lib), 1)}
		// The header: "# Title: Docker", up to the first line that isn't a comment.
		for line := range strings.Lines(string(data)) {
			if !strings.HasPrefix(line, "#") {
				break
			}
			key, value, _ := strings.Cut(strings.TrimSpace(strings.TrimPrefix(line, "#")), ": ")
			switch key {
			case "Title":
				s.Title = value
			case "Group":
				s.Group = value
			case "Source":
				s.About = append(s.About, "From: "+value)
			case "Note":
				s.About = append(s.About, value)
			}
		}
		if s.Title == "" || s.Group == "" {
			return nil, fmt.Errorf("%s/%s: no Title or Group in the header", folder, e.Name())
		}
		out = append(out, s)
	}
	return out, nil
}
