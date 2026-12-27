#!/usr/bin/env bash
# Title: Geist Mono Nerd Font
# Group: Desktop
# Source: GitHub release, https://github.com/ryanoasis/nerd-fonts
# Note: Vercel's font, geometric and clean.
# Note: Shows a demo in a kitty window and asks before installing. It goes to ~/.local/share/fonts, after its checksum is verified.
set -euo pipefail
# shellcheck source=scripts/lib.sh
source "$(dirname "$0")/../lib.sh"

status() { [[ -n $(fc-list 'GeistMono NFM') ]]; }

install() { install_nerd_font GeistMono 'GeistMono NFM'; }

remove() { remove_nerd_font GeistMono 'GeistMono NFM'; }

main "$@"
