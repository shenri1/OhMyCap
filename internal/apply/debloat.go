package apply

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/shenri1/ohmycap/scripts"
)

const (
	appsGroup     = "Apps"
	defaultsGroup = "Defaults"
	filesGroup    = "Files left behind"
	terminalEntry = "default-terminal"
	terminalTitle = "kitty as KDE's terminal"
	filesSuffix   = "-files"
	packagePrefix = "package-"
	flatpakPrefix = "flatpak-"
	filePrefix    = "file-"
	needed        = "the system needs it"
	// What "debloat.sh protect" writes.
	protectionFile = "/etc/dnf/protected.d/ohmycap.conf"
)

// bloat is an app the debloat can remove. Every path it deletes comes from here.
type bloat struct {
	name, title string
	packages    []string // one ending in * is a prefix
	data        []string // names that stand for the usual files of a KDE app
	extra       []string // "config/...", "data/..." or "cache/..."
}

// plain is an app whose entry, package and files share a name.
func plain(name, title string, more ...string) bloat {
	return bloat{name: name, title: title, packages: append([]string{name}, more...), data: []string{name}}
}

var bloatApps = []bloat{
	/*Obs.: Konsole, at first, should NOT be removed.*/
	{name: "konsole", title: "Konsole", packages: []string{"konsole"}, extra: []string{"config/konsolesshconfig"}},
	{name: "kate", title: "Kate", packages: []string{"kate", "kate-plugins"}, data: []string{"kate"},
		extra: []string{"config/kate-externaltoolspluginrc"}},
	{name: "neovim", title: "Neovim", packages: []string{"neovim"}, data: []string{"nvim"}},
	plain("kdenlive", "Kdenlive"),
	{name: "kdeconnect", title: "KDE Connect",
		packages: []string{"kde-connect", "kdeconnectd", "kde-connect-libs", "kde-connect-nautilus"},
		data:     []string{"kdeconnect", "kdeconnect.app", "kdeconnect.daemon"}},
	{name: "krita", title: "Krita", packages: []string{"krita", "krita-libs"}, data: []string{"krita"},
		extra: []string{"config/kritadisplayrc", "config/kritashortcutsrc"}},
	{name: "kwalletmanager", title: "KWalletManager",
		packages: []string{"kwalletmanager", "kwalletmanager5", "kwalletmanager6"},
		data:     []string{"kwalletmanager", "kwalletmanager5"}},
	plain("kfind", "KFind"),
	plain("kcharselect", "KCharSelect"),
	plain("skanlite", "Skanlite"),
	plain("skanpage", "Skanpage"),
	plain("kgpg", "KGpg"),
	plain("kmines", "KMines"),
	plain("kmahjongg", "KMahjongg"),
	plain("qrca", "Qrca"),
	plain("krdc", "KRDC", "krdc-libs"),
	plain("krfb", "KRFB", "krfb-libs"),
	plain("kleopatra", "Kleopatra", "kleopatra-libs"),
	plain("akregator", "Akregator", "akregator-libs"),
	plain("kontact", "Kontact", "kontact-libs"),
	{name: "elisa", title: "Elisa", packages: []string{"elisa-player", "elisa"}, data: []string{"elisa"}},
	plain("kpat", "KPatience"),
	{name: "kmail", title: "KMail", packages: []string{"kmail", "kmail-libs", "kmail-account-wizard"},
		data: []string{"kmail2", "kmail"}},
	{name: "dragonplayer", title: "Dragon Player", packages: []string{"dragon", "dragonplayer"},
		data: []string{"dragonplayer"}},
	{name: "neochat", title: "NeoChat", packages: []string{"neochat"}, data: []string{"neochat"},
		extra: []string{"data/KDE/neochat", "cache/KDE/neochat", "config/KDE/neochat.conf"}},
	{name: "libreoffice", title: "LibreOffice", packages: []string{"libreoffice", "libreoffice-*"},
		data: []string{"libreoffice"}},
}

var terminalSettings = []struct{ key, value string }{
	{"General/TerminalApplication", "kitty"},
	{"General/TerminalService", "kitty.desktop"},
}

func cacheDir() (string, error) {
	if v := os.Getenv("XDG_CACHE_HOME"); filepath.IsAbs(v) {
		return v, nil
	}
	home, err := os.UserHomeDir()
	return filepath.Join(home, ".cache"), err
}

// bases are the only folders files are deleted from.
func (s System) bases() (map[string]string, error) {
	cache, err := cacheDir()
	return map[string]string{"config": s.Config, "data": s.Data, "state": s.State, "cache": cache}, err
}

func (a bloat) paths(bases map[string]string) []string {
	var out []string
	for _, n := range a.data {
		for _, p := range [][2]string{
			{"config", n + "rc"}, {"config", n}, {"cache", n}, {"data", n}, {"data", "kxmlgui5/" + n},
			{"state", n}, {"state", n + "rc"}, {"state", n + "staterc"},
		} {
			out = append(out, filepath.Join(bases[p[0]], p[1]))
		}
	}
	for _, e := range a.extra {
		base, rest, _ := strings.Cut(e, "/")
		out = append(out, filepath.Join(bases[base], rest))
	}
	return out
}

func (s System) installedPackages() ([]string, error) {
	out, err := s.Run("rpm", "-qa", "--qf", `%{NAME}\n`)
	if err != nil {
		return nil, err
	}
	list := strings.Fields(out)
	// An empty answer would offer the files of installed apps.
	if len(list) == 0 {
		return nil, errors.New("rpm listed no packages")
	}
	return list, nil
}

func (a bloat) installed(all []string) []string {
	var out []string
	for _, name := range all {
		if slices.ContainsFunc(a.packages, func(p string) bool {
			prefix, glob := strings.CutSuffix(p, "*")
			return name == p || glob && strings.HasPrefix(name, prefix)
		}) {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return slices.Compact(out) // two architectures of one package
}

// protected reports whether a file name belongs to keys, passwords or mail.
func protected(name string) bool {
	return name == ".gnupg" || name == "local-mail" || name == "kwalletrc" ||
		strings.HasPrefix(name, "kwalletd") || strings.HasPrefix(name, "akonadi")
}

// within reports whether path is strictly inside dir.
func within(dir, path string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != "." && filepath.IsLocal(rel)
}

// removable says why a path must not be deleted, or nil.
func removable(bases map[string]string, path string, info fs.FileInfo) error {
	base := ""
	for _, b := range bases {
		if within(b, path) && len(b) > len(base) {
			base = b
		}
	}
	if base == "" {
		return fmt.Errorf("%s: outside the folders of app files", path)
	}
	rel, err := filepath.Rel(base, path)
	if err != nil {
		return err
	}
	if slices.ContainsFunc(strings.Split(path, string(filepath.Separator)), protected) {
		return fmt.Errorf("%s: keys, passwords and mail are never deleted", path)
	}
	// A linked folder on the way would delete somewhere else.
	realBase, err := filepath.EvalSymlinks(base)
	if err != nil {
		return err
	}
	parent, err := filepath.EvalSymlinks(filepath.Dir(path))
	if err != nil {
		return err
	}
	if parent != filepath.Join(realBase, filepath.Dir(rel)) {
		return fmt.Errorf("%s: a folder above it is a link to somewhere else", path)
	}
	if info.Mode()&fs.ModeSymlink != 0 {
		return nil // only the link goes
	}
	// WalkDir doesn't follow links either.
	return filepath.WalkDir(path, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if protected(d.Name()) {
			return fmt.Errorf("%s: holds %s, which is never deleted", path, p)
		}
		return nil
	})
}

// sizeOf adds up the files under path. On an error the sum is what could be read.
func sizeOf(path string) (total int64, err error) {
	var errs []error
	walk := filepath.WalkDir(path, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			var info fs.FileInfo
			if info, err = d.Info(); err == nil {
				total += info.Size()
			}
		}
		errs = append(errs, err)
		return nil
	})
	return total, errors.Join(append(errs, walk)...)
}

func humanSize(n int64) string {
	size, unit := float64(n), 0
	units := []string{"B", "KiB", "MiB", "GiB", "TiB"}
	for size >= 1024 && unit < len(units)-1 {
		size, unit = size/1024, unit+1
	}
	if unit == 0 {
		return fmt.Sprintf("%d B", n)
	}
	return fmt.Sprintf("%.1f %s", size, units[unit])
}

// leftovers describes the files of an app that are on disk.
func leftovers(a bloat, bases map[string]string) (lines []string, total string) {
	var sum int64
	partial := false
	for _, p := range a.paths(bases) {
		info, err := os.Lstat(p)
		switch {
		case errors.Is(err, fs.ErrNotExist):
		case err != nil:
			lines, partial = append(lines, p+" (can't be read)"), true
		case info.Mode()&fs.ModeSymlink != 0:
			lines = append(lines, p+" (link: only the link is deleted)")
		default:
			size, err := sizeOf(p)
			text := humanSize(size)
			if err != nil {
				text, partial = "at least "+text, true
			}
			sum += size
			lines = append(lines, p+" ("+text+")")
		}
	}
	total = humanSize(sum)
	if partial {
		total = "at least " + total
	}
	return lines, total
}

func (s System) terminalIsKitty() (bool, error) {
	for _, t := range terminalSettings {
		value, err := s.readGlobal(t.key)
		if err != nil || value != t.value {
			return false, err
		}
	}
	return true, nil
}

func (s System) debloatList() ([]Entry, error) {
	all, err := s.installedPackages()
	if err != nil {
		return nil, err
	}
	bases, err := s.bases()
	if err != nil {
		return nil, err
	}
	script, err := scripts.Debloat()
	if err != nil {
		return nil, err
	}
	isDefault, err := s.terminalIsKitty()
	if err != nil {
		return nil, err
	}
	kitty := slices.Contains(all, "kitty") || s.Has("kitty")

	var apps, files []Entry
	konsole := false
	for _, a := range bloatApps {
		e := Entry{Name: a.name, Title: a.title, Group: appsGroup}
		if packages := a.installed(all); len(packages) > 0 {
			e.Does, e.State = "removes it", "installed"
			e.About = []string{"Packages: " + strings.Join(packages, ", ")}
			e.Command = append([]string{"bash", "-c", script, "debloat.sh", "remove"}, packages...)
			e.Ask = "Remove " + a.title + "? z can't take this back."
			if a.name == "konsole" {
				konsole = true
				if !kitty {
					e.Locked = "install kitty first"
				} else if !isDefault {
					e.Locked = "make kitty KDE's terminal first, under " + defaultsGroup
				}
			}
			apps = append(apps, e)
			continue
		}
		lines, total := leftovers(a, bases)
		if len(lines) == 0 {
			continue
		}
		e.On, e.State, e.Locked = true, "removed", "already removed; its files are under "+filesGroup
		apps = append(apps, e)
		files = append(files, Entry{
			Name: a.name + filesSuffix, Title: a.title, Group: filesGroup,
			Does: "deletes these files for good", State: "on disk",
			About: append(lines, "There is no way back: these files are deleted, not saved in the history."),
			Ask:   fmt.Sprintf("Delete the files of %s (%s)? There is NO way back.", a.title, total),
		})
	}

	terminal := Entry{Name: terminalEntry, Title: terminalTitle, Group: defaultsGroup, On: isDefault,
		About: []string{"What KDE opens as a terminal. Needed before Konsole can be removed."}}
	switch {
	case isDefault && !konsole:
		terminal.Locked = "Konsole is not installed"
	case !isDefault && !kitty:
		terminal.Locked = "install kitty first"
	}
	programs, err := s.programEntries(script)
	errs := []error{err}
	flatpaks, err := s.flatpakEntries()
	errs = append(errs, err)
	folders, err := s.folderEntries(bases, all)
	errs = append(errs, err)
	return slices.Concat(apps, []Entry{terminal, protectEntry(script)}, files, programs, flatpaks, folders), errors.Join(errs...)
}

// setTerminal makes kitty KDE's terminal, or goes back to KDE's own choice.
func (s System) setTerminal(on bool) error {
	if on && !s.Has("kitty") {
		return errors.New("install kitty first")
	}
	r := s.History().Begin(terminalTitle)
	for _, t := range terminalSettings {
		value := t.value
		if !on {
			value = absent
		}
		before, err := s.readGlobal(t.key)
		if err != nil {
			return err
		}
		if before == value {
			continue
		}
		if err := r.Desktop(t.key, before); err != nil {
			return err
		}
		if err := s.writeGlobal(t.key, value); err != nil {
			return err
		}
	}
	return nil
}

// deleteFiles deletes what a removed app left. It is not in the history.
func (s System) deleteFiles(a bloat) error {
	all, err := s.installedPackages()
	if err != nil {
		return err
	}
	if len(a.installed(all)) > 0 {
		return fmt.Errorf("%s is still installed: its files stay", a.title)
	}
	bases, err := s.bases()
	if err != nil {
		return err
	}
	var errs []error
	for _, p := range a.paths(bases) {
		info, err := os.Lstat(p)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err == nil {
			err = removable(bases, p, info)
		}
		if err == nil {
			// Neither one follows a link.
			if info.Mode()&fs.ModeSymlink != 0 {
				err = os.Remove(p)
			} else {
				err = os.RemoveAll(p)
			}
		}
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

// protectEntry has dnf keep the locked packages, so other programs do too.
func protectEntry(script string) Entry {
	e := Entry{Name: "protect", Title: "Locks in every program", Group: defaultsGroup,
		About: []string{
			"dnf refuses to remove what the system needs, also when lazymanager or a terminal asks.",
			"Writes " + protectionFile + ", for every user of this machine. Turn it off before you replace a part of the desktop, or uninstall ohmycap. Kernels are left out, so updates can replace old ones.",
		}}
	action, question := "protect", "Have dnf refuse to remove what the system needs?"
	if _, err := os.Stat(protectionFile); err == nil {
		e.On, action, question = true, "unprotect", "Let other programs remove what the system needs again?"
	}
	e.Command, e.Ask = []string{"bash", "-c", script, "debloat.sh", action}, question+" It asks for your password."
	return e
}

// programEntries lists the packages that aren't among the apps above. The script
// knows which ones the system needs, and refuses to remove them too.
func (s System) programEntries(script string) ([]Entry, error) {
	out, err := s.Run("bash", "-c", script, "debloat.sh", "list")
	if err != nil {
		return nil, err
	}
	unused := Entry{Name: "unused", Title: "Unused dependencies", Group: "Left by removed programs",
		Does: "removes them", State: "installed"}
	var entries []Entry
	for line := range strings.Lines(out) {
		f := strings.SplitN(strings.TrimSpace(line), "\t", 3)
		if len(f) == 3 && f[0] == "unused" {
			unused.About = append(unused.About, f[1])
			continue
		}
		if len(f) != 3 || slices.ContainsFunc(bloatApps, func(a bloat) bool { return len(a.installed(f[1:2])) > 0 }) {
			continue
		}
		e := Entry{Name: packagePrefix + f[1], Title: f[1], Group: "Programs", About: []string{f[2]},
			Does: "removes it", State: "installed"}
		if f[0] == "free" {
			e.Command = []string{"bash", "-c", script, "debloat.sh", "remove", f[1]}
			e.Ask = "Remove " + f[1] + "? z can't take this back."
		} else {
			e.Locked = needed
		}
		entries = append(entries, e)
	}
	if n := len(unused.About); n > 0 {
		unused.About = []string{"Nothing needs these any more. Keep them if you do: " + strings.Join(unused.About, ", ")}
		unused.Command = []string{"bash", "-c", script, "debloat.sh", "clean"}
		unused.Ask = fmt.Sprintf("Remove %d unused packages, and dnf's downloads? z can't take this back.", n)
	} else {
		unused.On, unused.State, unused.Locked = true, "none", "nothing unused is installed"
		unused.About = []string{"Packages that came along with a program and stay after it is removed."}
	}
	return append([]Entry{unused}, entries...), nil
}

func (s System) flatpakEntries() ([]Entry, error) {
	if !s.Has("flatpak") {
		return nil, nil
	}
	out, err := s.Run("flatpak", "list", "--app", "--columns=installation,application,name")
	if err != nil {
		return nil, err
	}
	var entries []Entry
	for line := range strings.Lines(out) {
		f := strings.SplitN(strings.TrimSpace(line), "\t", 3)
		if len(f) != 3 {
			continue
		}
		where := "--" + f[0] // user or system
		if f[0] != "user" && f[0] != "system" {
			where = "--installation=" + f[0]
		}
		entries = append(entries, Entry{Name: flatpakPrefix + f[1], Title: f[2], Group: "Flatpak",
			About: []string{f[1]}, Does: "removes it", State: "installed",
			Command: []string{"flatpak", "uninstall", "-y", where, f[1]},
			Ask:     "Remove " + f[2] + "? z can't take this back."})
	}
	return entries, nil
}

// neededFiles are the names, in each folder, that the desktop, the login or the
// owner's keys and mail depend on.
var neededFiles = map[string][]string{
	"config": {"kde*", "KDE", "kwin*", "kglobal*", "kcminputrc", "kxkbrc", "kscreen*", "ksmserver*", "ksplashrc", "kaccessrc",
		"kactivitymanagerd*", "kded*", "kiorc", "ktimezonedrc", "kconf_updaterc", "plasma*", "powerdevil*", "powermanagement*",
		"bluedevil*", "breezerc", "session", "systemd", "environment.d", "autostart", "dconf", "gtk-*", "gtkrc*", "xsettingsd",
		"fontconfig", "mimeapps.list", "user-dirs.*", "pulse", "pipewire", "wireplumber", "ibus", "fcitx*", "libaccounts-glib",
		"email*", "specialmailcollectionsrc", "ohmycap", "kitty"},
	"data": {"applications", "aurorae", "color-schemes", "contacts", "dbus-1", "flatpak", "fonts", "icons", "kactivitymanagerd",
		"kded*", "keyrings", "kscreen", "kwin", "mime", "pki", "plasma*", "systemd", "Trash", "user-places.xbel", "wallpapers"},
	"state": {"kactivitymanagerd*", "kglobal*", "kwin*", "ohmycap", "plasma*", "wireplumber"},
}

// needs reports whether the system, or the owner's keys and mail, needs a file.
func needs(base, name string) bool {
	return protected(name) || slices.ContainsFunc(neededFiles[base], func(pattern string) bool {
		ok, _ := filepath.Match(pattern, name)
		return ok
	})
}

// folderEntries lists what is in the folders where programs keep their files.
// These go to the trash: ohmycap can't know what is in them.
func (s System) folderEntries(bases map[string]string, packages []string) ([]Entry, error) {
	listed := map[string]bool{} // under filesGroup
	for _, a := range bloatApps {
		if len(a.installed(packages)) == 0 {
			for _, p := range a.paths(bases) {
				listed[p] = true
			}
		}
	}
	var entries []Entry
	var errs []error
	for _, base := range []string{"config", "data", "state", "cache"} {
		files, err := os.ReadDir(bases[base])
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			errs = append(errs, err)
		}
		for _, f := range files {
			path := filepath.Join(bases[base], f.Name())
			if listed[path] {
				continue
			}
			e := Entry{Name: filePrefix + base + "/" + f.Name(), Title: f.Name(), Group: "Files in " + bases[base],
				About: []string{path}, Does: "moves it to the trash", State: "on disk"}
			switch {
			case needs(base, f.Name()):
				e.Locked = "the desktop, your keys or your mail need it"
			case !s.Has("gio"):
				e.Locked = "gio, which moves files to the trash, is not installed"
			default:
				e.Ask = "Move " + path + " to the trash? Close the program that uses it first."
			}
			entries = append(entries, e)
		}
	}
	return entries, errors.Join(errs...)
}

// trash moves one entry of folderEntries to the trash.
func (s System) trash(name string) error {
	bases, err := s.bases()
	if err != nil {
		return err
	}
	base, file, _ := strings.Cut(name, "/")
	if bases[base] == "" || file == "" || filepath.Base(file) != file || file == ".." || file == "." {
		return fmt.Errorf("debloat: %q is not a file of a program", name)
	}
	path := filepath.Join(bases[base], file)
	if needs(base, file) {
		return fmt.Errorf("%s: the desktop, your keys or your mail need it", path)
	}
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if err := removable(bases, path, info); err != nil {
		return err
	}
	_, err = s.Run("gio", "trash", "--", path)
	return err
}

func (s System) debloatSet(name string, on bool) error {
	if file, ok := strings.CutPrefix(name, filePrefix); ok && on {
		return s.trash(file)
	}
	if name == terminalEntry {
		return s.setTerminal(on)
	}
	if app, ok := strings.CutSuffix(name, filesSuffix); ok && on {
		if i := slices.IndexFunc(bloatApps, func(a bloat) bool { return a.name == app }); i >= 0 {
			return s.deleteFiles(bloatApps[i])
		}
	}
	return fmt.Errorf("debloat: can't change %q this way", name)
}

func (s System) debloatPage() Page {
	return Page{Name: "debloat", Title: "Debloat", List: s.debloatList, Set: s.debloatSet}
}
