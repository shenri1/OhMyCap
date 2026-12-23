#!/usr/bin/env bash
# Title: lazydocker
# Group: Containers
# Source: GitHub release, https://github.com/jesseduffield/lazydocker
# Note: Docker in the terminal. The binary goes to ~/.local/bin, after its checksum is verified.
set -euo pipefail
# shellcheck source=scripts/lib.sh
source "$(dirname "$0")/../lib.sh"

bin=$HOME/.local/bin/lazydocker
releases=https://github.com/jesseduffield/lazydocker/releases

status() { command -v lazydocker >/dev/null || [[ -x $bin ]]; }

install() {
	local tag file
	# /latest redirects to the tag's page.
	tag=$(curl -fsSLI -o /dev/null -w '%{url_effective}' "$releases/latest") || die "could not find the latest release"
	tag=${tag##*/}
	file=lazydocker_${tag#v}_Linux_x86_64.tar.gz
	tmp=$(mktemp -d)
	trap 'rm -rf "$tmp"' EXIT
	fetch "$releases/download/$tag/$file" "$tmp/$file"
	fetch "$releases/download/$tag/checksums.txt" "$tmp/checksums.txt"
	grep -F " $file" "$tmp/checksums.txt" >"$tmp/sum" || die "$file is not in checksums.txt"
	(cd "$tmp" && sha256sum -c sum) || die "checksum mismatch for $file"
	tar -xzf "$tmp/$file" -C "$tmp" lazydocker
	mkdir -p "${bin%/*}"
	command install -m 755 "$tmp/lazydocker" "$bin"
}

remove() {
	if [[ -e $bin ]]; then
		rm -f "$bin"
	elif has lazydocker; then
		sudo dnf remove -y --no-autoremove lazydocker
		if [[ $(dnf repolist --enabled) == *atim:lazydocker* ]]; then sudo dnf copr disable atim/lazydocker; fi
	else
		die "lazydocker is at $(command -v lazydocker); delete it the way you installed it"
	fi
}

main "$@"
