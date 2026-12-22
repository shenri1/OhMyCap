#!/usr/bin/env bash
# Title: lazymanager
# Group: Terminal
# Source: Official install.sh, https://github.com/shenri1/lazymanager
# Note: Package manager TUI, by the same author as ohmycap. It goes to ~/.local/bin.
set -euo pipefail
# shellcheck source=scripts/lib.sh
source "$(dirname "$0")/../lib.sh"

bin=$HOME/.local/bin/lazymanager

status() { command -v lazymanager >/dev/null || [[ -x $bin ]]; }

install() { BIN_DIR=${bin%/*} run_remote https://raw.githubusercontent.com/shenri1/lazymanager/main/install.sh; }

remove() {
	[[ -e $bin ]] || die "lazymanager is at $(command -v lazymanager); delete it the way you installed it"
	rm -f "$bin"
	if ask "Also delete its settings (~/.config/lazymanager)?"; then rm -rf "$HOME/.config/lazymanager"; fi
}

main "$@"
