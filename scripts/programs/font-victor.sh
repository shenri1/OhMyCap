#!/usr/bin/env bash
# Title: Victor Mono Nerd Font
# Group: Desktop
# Source: GitHub release, https://github.com/ryanoasis/nerd-fonts
# Note: Narrow and light, with cursive italics and ligatures.
# Note: Shows a demo in a kitty window and asks before installing. It goes to ~/.local/share/fonts, after its checksum is verified.
set -euo pipefail
# shellcheck source=scripts/lib.sh
source "$(dirname "$0")/../lib.sh"

status() { [[ -n $(fc-list 'VictorMono NFM') ]]; }

install() { install_nerd_font VictorMono 'VictorMono NFM'; }

remove() { remove_nerd_font VictorMono 'VictorMono NFM'; }

main "$@"
