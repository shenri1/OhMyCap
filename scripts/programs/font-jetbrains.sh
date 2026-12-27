#!/usr/bin/env bash
# Title: JetBrainsMono Nerd Font
# Group: Desktop
# Source: GitHub release, https://github.com/ryanoasis/nerd-fonts
# Note: The icons the terminal programs draw.
# Note: Shows a demo in a kitty window and asks before installing. It goes to ~/.local/share/fonts, after its checksum is verified.
set -euo pipefail
# shellcheck source=scripts/lib.sh
source "$(dirname "$0")/../lib.sh"

status() { [[ -n $(fc-list 'JetBrainsMono Nerd Font Mono') ]]; }

install() { install_nerd_font JetBrainsMono 'JetBrainsMono Nerd Font Mono'; }

remove() { remove_nerd_font JetBrainsMono 'JetBrainsMono Nerd Font Mono'; }

main "$@"
