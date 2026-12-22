package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"runtime/debug"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/shenri1/ohmycap/internal/apply"
	"github.com/shenri1/ohmycap/internal/history"
	"github.com/shenri1/ohmycap/internal/theme"
	"github.com/shenri1/ohmycap/internal/ui"
)

// version is set with -ldflags "-X main.version=..."; otherwise it comes from
// the module version embedded by `go install`.
var version = ""

func buildVersion() string {
	if version != "" {
		return version
	}
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" {
		return strings.TrimPrefix(bi.Main.Version, "v")
	}
	return "dev"
}

const usage = `Usage:
  ohmycap                    open the interface
  ohmycap theme list         list the themes; * marks the one in use
  ohmycap theme set NAME     apply a theme
  ohmycap undo [--force]     take back the last change; --force also drops
                             edits made since to the same files
  ohmycap --version
`

func main() {
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Usage = func() { fmt.Fprint(flag.CommandLine.Output(), usage) }
	flag.Parse()
	if *showVersion {
		fmt.Println("ohmycap " + buildVersion())
		return
	}
	if err := run(flag.Args()); err != nil {
		fmt.Fprintln(os.Stderr, "ohmycap:", err)
		os.Exit(1)
	}
}

var errUsage = errors.New("unknown command; see ohmycap --help")

func run(args []string) error {
	// As root it would change root's desktop, not the user's.
	if os.Geteuid() == 0 {
		return errors.New("run it as your own user, not as root")
	}
	sys, err := apply.NewSystem()
	if err != nil {
		return err
	}
	switch strings.Join(args[:min(2, len(args))], " ") {
	case "":
		themes, errs := theme.List(sys.ThemesDir())
		_, err := tea.NewProgram(ui.New(sys, themes, errs), tea.WithAltScreen()).Run()
		return err
	case "theme list":
		themes, errs := theme.List(sys.ThemesDir())
		for _, t := range themes {
			mark := " "
			if t.Name == sys.Current() {
				mark = "*"
			}
			fmt.Println(mark, t.Name)
		}
		return errors.Join(errs...)
	case "theme set":
		if len(args) != 3 {
			return errUsage
		}
		themes, _ := theme.List(sys.ThemesDir())
		t, ok := theme.Find(themes, args[2])
		if !ok {
			return fmt.Errorf("no theme called %q; see ohmycap theme list", args[2])
		}
		return sys.Theme(t)
	case "undo", "undo --force":
		op, err := sys.Undo(len(args) == 2)
		var changed *history.ChangedError
		if errors.As(err, &changed) {
			return fmt.Errorf("%w; ohmycap undo --force drops those edits", err)
		}
		if err == nil {
			fmt.Println("Undone:", op.Title)
		}
		return err
	}
	return errUsage
}
