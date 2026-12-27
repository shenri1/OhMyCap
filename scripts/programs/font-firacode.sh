#!/usr/bin/env bash
# Title: Fira Code Nerd Font
# Group: Desktop
# Source: GitHub release, https://github.com/ryanoasis/nerd-fonts
# Note: Known for its ligatures. It has no italic.
# Note: Shows a demo in a kitty window and asks before installing. It goes to ~/.local/share/fonts, after its checksum is verified.
set -euo pipefail
# shellcheck source=scripts/lib.sh
source "$(dirname "$0")/../lib.sh"

status() { [[ -n $(fc-list 'FiraCode Nerd Font Mono') ]]; }

install() { install_nerd_font FiraCode 'FiraCode Nerd Font Mono'; }

remove() { remove_nerd_font FiraCode 'FiraCode Nerd Font Mono'; }

main "$@"
