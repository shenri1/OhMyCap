package main

import (
	"cmp"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime/debug"
	"slices"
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
  ohmycap PAGE list          list a page; * marks what is on, x what is locked
  ohmycap PAGE set NAME      turn an entry on
  ohmycap PAGE unset NAME    turn it off; --yes, last, answers the question
                             in debloat, set removes the app or deletes the
                             files it left
                             PAGE is dotfiles, languages, programs, kde or
                             debloat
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
	for _, p := range sys.Pages() {
		if p.Name == args[0] {
			return page(p, args[1:])
		}
	}
	return errUsage
}

// page runs list, set or unset on one of the pages.
func page(p apply.Page, args []string) error {
	list := len(args) == 1 && args[0] == "list"
	yes := len(args) == 3 && args[2] == "--yes"
	if !list && !((len(args) == 2 || yes) && (args[0] == "set" || args[0] == "unset")) {
		return errUsage
	}
	// Some entries can fail their check while the others are fine.
	entries, listErr := p.List()
	if list {
		for _, e := range entries {
			mark := " "
			if e.On {
				mark = "*"
			} else if e.Locked != "" {
				mark = "x"
			}
			fmt.Printf("%s %s  %s\n", mark, e.Name, e.Title)
		}
		return listErr
	}
	name, on := args[1], args[0] == "set"
	i := slices.IndexFunc(entries, func(e apply.Entry) bool { return e.Name == name })
	if i < 0 {
		return errors.Join(fmt.Errorf("no %q in %s; see ohmycap %s list", name, p.Name, p.Name), listErr)
	}
	e, state := entries[i], "off"
	if on {
		state = "on"
	}
	// Without either, its check failed and nothing is known about it.
	if e.Command == nil && p.Set == nil {
		return errors.Join(fmt.Errorf("%s can't be changed", e.Title), listErr)
	}
	if e.On == on {
		fmt.Printf("%s is already %s.\n", e.Title, cmp.Or(e.State, state))
		return nil
	}
	if e.Locked != "" {
		return fmt.Errorf("%s: %s", e.Title, e.Locked)
	}
	if e.Ask != "" && !yes {
		ok, err := confirm(e.Ask)
		if err != nil || !ok {
			if err == nil {
				fmt.Println("Nothing changed.")
			}
			return err
		}
	}
	if e.Command == nil {
		if err := p.Set(e.Name, on); err != nil {
			return err
		}
		// State tells how it was, not how it is now.
		if e.State != "" {
			state = "done"
		}
		fmt.Printf("%s: %s.\n", e.Title, state)
		return nil
	}
	command := exec.Command(e.Command[0], e.Command[1:]...)
	command.Stdin, command.Stdout, command.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := command.Run(); err != nil {
		return fmt.Errorf("%s: %w", e.Title, err)
	}
	return nil
}

var errNoTerminal = errors.New("no terminal to answer in; add --yes")

func confirm(question string) (bool, error) {
	fmt.Println(question)
	info, err := os.Stdin.Stat()
	if err != nil {
		return false, err
	}
	if info.Mode()&os.ModeCharDevice == 0 {
		return false, errNoTerminal
	}
	fmt.Print("[y/N] ")
	var answer string
	// An empty line is an error to Scanln, and means no. The end of the input
	// is /dev/null, which looks like a terminal above.
	if _, err := fmt.Scanln(&answer); errors.Is(err, io.EOF) {
		return false, errNoTerminal
	}
	return strings.EqualFold(answer, "y") || strings.EqualFold(answer, "yes"), nil
}
