#!/usr/bin/env bash
# Title: Cascadia Code Nerd Font
# Group: Desktop
# Source: GitHub release, https://github.com/ryanoasis/nerd-fonts
# Note: Microsoft's font for its terminal, with ligatures. Its name here is CaskaydiaCove.
# Note: Shows a demo in a kitty window and asks before installing. It goes to ~/.local/share/fonts, after its checksum is verified.
set -euo pipefail
# shellcheck source=scripts/lib.sh
source "$(dirname "$0")/../lib.sh"

status() { [[ -n $(fc-list 'CaskaydiaCove NFM') ]]; }

install() { install_nerd_font CascadiaCode 'CaskaydiaCove NFM'; }

remove() { remove_nerd_font CascadiaCode 'CaskaydiaCove NFM'; }

main "$@"
