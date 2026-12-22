// Package history remembers what was there before each change, so it can be
// undone. An operation is one thing the user did, such as applying a theme; it
// may touch many files and desktop settings.
package history

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"time"
)

type File struct {
	Path    string      `json:"path"`
	Existed bool        `json:"existed"`
	Before  []byte      `json:"before,omitempty"`
	Mode    fs.FileMode `json:"mode,omitempty"`
	After   string      `json:"after"` // SHA-256 of what was written
}

type Operation struct {
	Title string    `json:"title"`
	Time  time.Time `json:"time"`
	Files []File    `json:"files,omitempty"`
	// Desktop holds the previous value of each desktop setting changed. What
	// the keys mean is up to the caller.
	Desktop map[string]string `json:"desktop,omitempty"`
}

// Log is stored as one JSON file per operation, named by order.
type Log struct{ dir string }

func Open(dir string) *Log { return &Log{dir: dir} }

func (l *Log) names() []string {
	files, _ := filepath.Glob(filepath.Join(l.dir, "*.json")) // no folder: no history
	slices.Sort(files)
	return files
}

// List returns the operations that can be undone, newest first.
func (l *Log) List() ([]Operation, error) {
	names := l.names()
	out := make([]Operation, 0, len(names))
	for _, name := range slices.Backward(names) {
		op, err := read(name)
		if err != nil {
			return out, err
		}
		out = append(out, op)
	}
	return out, nil
}

func read(name string) (Operation, error) {
	var op Operation
	data, err := os.ReadFile(name)
	if err != nil {
		return op, err
	}
	if err := json.Unmarshal(data, &op); err != nil {
		return op, fmt.Errorf("%s: %w", name, err)
	}
	return op, nil
}

// Recorder collects one operation.
type Recorder struct {
	log  *Log
	name string
	op   Operation
}

func (l *Log) Begin(title string) *Recorder {
	next := 1
	if names := l.names(); len(names) > 0 {
		fmt.Sscanf(filepath.Base(names[len(names)-1]), "%d.json", &next)
		next++
	}
	return &Recorder{
		log:  l,
		name: filepath.Join(l.dir, fmt.Sprintf("%06d.json", next)),
		op:   Operation{Title: title, Time: time.Now(), Desktop: make(map[string]string)},
	}
}

// The record reaches the disk before the change does, so a crash in between
// can still be undone.
func (r *Recorder) save() error {
	data, err := json.Marshal(r.op)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(r.log.dir, 0o700); err != nil {
		return err
	}
	return replace(r.name, data, 0o600)
}

// WriteFile writes a file, remembering what it replaces. A file that already
// has this content is left alone and not recorded.
func (r *Recorder) WriteFile(path string, data []byte) error {
	// Dotfiles are often links into a repository: change the file, keep the link.
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real
	}
	f := File{Path: path, Mode: 0o644, After: sum(data)}
	before, err := os.ReadFile(path)
	switch {
	case err == nil:
		if sum(before) == f.After {
			return nil
		}
		info, err := os.Stat(path)
		if err != nil {
			return err
		}
		f.Existed, f.Before, f.Mode = true, before, info.Mode().Perm()
	case !errors.Is(err, fs.ErrNotExist):
		return err
	}
	if i := slices.IndexFunc(r.op.Files, func(o File) bool { return o.Path == path }); i >= 0 {
		r.op.Files[i].After = f.After // the first "before" is the one to go back to
	} else {
		r.op.Files = append(r.op.Files, f)
	}
	if err := r.save(); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return replace(path, data, f.Mode)
}

// Desktop remembers the current value of a desktop setting about to change.
func (r *Recorder) Desktop(key, value string) error {
	if _, ok := r.op.Desktop[key]; ok {
		return nil
	}
	r.op.Desktop[key] = value
	return r.save()
}

// ChangedError lists files edited since the operation. Undoing would lose
// those edits.
type ChangedError struct{ Paths []string }

func (e *ChangedError) Error() string {
	return fmt.Sprintf("edited since then: %v", e.Paths)
}

// Undo takes back the newest operation. restoreDesktop puts its desktop
// settings back. Unless force is set, files edited since are not touched: Undo
// returns a *ChangedError and changes nothing.
func (l *Log) Undo(force bool, restoreDesktop func(map[string]string) error) (Operation, error) {
	names := l.names()
	if len(names) == 0 {
		return Operation{}, errors.New("nothing to undo")
	}
	name := names[len(names)-1]
	op, err := read(name)
	if err != nil {
		return op, err
	}
	if !force {
		var changed []string
		for _, f := range op.Files {
			now, err := os.ReadFile(f.Path)
			if err != nil && !errors.Is(err, fs.ErrNotExist) {
				return op, err
			}
			// Still the old content means the change never reached the disk.
			untouched := err == nil && (sum(now) == f.After || f.Existed && sum(now) == sum(f.Before))
			gone := err != nil && !f.Existed
			if !untouched && !gone {
				changed = append(changed, f.Path)
			}
		}
		if len(changed) > 0 {
			return op, &ChangedError{Paths: changed}
		}
	}
	for _, f := range op.Files {
		if f.Existed {
			err = replace(f.Path, f.Before, f.Mode)
		} else if err = os.Remove(f.Path); errors.Is(err, fs.ErrNotExist) {
			err = nil
		}
		if err != nil {
			return op, err
		}
	}
	if len(op.Desktop) > 0 {
		if err := restoreDesktop(op.Desktop); err != nil {
			return op, err
		}
	}
	return op, os.Remove(name)
}

func sum(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

// replace swaps the file in one step: readers see the old one or the new one.
func replace(path string, data []byte, mode fs.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // fails harmlessly after the rename
	_, err = tmp.Write(data)
	if err := errors.Join(err, tmp.Chmod(mode), tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
