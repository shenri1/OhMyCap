package apply

// Entry is one line of a page: something the user can turn on and off.
type Entry struct {
	Name  string // unique on its page; what the command line takes, such as "docker"
	Title string
	Group string // entries of a group come one after the other
	About []string
	On    bool
	// Does is what enter does, such as "installs it"; "" means turning it on or
	// off. State says in words how it is now; "" means on or off.
	Does, State string

	// Locked says why the entry can't be changed now, such as the icon theme
	// already in use. "" when it can.
	Locked string
	// Ask is a question to answer with yes before the change. "" for none.
	Ask string
	// Command is what changes this entry when that needs a terminal: a password,
	// a download. The caller gives it the terminal. When nil, Page.Set makes the
	// change instead.
	Command []string
}

// Page is one subject of the interface: a list of entries.
type Page struct {
	Name  string // what the command line takes, such as "programs"
	Title string
	// List looks at the machine each time it is called.
	List func() ([]Entry, error)
	// Set turns an entry without a Command on or off. nil when every entry
	// has a Command.
	Set func(name string, on bool) error
}

// Pages returns every page but the themes, in the order they are shown.
func (s System) Pages() []Page {
	return []Page{s.dotfilesPage(), s.languagesPage(), s.programsPage(), s.kdePage(), s.debloatPage()}
}
