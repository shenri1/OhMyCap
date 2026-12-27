#!/usr/bin/env bash
# Title: Source Code Pro Nerd Font
# Group: Desktop
# Source: GitHub release, https://github.com/ryanoasis/nerd-fonts
# Note: Adobe's font, without ligatures. Its name here is SauceCodePro.
# Note: Shows a demo in a kitty window and asks before installing. It goes to ~/.local/share/fonts, after its checksum is verified.
set -euo pipefail
# shellcheck source=scripts/lib.sh
source "$(dirname "$0")/../lib.sh"

status() { [[ -n $(fc-list 'SauceCodePro NFM') ]]; }

install() { install_nerd_font SourceCodePro 'SauceCodePro NFM'; }

remove() { remove_nerd_font SourceCodePro 'SauceCodePro NFM'; }

main "$@"
