#!/usr/bin/env bash
# Title: Hack Nerd Font
# Group: Desktop
# Source: GitHub release, https://github.com/ryanoasis/nerd-fonts
# Note: Made for reading code at small sizes, without ligatures.
# Note: Shows a demo in a kitty window and asks before installing. It goes to ~/.local/share/fonts, after its checksum is verified.
set -euo pipefail
# shellcheck source=scripts/lib.sh
source "$(dirname "$0")/../lib.sh"

status() { [[ -n $(fc-list 'Hack Nerd Font Mono') ]]; }

install() { install_nerd_font Hack 'Hack Nerd Font Mono'; }

remove() { remove_nerd_font Hack 'Hack Nerd Font Mono'; }

main "$@"
