#!/usr/bin/env bash
# Title: Flatery icons
# Group: Desktop
# Source: GitHub, https://github.com/cbrnix/Flatery
# Note: All its colors, light and dark, in ~/.local/share/icons. Choose one in KDE: installing does not change the icons in use.
# Note: About 190 MB. Its last change was in 2022. Free for non-commercial use (CC BY-NC-SA 3.0).
set -euo pipefail
# shellcheck source=scripts/lib.sh
source "$(dirname "$0")/../lib.sh"

status() { has_icons Flatery; }

install() {
	tmp=$(mktemp -d)
	trap 'rm -rf "$tmp"' EXIT
	fetch_repo cbrnix/Flatery "$tmp/src"
	rm -r "$tmp/src/Flatery-wallpapers"
	mkdir -p "$icons"
	# The colors link to the main theme, which goes last: it is what status looks for.
	cp -r "$tmp/src"/Flatery-* "$tmp/src/Flatery" "$icons"
}

remove() { remove_icons Flatery "$icons/Flatery" "$icons"/Flatery-*; }

main "$@"
