package apply

import (
	"errors"
	"os/exec"
	"slices"
	"strings"
	"sync"

	"github.com/shenri1/ohmycap/scripts"
)

// scriptsPage lists the scripts of a folder. What they do is not in the
// history: installing is undone by removing.
func (s System) scriptsPage(name, title string) Page {
	return Page{Name: name, Title: title, List: func() ([]Entry, error) {
		list, err := scripts.List(name)
		if err != nil {
			return nil, err
		}
		entries, errs := make([]Entry, len(list)), make([]error, len(list))
		var wg sync.WaitGroup
		for i, script := range list {
			wg.Add(1)
			go func() {
				defer wg.Done()
				entries[i], errs[i] = s.scriptEntry(script)
			}()
		}
		wg.Wait()
		slices.SortStableFunc(entries, func(a, b Entry) int { return strings.Compare(a.Group, b.Group) })
		return entries, errors.Join(errs...)
	}}
}

func (s System) scriptEntry(script scripts.Script) (Entry, error) {
	e := Entry{Name: script.Name, Title: script.Title, Group: script.Group, About: script.About}
	command := script.Command("status")
	_, err := s.Run(command[0], command[1:]...)
	var exit *exec.ExitError
	if err != nil && !(errors.As(err, &exit) && exit.ExitCode() == 1) {
		return e, err
	}
	e.On = err == nil
	action, question := "install", "Install "
	e.Does, e.State = "installs it", "not installed"
	if e.On {
		action, question = "remove", "Remove "
		e.Does, e.State = "removes it", "installed"
	}
	e.Command, e.Ask = script.Command(action), question+e.Title+"? z can't take this back."
	return e, nil
}
