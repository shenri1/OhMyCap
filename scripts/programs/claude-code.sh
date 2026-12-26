#!/usr/bin/env bash
# Title: Claude Code
# Group: Editors and AI
# Source: Official installer, https://claude.ai/install.sh
# Note: It goes to ~/.local and updates itself. To move from the dnf package, remove it here and install again.
set -euo pipefail
# shellcheck source=scripts/lib.sh
source "$(dirname "$0")/../lib.sh"

repo=/etc/yum.repos.d/claude-code.repo
native=$HOME/.local/bin/claude

status() { command -v claude >/dev/null || [[ -x $native ]]; }

install() { run_remote https://claude.ai/install.sh; }

remove() {
	local found=
	# From dnf, as ohmycap installed it before.
	if has claude-code; then
		sudo dnf remove -y --no-autoremove claude-code
		sudo rm -f "$repo"
		found=1
	fi
	# The native installer's files.
	if [[ -d $HOME/.local/share/claude ]]; then
		rm -rf "$native" "$HOME/.local/share/claude"
		found=1
	fi
	[[ $found ]] || die "claude was installed some other way (npm?); remove it that way"
	if ask "Also delete your settings and session history (~/.claude, ~/.claude.json)? There is no way back."; then
		rm -rf "$HOME/.claude" "$HOME/.claude.json"
	fi
}

main "$@"
