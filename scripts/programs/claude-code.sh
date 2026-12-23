#!/usr/bin/env bash
# Title: Claude Code
# Group: Editors and AI
# Source: Anthropic's dnf repository, stable channel, https://code.claude.com/docs/en/setup
# Note: Updates come with dnf upgrade.
set -euo pipefail
# shellcheck source=scripts/lib.sh
source "$(dirname "$0")/../lib.sh"

repo=/etc/yum.repos.d/claude-code.repo
native=$HOME/.local/bin/claude

status() { command -v claude >/dev/null || [[ -x $native ]]; }

install() {
	sudo tee "$repo" >/dev/null <<'REPO'
[claude-code]
name=Claude Code
baseurl=https://downloads.claude.ai/claude-code/rpm/stable
enabled=1
gpgcheck=1
gpgkey=https://downloads.claude.ai/keys/claude-code.asc
REPO
	say "When dnf asks about the key, the fingerprint must be:"
	echo "31DD DE24 DDFA B679 F42D 7BD2 BAA9 29FF 1A7E CACE"
	sudo dnf install claude-code
}

remove() {
	local found=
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
