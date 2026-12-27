#!/usr/bin/env bash
# Title: Newaita-reborn icons
# Group: Desktop
# Source: GitHub, https://github.com/cbrnix/Newaita-reborn
# Note: All its colors, light and dark, in ~/.local/share/icons. Choose one in KDE: installing does not change the icons in use.
# Note: About 260 MB. Its last change was in 2022.
set -euo pipefail
# shellcheck source=scripts/lib.sh
source "$(dirname "$0")/../lib.sh"

status() { has_icons Newaita-reborn; }

install() {
	tmp=$(mktemp -d)
	trap 'rm -rf "$tmp"' EXIT
	fetch_repo cbrnix/Newaita-reborn "$tmp/src"
	mkdir -p "$icons"
	# The colors link to the main theme, which goes last: it is what status looks for.
	cp -r "$tmp/src"/Newaita-reborn-* "$tmp/src/Newaita-reborn" "$icons"
}

remove() { remove_icons Newaita-reborn "$icons/Newaita-reborn" "$icons"/Newaita-reborn-*; }

main "$@"
