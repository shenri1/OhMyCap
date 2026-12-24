#!/usr/bin/env bash
# Title: D
# Group: Languages
# Source: Fedora (ldc, dub); serve-d from github.com/Pure-D/serve-d
# Note: serve-d is the latest release, newer than its old betas, checked against GitHub's sha256, in ~/.local/bin.
set -euo pipefail
# shellcheck source=scripts/lib.sh
source "$(dirname "$0")/../lib.sh"

export PATH="$PATH:$HOME/.local/bin"
dir=$HOME/.local/share/serve-d
link=$HOME/.local/bin/serve-d

status() { has ldc dub && command -v serve-d >/dev/null; }

install() {
	sudo dnf install ldc dub jq -y
	# A serve-d that isn't ours stays as it is.
	if command -v serve-d >/dev/null && [[ $(command -v serve-d) != "$link" || $(readlink "$link") != "$dir/serve-d" ]]; then
		say "serve-d is already installed: $(command -v serve-d)"
		return
	fi
	tmp=$(mktemp -d)
	trap 'rm -rf "$tmp"' EXIT
	fetch https://api.github.com/repos/Pure-D/serve-d/releases/latest "$tmp/release.json"
	local url digest
	read -r url digest < <(jq -r '.assets[] | select(.name | endswith("linux-x86_64.tar.xz")) | "\(.browser_download_url) \(.digest)"' "$tmp/release.json")
	[[ $digest == sha256:* ]] || die "no serve-d download with a checksum"
	fetch "$url" "$tmp/serve-d.tar.xz"
	echo "${digest#sha256:}  $tmp/serve-d.tar.xz" | sha256sum -c --quiet || die "wrong checksum: $url"
	tar -xJf "$tmp/serve-d.tar.xz" -C "$tmp" serve-d
	mkdir -p "$dir" "${link%/*}"
	mv "$tmp/serve-d" "$dir/serve-d"
	ln -sfn "$dir/serve-d" "$link"
}

remove() {
	if [[ $(readlink "$link") == "$dir/serve-d" ]]; then
		rm -f "$link"
		rm -rf "$dir"
	fi
	sudo dnf remove -y --no-autoremove ldc dub
}

main "$@"
