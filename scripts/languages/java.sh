#!/usr/bin/env bash
# Title: Java
# Group: Languages
# Source: Fedora (java-25-openjdk-devel, maven); jdtls from download.eclipse.org
# Note: jdtls is the latest milestone, checked against its sha256, in ~/.local/share/jdtls.
set -euo pipefail
# shellcheck source=scripts/lib.sh
source "$(dirname "$0")/../lib.sh"

export PATH="$PATH:$HOME/.local/bin"
packages=(java-25-openjdk-devel maven)
dir=$HOME/.local/share/jdtls
link=$HOME/.local/bin/jdtls
url=https://download.eclipse.org/jdtls/milestones

status() { has "${packages[@]}" && command -v jdtls >/dev/null; }

install() {
	sudo dnf install "${packages[@]} -y"
	# A jdtls that isn't ours stays as it is.
	if command -v jdtls >/dev/null && [[ $(readlink -f "$(command -v jdtls)") != "$(readlink -f "$dir")"/* ]]; then
		say "jdtls is already installed: $(command -v jdtls)"
		return
	fi
	tmp=$(mktemp -d)
	trap 'rm -rf "$tmp"' EXIT
	fetch "$url/" "$tmp/index"
	local version file
	version=$(grep -oE 'milestones/[0-9]+\.[0-9]+\.[0-9]+' "$tmp/index" | sort -V | tail -n1)
	version=${version#*/}
	[[ -n $version ]] || die "no jdtls release found at $url"
	fetch "$url/$version/latest.txt" "$tmp/latest"
	file=$(<"$tmp/latest")
	fetch "$url/$version/$file" "$tmp/jdtls.tar.gz"
	fetch "$url/$version/$file.sha256" "$tmp/sha256"
	echo "$(cut -d' ' -f1 "$tmp/sha256")  $tmp/jdtls.tar.gz" | sha256sum -c --quiet || die "wrong checksum: $file"
	mkdir "$tmp/jdtls"
	tar -xzf "$tmp/jdtls.tar.gz" -C "$tmp/jdtls"
	mkdir -p "${dir%/*}" "${link%/*}"
	rm -rf "$dir"
	mv "$tmp/jdtls" "$dir"
	ln -sfn "$dir/bin/jdtls" "$link"
}

remove() {
	if [[ $(readlink "$link") == "$dir/bin/jdtls" ]]; then
		rm -f "$link"
		rm -rf "$dir"
	fi
	sudo dnf remove -y --no-autoremove "${packages[@]}"
}

main "$@"
