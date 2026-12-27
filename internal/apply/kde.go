package apply

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/shenri1/ohmycap/internal/history"
)

const (
	changeIcons  = "/usr/libexec/plasma-changeicons"
	animationKey = "KDE/AnimationDurationFactor"
	// Desktop history keys that aren't a setting of a file.
	panelKey, iconsKey, cursorKey = "panel", "icons", "cursor"

	readPanels = `print(JSON.stringify(panels().map(p => ({id: p.id, location: p.location, hiding: p.hiding, floating: p.floating}))))`
	// Panels that are gone are skipped: only those that exist are visited.
	writePanels = `const wanted = %s;
panels().forEach(p => {
	const w = wanted.find(w => w.id === p.id);
	if (!w) return;
	for (const k of ["location", "hiding", "floating"]) if (p[k] !== w[k]) p[k] = w[k];
})`
)

type panel struct {
	ID       int    `json:"id"`
	Location string `json:"location"`
	Hiding   string `json:"hiding"`
	Floating bool   `json:"floating"`
}

// effectDefaults says which KWin effects are on when kwinrc doesn't mention
// them: metadata.json of the scripted ones and of KWin's source for the others.
var effectDefaults = map[string]bool{
	"blur": true, "translucency": false, "wobblywindows": false, "dimscreen": true,
	"diminactive": false, "slideback": false, "squash": true, "magiclamp": false,
	"glide": false, "scale": true, "fade": false,
}

type kdeItem struct {
	Entry
	set func(r *history.Recorder, on bool) error
}

func (s System) kdePage() Page {
	return Page{
		Name:  "kde",
		Title: "KDE",
		List: func() ([]Entry, error) {
			items, err := s.kdeItems()
			var entries []Entry
			for _, item := range items {
				entries = append(entries, item.Entry)
			}
			return entries, err
		},
		Set: func(name string, on bool) error {
			items, err := s.kdeItems()
			for _, item := range items {
				if item.Name != name {
					continue
				}
				if item.Locked != "" {
					return fmt.Errorf("%s is %s", name, item.Locked)
				}
				if item.On == on {
					return nil
				}
				return item.set(s.History().Begin("KDE: "+item.Group+", "+item.Title), on)
			}
			return errors.Join(fmt.Errorf("unknown KDE setting %q", name), err)
		},
	}
}

// kdeItems lists what it can: an error in one group doesn't hide the others.
func (s System) kdeItems() ([]kdeItem, error) {
	if !s.Has("kwriteconfig6") {
		return nil, nil // not Plasma
	}
	var items []kdeItem
	var errs []error
	cache := map[string]ini{}
	config := func(file, key, fallback string) string {
		if cache[file] == nil {
			cache[file] = s.config(file)
		}
		if v, ok := cache[file][key]; ok {
			return v
		}
		return fallback
	}
	add := func(group, value, title string, on bool, set func(*history.Recorder, bool) error) {
		name := strings.ToLower(strings.NewReplacer(" ", "-", "_", "-").Replace(group + "-" + value))
		if slices.ContainsFunc(items, func(i kdeItem) bool { return i.Name == name }) {
			return
		}
		items = append(items, kdeItem{Entry{Name: name, Title: title, Group: group, On: on}, set})
	}
	// radio is one of several choices: the one in use can't be turned off.
	radio := func(group, value, title string, on bool, choose func(*history.Recorder) error) {
		n := len(items)
		add(group, value, title, on, func(r *history.Recorder, want bool) error {
			if !want {
				return errors.New("choose another option of " + group + " instead")
			}
			return choose(r)
		})
		if on && len(items) > n {
			items[n].Locked = "already in use"
		}
	}

	if s.Has("qdbus-qt6") {
		errs = append(errs, s.panelItems(add, radio))
	}

	if s.Has(changeIcons) {
		current := config("kdeglobals", "Icons/Theme", "breeze")
		for _, name := range s.iconFolders(isIconTheme) {
			radio("Icons", name, name, name == current, func(r *history.Recorder) error {
				return s.setTheme(r, iconsKey, name)
			})
		}
	}
	if s.Has("plasma-apply-cursortheme") {
		current := config("kcminputrc", "Mouse/cursorTheme", "breeze_cursors")
		for _, name := range s.iconFolders(isCursorTheme) {
			radio("Cursor", name, name, name == current, func(r *history.Recorder) error {
				return s.setTheme(r, cursorKey, name)
			})
		}
	}

	if s.Has("fc-list") {
		out, err := s.Run("fc-list", ":", "family")
		errs = append(errs, err)
		installed := map[string]bool{}
		for _, family := range strings.FieldsFunc(out, func(r rune) bool { return r == ',' || r == '\n' }) {
			installed[family] = true
		}
		fonts := func(group, shown string, keys, families []string) {
			current, _, _ := strings.Cut(config("kdeglobals", shown, ""), ",")
			for _, family := range families {
				if !installed[family] {
					continue
				}
				n := len(items)
				radio(group, family, family, family == current, func(r *history.Recorder) error {
					return s.setFont(r, family, keys)
				})
				if len(items) > n {
					items[n].About = []string{"Open programs may need a restart."}
				}
			}
		}
		fonts("Interface font", "General/font",
			[]string{"General/font", "General/menuFont", "General/toolBarFont", "General/smallestReadableFont", "WM/activeFont"},
			[]string{"OpenMono Nerd", "Noto Sans", "Inter", "IBM Plex Sans", "Cantarell", "Adwaita Sans"})
		fonts("Fixed-width font", "General/fixed", []string{"General/fixed"},
			[]string{"OpenMono Nerd", "JetBrainsMono Nerd Font Mono", "CaskaydiaCove NFM", "FiraCode Nerd Font Mono", "GeistMono NFM",
				"Hack Nerd Font Mono", "SauceCodePro NFM", "VictorMono NFM", "Hack", "Fira Code", "Cascadia Code", "Noto Sans Mono"})
	}

	// In automatic mode the decoration picks the size, so none is marked.
	border := config("kwinrc", "org.kde.kdecoration2/BorderSize", "Normal")
	if config("kwinrc", "org.kde.kdecoration2/BorderSizeAuto", "true") != "false" {
		border = ""
	}
	for _, b := range []struct{ value, title string }{
		{"None", "None"}, {"NoSides", "No sides"}, {"Tiny", "Tiny"}, {"Normal", "Normal"}, {"Large", "Large"},
	} {
		radio("Window borders", b.value, b.title, b.value == border, func(r *history.Recorder) error {
			return errors.Join(s.record(r,
				"kwinrc:org.kde.kdecoration2/BorderSize", b.value,
				"kwinrc:org.kde.kdecoration2/BorderSizeAuto", "false"), s.reconfigureKWin())
		})
	}

	enabled := func(id string) bool {
		return config("kwinrc", "Plugins/"+id+"Enabled", strconv.FormatBool(effectDefaults[id])) == "true"
	}
	for _, e := range [][2]string{
		{"blur", "Blur"}, {"translucency", "Translucency"}, {"wobblywindows", "Wobbly windows"},
		{"dimscreen", "Dim screen for administrator mode"}, {"diminactive", "Dim inactive windows"}, {"slideback", "Slide back"},
	} {
		id := e[0]
		add("Effects", id, e[1], enabled(id), func(r *history.Recorder, on bool) error {
			return s.setEffects(r, map[string]bool{id: on})
		})
	}
	for _, g := range []struct {
		group   string
		effects [][2]string
	}{
		{"Minimize", [][2]string{{"squash", "Squash"}, {"magiclamp", "Magic lamp"}}},
		{"Open and close", [][2]string{{"scale", "Scale"}, {"glide", "Glide"}, {"fade", "Fade"}}},
	} {
		for _, e := range g.effects {
			radio(g.group, e[0], e[1], enabled(e[0]), func(r *history.Recorder) error {
				want := map[string]bool{}
				for _, other := range g.effects {
					want[other[0]] = other[0] == e[0]
				}
				return s.setEffects(r, want)
			})
		}
	}

	speed, err := strconv.ParseFloat(config("kdeglobals", animationKey, "1"), 64)
	if err != nil {
		speed = 1 // what KDE does with a value it can't read
	}
	for _, a := range []struct {
		title, value string
		factor       float64
	}{{"Off", "0", 0}, {"Fast", "0.5", 0.5}, {"Normal", "1", 1}, {"Slow", "2", 2}} {
		radio("Animation speed", a.title, a.title, a.factor == speed, func(r *history.Recorder) error {
			return errors.Join(s.record(r, animationKey, a.value), s.reconfigureKWin())
		})
	}
	return items, errors.Join(errs...)
}

func (s System) panels() ([]panel, error) {
	out, err := s.evaluate(readPanels)
	if err != nil {
		return nil, err
	}
	var list []panel
	if err := json.Unmarshal([]byte(out), &list); err != nil {
		return nil, fmt.Errorf("reading the panels: %w: %s", err, out)
	}
	return list, nil
}

func (s System) evaluate(script string) (string, error) {
	return s.Run("qdbus-qt6", "org.kde.plasmashell", "/PlasmaShell", "org.kde.PlasmaShell.evaluateScript", script)
}

func (s System) writePanels(list []panel) error {
	data, err := json.Marshal(list)
	if err != nil {
		return err
	}
	_, err = s.evaluate(fmt.Sprintf(writePanels, data))
	return err
}

func (s System) panelItems(
	add func(string, string, string, bool, func(*history.Recorder, bool) error),
	radio func(string, string, string, bool, func(*history.Recorder) error),
) error {
	list, err := s.panels()
	if err != nil || len(list) == 0 {
		return err
	}
	all := func(is func(panel) bool) bool {
		return !slices.ContainsFunc(list, func(p panel) bool { return !is(p) })
	}
	change := func(r *history.Recorder, edit func(*panel)) error {
		before, err := json.Marshal(list)
		if err != nil {
			return err
		}
		if err := r.Desktop(panelKey, string(before)); err != nil {
			return err
		}
		next := slices.Clone(list)
		for i := range next {
			edit(&next[i])
		}
		return s.writePanels(next)
	}
	for _, v := range [][2]string{{"top", "Top"}, {"bottom", "Bottom"}, {"left", "Left"}, {"right", "Right"}} {
		radio("Panel", v[0], v[1], all(func(p panel) bool { return p.Location == v[0] }), func(r *history.Recorder) error {
			return change(r, func(p *panel) { p.Location = v[0] })
		})
	}
	add("Panel", "floating", "Floating", all(func(p panel) bool { return p.Floating }), func(r *history.Recorder, on bool) error {
		return change(r, func(p *panel) { p.Floating = on })
	})
	for _, v := range [][3]string{
		{"none", "always-visible", "Always visible"}, {"autohide", "auto-hide", "Auto hide"}, {"dodgewindows", "dodge-windows", "Dodge windows"},
	} {
		radio("Panel", v[1], v[2], all(func(p panel) bool { return p.Hiding == v[0] }), func(r *history.Recorder) error {
			return change(r, func(p *panel) { p.Hiding = v[0] })
		})
	}
	return nil
}

func isIconTheme(dir string) bool {
	index := readINI(filepath.Join(dir, "index.theme"))
	return index["Icon Theme/Directories"] != "" && index["Icon Theme/Hidden"] != "true"
}

func isCursorTheme(dir string) bool {
	info, err := os.Stat(filepath.Join(dir, "cursors"))
	return err == nil && info.IsDir() && readINI(filepath.Join(dir, "index.theme"))["Icon Theme/Hidden"] != "true"
}

// iconFolders returns the names of the themes that match, sorted.
func (s System) iconFolders(match func(dir string) bool) []string {
	roots := []string{filepath.Join(s.Data, "icons"), "/usr/share/icons"}
	if home, err := os.UserHomeDir(); err == nil {
		roots = append(roots, filepath.Join(home, ".icons"))
	}
	var names []string
	for _, root := range roots {
		folders, _ := os.ReadDir(root) // a folder that isn't there has no themes
		for _, f := range folders {
			if match(filepath.Join(root, f.Name())) {
				names = append(names, f.Name())
			}
		}
	}
	slices.Sort(names)
	return slices.Compact(names)
}

// ini holds settings by "Group/Key". Nested groups keep their brackets, so
// [Colors:Header][Inactive] doesn't mix with [Colors:Header].
type ini map[string]string

func readINI(path string) ini {
	settings := ini{}
	settings.read(path)
	return settings
}

// A file that can't be read adds nothing: this is only for showing.
func (settings ini) read(path string) {
	data, _ := os.ReadFile(path)
	group := ""
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			group = line[1 : len(line)-1]
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok || strings.HasPrefix(line, "#") {
			continue
		}
		key, _, _ = strings.Cut(strings.TrimSpace(key), "[$") // [$i], [$e]
		settings[group+"/"+key] = strings.TrimSpace(value)
	}
}

// systemConfig is what a KDE file says below the user's own file.
func (s System) systemConfig(file string) ini {
	dirs := os.Getenv("XDG_CONFIG_DIRS")
	if dirs == "" {
		dirs = "/etc/xdg"
	}
	settings := ini{}
	list := filepath.SplitList(dirs)
	for _, dir := range slices.Backward(list) {
		settings.read(filepath.Join(dir, file))
	}
	// What the global theme chose.
	settings.read(filepath.Join(s.Config, "kdedefaults", file))
	return settings
}

func (s System) config(file string) ini {
	settings := s.systemConfig(file)
	settings.read(filepath.Join(s.Config, file))
	return settings
}

// userValue is what the user's own file says, to be put back by undo.
func (s System) userValue(file, key string) (string, error) {
	path := filepath.Join(s.Config, file)
	if _, err := readOptional(path); err != nil {
		return "", err
	}
	if v, ok := readINI(path)[key]; ok {
		return v, nil
	}
	return absent, nil
}

// record writes settings, each after its old value is in the history. It takes
// pairs of a history key and a value.
func (s System) record(r *history.Recorder, pairs ...string) error {
	for i := 0; i < len(pairs); i += 2 {
		file, key := splitKey(pairs[i])
		before, err := s.userValue(file, key)
		if err != nil {
			return err
		}
		if err := r.Desktop(pairs[i], before); err != nil {
			return err
		}
		if err := s.writeGlobal(pairs[i], pairs[i+1]); err != nil {
			return err
		}
	}
	return nil
}

// themeSetting is where icons or the cursor are stored and what applies them.
func themeSetting(key string) (file, setting, tool, fallback string) {
	if key == iconsKey {
		return "kdeglobals", "Icons/Theme", changeIcons, "breeze"
	}
	return "kcminputrc", "Mouse/cursorTheme", "plasma-apply-cursortheme", "breeze_cursors"
}

func (s System) setTheme(r *history.Recorder, key, name string) error {
	file, setting, tool, _ := themeSetting(key)
	before, err := s.userValue(file, setting)
	if err != nil {
		return err
	}
	if err := r.Desktop(key, before); err != nil {
		return err
	}
	_, err = s.Run(tool, name)
	return err
}

// restoreTheme applies the old theme so programs hear of it, then leaves the
// file exactly as it was.
func (s System) restoreTheme(key, value string) error {
	file, setting, tool, fallback := themeSetting(key)
	name := value
	if value == absent {
		if v, ok := s.systemConfig(file)[setting]; ok {
			fallback = v
		}
		name = fallback
	}
	_, err := s.Run(tool, name)
	return errors.Join(err, s.restoreGlobal(file+":"+setting, value))
}

func (s System) setFont(r *history.Recorder, family string, keys []string) error {
	current := s.config("kdeglobals")
	var pairs []string
	for _, key := range keys {
		size := "10"
		if key == "General/smallestReadableFont" {
			size = "8"
		}
		if parts := strings.Split(current[key], ","); len(parts) > 1 {
			size = parts[1]
		}
		// Qt 6's QFont::toString: size, then normal weight and no decorations.
		pairs = append(pairs, key, family+","+size+",-1,5,400,0,0,0,0,0,0,0,0,0,0,1")
	}
	return errors.Join(s.record(r, pairs...), s.refreshFonts())
}

// The signal System Settings sends. Programs already open may still need a
// restart to show the new font.
func (s System) refreshFonts() error {
	_, err := s.Run("dbus-send", "--session", "--type=signal", "/KDEPlatformTheme", "org.kde.KDEPlatformTheme.refreshFonts")
	return err
}

func (s System) reconfigureKWin() error {
	_, err := s.Run("qdbus-qt6", "org.kde.KWin", "/KWin", "reconfigure")
	return err
}

// reloadEffects does what reconfigure doesn't: it never unloads an effect.
// Unloading comes first, for effects that exclude each other.
func (s System) reloadEffects(want map[string]bool) error {
	errs := []error{s.reconfigureKWin()}
	for _, load := range []bool{false, true} {
		method := "org.kde.kwin.Effects.unloadEffect"
		if load {
			method = "org.kde.kwin.Effects.loadEffect"
		}
		for id, on := range want {
			if on == load {
				_, err := s.Run("qdbus-qt6", "org.kde.KWin", "/Effects", method, id)
				errs = append(errs, err)
			}
		}
	}
	return errors.Join(errs...)
}

func (s System) setEffects(r *history.Recorder, want map[string]bool) error {
	var pairs []string
	for id, on := range want {
		pairs = append(pairs, "kwinrc:Plugins/"+id+"Enabled", strconv.FormatBool(on))
	}
	if err := s.record(r, pairs...); err != nil {
		return err
	}
	return s.reloadEffects(want)
}
