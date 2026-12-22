# ohmycap

A TUI that makes Fedora KDE mine: themes, dotfiles, development tools and desktop settings, in one place. Inspired by
[OhMyDebn](https://github.com/dougburks/ohmydebn) and [Omarchy](https://github.com/omacom/omarchy), and written from scratch.

The target is Fedora 45 with KDE Plasma 6 on Wayland. It is not a package manager: for that there is
[lazymanager](https://github.com/shenri1/lazymanager).

## Status

| Stage | |
| --- | --- |
| Themes, preview and undo | done |
| Dotfiles: fish, kitty, Zed, Neovim, btop, fastfetch, Starship | planned |
| Languages, LSP servers and tree-sitter | planned |
| Programs: Docker, lazygit, lazydocker, Ollama and others | planned |
| KDE: panel, icons, cursor, fonts, effects | planned |
| Debloat and lazymanager | planned |

## Build

You need the Go version in `go.mod` or newer (`sudo dnf install golang`).

```sh
go build -o ohmycap .
./ohmycap
```

## Themes

A theme changes Plasma's colors, kitty and lazymanager together. Programs that are neither installed nor configured are
skipped, and the wallpaper is left alone. There are 27 built in; your own go in `~/.config/ohmycap/themes/<name>.toml`, in
[Omarchy](https://github.com/omacom/omarchy)'s `colors.toml` format. Only `background` and `foreground` are required.

| Key | Action |
| --- | --- |
| `j` `k` / arrows | Move; the preview follows |
| `/` | Filter |
| `enter` | Apply |
| `z` | Undo the last change |
| `tab` / `1` `2` | Switch panel |
| `?` / `q` | Help / quit |

The same from a script: `ohmycap theme list`, `ohmycap theme set nord`, `ohmycap undo`.

## Undo

Before each change, ohmycap saves the files and desktop settings it is about to replace in `~/.local/state/ohmycap/history`.
`z` takes back the last change, and repeating it goes back to how things were before ohmycap. If you edited one of those files
since, it asks before dropping your edits.

Your own configuration stays yours. In `kitty.conf` ohmycap adds one `include` line at the end, and in lazymanager's
`config.toml` it sets the theme's `name`.

## Third-party work

See [THIRD_PARTY.md](THIRD_PARTY.md).
