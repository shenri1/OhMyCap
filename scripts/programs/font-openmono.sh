#!/usr/bin/env bash
# Title: OpenMono Nerd
# Group: Desktop
# Source: GitHub release, https://github.com/anomalyco/openmono
# Note: The font of kitty, Zed and the desktop.
# Note: Shows a demo in a kitty window and asks before installing. It goes to ~/.local/share/fonts, after its checksum is verified.
set -euo pipefail
# shellcheck source=scripts/lib.sh
source "$(dirname "$0")/../lib.sh"

dir=$HOME/.local/share/fonts/OpenMonoNerd

status() { [[ -n $(fc-list 'OpenMono Nerd') ]]; }

install() {
	local asset sum url
	command -v unzip >/dev/null || sudo dnf install -y unzip
	tmp=$(mktemp -d)
	trap 'rm -rf "$tmp"' EXIT
	fetch https://api.github.com/repos/anomalyco/openmono/releases/latest "$tmp/latest.json"
	# Each asset has its digest before its address.
	asset=$(grep -oE '"(digest|browser_download_url)": *"[^"]+"' "$tmp/latest.json" |
		awk -F'"' '$2 == "digest" { sum = $4 } $4 ~ /\/OpenMonoNerd-[^\/]*\.zip$/ { print sum, $4; exit }')
	read -r sum url <<<"$asset" || true
	[[ $sum == sha256:* && $url == https://github.com/anomalyco/openmono/* ]] || die "could not find the font and its checksum in the latest release"
	fetch "$url" "$tmp/font.zip"
	echo "${sum#sha256:}  $tmp/font.zip" | sha256sum -c --quiet || die "checksum mismatch for ${url##*/}"
	unzip -qoj "$tmp/font.zip" '*.ttf' '*.txt' -d "$tmp/font"
	offer_font "$tmp/font" 'OpenMono Nerd' "$dir"
}

remove() {
	[[ -d $dir ]] || die "the font was not installed by ohmycap (see: fc-list 'OpenMono Nerd' file); remove it the way you installed it"
	rm -rf "$dir"
	fc-cache -f
}

main "$@"
