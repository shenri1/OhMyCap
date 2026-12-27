# ohmycap

A TUI that makes Fedora KDE mine: themes, dotfiles, development tools and desktop settings, in one place. Inspired by
[OhMyDebn](https://github.com/dougburks/ohmydebn) and [Omarchy](https://github.com/omacom/omarchy), and written from scratch.

The target is Fedora 45 with KDE Plasma 6 on Wayland. It is not a package manager: for that there is
[lazymanager](https://github.com/shenri1/lazymanager).

## Status

| Stage | |
| --- | --- |
| Themes, preview and undo | done |
| Dotfiles: fish, kitty, Zed, Neovim, btop, fastfetch, Starship | done |
| Languages, LSP servers and tree-sitter | done |
| Programs: Docker, lazygit, lazydocker, Ollama and others | done |
| KDE: panel, icons, cursor, fonts, effects | done |
| Debloat and lazymanager | done |

## Install

On Fedora x86_64, this puts the latest release in `~/.local/bin`, after checking its checksum:

```sh
curl -fsSL https://raw.githubusercontent.com/shenri1/OhMyCap/main/install.sh | sh
```

Run it again to update. To choose the version or the folder, set the variables on the `sh` side of the pipe:
`... | VERSION=0.1.0 BIN_DIR="$HOME/bin" sh`. The [Releases page](https://github.com/shenri1/OhMyCap/releases) also has an
`.rpm`, to install with `sudo dnf install ./ohmycap_*.rpm`. No Go is needed for either.

To build it instead, you need the Go version in `go.mod` or newer (`sudo dnf install golang`):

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
| `j` `k` / arrows | Move; the preview and the details follow |
| `pgup` `pgdown` / `g` `G` | Move half a screen; first, last |
| `[` `]` / `h` `l` / left, right / `shift+tab` `tab` | Previous, next page; History is the last one |
| `/` | Filter |
| `enter` | Apply a theme; on the other pages, turn the entry on or off |
| `r` | Look at the machine again |
| `o` | Open lazymanager, once it is installed: on Programs from its entry, on Debloat from any |
| `z` | Undo the last change |
| `?` / `q` | Help / quit |

The same from a script:

| Command | Action |
| --- | --- |
| `ohmycap theme list` | List the themes; `*` marks the one in use |
| `ohmycap theme set nord` | Apply a theme |
| `ohmycap PAGE list` | List a page; `*` marks what is on, `x` what is locked |
| `ohmycap PAGE set NAME` | Turn an entry on |
| `ohmycap PAGE unset NAME` | Turn it off |
| `ohmycap undo [--force]` | Take back the last change |

On Debloat `set` removes: `ohmycap debloat set kate` uninstalls Kate, and `ohmycap debloat set kate-files` then deletes the files it
left, for good.

`PAGE` is `dotfiles`, `languages`, `programs`, `kde` or `debloat`. Where the interface would ask a question, the command line
asks it too; `--yes`, as the last argument, answers it.

## Dotfiles

Writes the configuration of fish, Starship, kitty (with a title bar), Zed, Neovim, btop and fastfetch, and makes Zed open
text and code files. The font is OpenMono Nerd, with the icons of JetBrainsMono, in kitty, Zed and whatever asks for
"monospace". The programs that take colors follow the theme. Each entry shows the files it writes, and asks before replacing
one of yours; `z` brings it back. fish can also become your login shell. That is done with `chsh`, which `z` does not cover.
The programs themselves are installed from Programs.

Neovim runs [LazyVim](https://www.lazyvim.org), which downloads its plugins on the first start. It uses the language servers
of Languages, and the Tree-sitter entry there builds its parsers. Your own plugins go in new files in
`~/.config/nvim/lua/plugins`, and your keys in `~/.config/nvim/lua/config/keymaps.lua`; ohmycap leaves those alone.

## Languages

Installs Python, Java, Go, C and C++, D, Lua, Node.js (with pnpm) and Rust, each with its language server, for Zed and Neovim to
share, and tree-sitter. The entry says where everything comes from. Installs are not covered by undo: remove the entry instead.
Each script in `scripts/languages` also runs by itself: `scripts/languages/go.sh install|remove|status`.

## Programs

Optional programs: Docker, lazydocker, lazygit, lazymanager, a terminal kit (fish, kitty, Neovim, btop, fastfetch), Starship,
Zed, OpenCode, Claude Code, Hermes Agent, Ollama, Helium, icons (Papirus, Newaita-reborn, Flatery and
WhiteSur; choose which to use in KDE), and fonts: OpenMono Nerd, and from Nerd Fonts JetBrainsMono,
Cascadia Code, Fira Code, Geist Mono, Hack, Source Code Pro and Victor Mono, each
shown in a kitty window before it is installed.
Each entry names its source, including third-party repositories and installers. The script gets the terminal, so `sudo`,
`dnf` and the installers can ask their own questions. Installs are not covered by undo: remove the entry instead. Each script
in `scripts/programs` also runs by itself: `scripts/programs/docker.sh install|remove|status`.

## KDE

The panel's place, floating and hiding, icon and cursor themes, interface and fixed-width fonts, window borders, effects and
animation speed. Only what is installed is offered. `z` takes these changes back.

## Debloat

Lists the KDE apps, Neovim and LibreOffice first, then every program of the system, the Flatpaks, and what is in
`~/.config`, `~/.local/share`, `~/.local/state` and `~/.cache`. 🔒 marks what can't go: what the system needs to start, go
online, log in or show the desktop, everything those need, and your keys, passwords and mail. `✓` means already removed.

Removing an app of the first list and deleting the files it left behind are two separate steps, each with its own question.
Konsole can only be removed once kitty is KDE's terminal. Before any removal, dnf rehearses it, and it stops if a locked
package would go along; otherwise it removes without asking again. The dependencies a program leaves unused stay under
"Unused dependencies", to read before removing them. Neither step is covered by undo: deleted files are gone. The files of
the other lists go to the trash instead, where you can restore them. The script behind the removal also runs by itself:
`scripts/debloat.sh list`, `scripts/debloat.sh clean` and `scripts/debloat.sh remove PACKAGE...`.

To search, install or update packages, `o` opens lazymanager on the packages of the system, and the list is read again when
you come back. lazymanager does not know the locks, unless you turn on "Locks in every program": it writes
`/etc/dnf/protected.d/ohmycap.conf`, and dnf then refuses to remove those packages whoever asks. Turn it off before you
replace a part of the desktop or uninstall ohmycap. From a script, that is `scripts/debloat.sh protect` and
`scripts/debloat.sh unprotect`.

## Undo

Before each change, ohmycap saves the files and desktop settings it is about to replace in `~/.local/state/ohmycap/history`.
`z` takes back the last change, and repeating it goes back to how things were before ohmycap. If you edited one of those files
since, it asks before dropping your edits. The History tab lists the changes that can be undone, newest first.

Your own configuration stays yours. In `kitty.conf` ohmycap adds one `include` line at the end, and in lazymanager's
`config.toml` it sets the theme's `name`.

## Third-party work

See [THIRD_PARTY.md](THIRD_PARTY.md).
