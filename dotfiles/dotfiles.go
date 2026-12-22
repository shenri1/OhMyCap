// Package dotfiles holds the owner's configuration files. They follow
// https://github.com/shenri1/dotfiles; the colors come from the theme.
package dotfiles

import "embed"

//go:embed config.fish starship.toml kitty.conf fonts.conf zed.json init.lua fastfetch.jsonc loboguara.png
var files embed.FS

// Read returns one of the files. Asking for one that isn't embedded is a
// programming error.
func Read(name string) []byte {
	data, err := files.ReadFile(name)
	if err != nil {
		panic(err)
	}
	return data
}
