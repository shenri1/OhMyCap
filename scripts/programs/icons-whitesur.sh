#!/usr/bin/env bash
# Title: WhiteSur icons
# Group: Desktop
# Source: GitHub, https://github.com/vinceliuice/WhiteSur-icon-theme, with its own install.sh
# Note: In the style of macOS: WhiteSur, WhiteSur-light and WhiteSur-dark, in ~/.local/share/icons. Choose one in KDE: installing does not change the icons in use.
# Note: About 100 MB. Its installer is offered for reading before it runs.
set -euo pipefail
# shellcheck source=scripts/lib.sh
source "$(dirname "$0")/../lib.sh"

status() { has_icons WhiteSur; }

install() {
	# Its installer stops halfway without this.
	command -v gtk-update-icon-cache >/dev/null || sudo dnf install -y gtk-update-icon-cache
	tmp=$(mktemp -d)
	trap 'rm -rf "$tmp"' EXIT
	fetch_repo vinceliuice/WhiteSur-icon-theme "$tmp/src"
	say "Downloaded WhiteSur and its install.sh"
	run_reviewed "$tmp/src/install.sh" -d "$icons"
}

# By name: WhiteSur-cursors, a cursor theme, may be in the same folder.
remove() { remove_icons WhiteSur "$icons"/WhiteSur{,-light,-dark}; }

main "$@"
