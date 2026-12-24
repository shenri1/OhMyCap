#!/usr/bin/env bash
# Title: JetBrainsMono Nerd Font
# Group: Desktop
# Source: GitHub release, https://github.com/ryanoasis/nerd-fonts
# Note: The icons the terminal programs draw. It goes to ~/.local/share/fonts, after its checksum is verified.
set -euo pipefail
# shellcheck source=scripts/lib.sh
source "$(dirname "$0")/../lib.sh"
# TODO: GIVE THE USER OPTIONS TO DOWNLOAD NERD FONTS
dir=$HOME/.local/share/fonts/JetBrainsMonoNerd
releases=https://github.com/ryanoasis/nerd-fonts/releases

status() { [[ -n $(fc-list 'JetBrainsMono Nerd Font') ]]; }

install() {
	local tag file=JetBrainsMono.tar.xz
	tag=$(curl -fsSLI -o /dev/null -w '%{url_effective}' "$releases/latest") || die "could not find the latest release"
	tag=${tag##*/}
	tmp=$(mktemp -d)
	trap 'rm -rf "$tmp"' EXIT
	fetch "$releases/download/$tag/$file" "$tmp/$file"
	fetch "$releases/download/$tag/SHA-256.txt" "$tmp/SHA-256.txt"
	grep -F "  $file" "$tmp/SHA-256.txt" >"$tmp/sum" || die "$file is not in SHA-256.txt"
	(cd "$tmp" && sha256sum -c sum) || die "checksum mismatch for $file"
	mkdir -p "$dir"
	tar -xJf "$tmp/$file" -C "$dir"
	fc-cache -f "$dir"
}

remove() {
	[[ -d $dir ]] || die "the font was not installed by ohmycap (see: fc-list 'JetBrainsMono Nerd Font' file); remove it the way you installed it"
	rm -rf "$dir"
	fc-cache -f
}

main "$@"
