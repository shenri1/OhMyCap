#!/usr/bin/env bash
# Title: OpenCode CLI
# Group: Editors and AI
# Source: Official installer, https://opencode.ai/v2/install
# Note: AI agent for the terminal. It goes to ~/.opencode/bin, and your shell files are not edited: put that folder in your PATH.
set -euo pipefail
# shellcheck source=scripts/lib.sh
source "$(dirname "$0")/../lib.sh"

bin=$HOME/.opencode/bin/opencode
# The desktop app owns /usr/bin/opencode too, under the same package name.
desktop=/usr/share/applications/opencode-desktop.desktop

status() {
	[[ -x $bin ]] && return
	local found
	found=$(command -v opencode) || return 1
	[[ $found != /usr/bin/opencode || ! -e $desktop ]]
}

install() { run_remote https://opencode.ai/v2/install --no-modify-path; }

remove() {
	if [[ -x $bin ]]; then
		# Keeps sessions and settings.
		"$bin" uninstall
	elif has opencode && [[ ! -e $desktop ]]; then
		sudo dnf remove -y --no-autoremove opencode
	else
		die "OpenCode is at $(command -v opencode); remove it the way you installed it"
	fi
}

main "$@"
