#!/bin/sh
# Installs ohmycap from a GitHub release.
# Environment: VERSION (default: latest), BIN_DIR (default: ~/.local/bin).
set -eu

repo=shenri1/OhMyCap

die() {
	echo "install.sh: $*" >&2
	exit 1
}

fetch() { curl -fsSL --proto '=https' -o "$2" "$1" || die "download failed: $1"; }

# Everything runs from main, so a truncated "curl | sh" does nothing.
main() {
	[ "$(uname -s) $(uname -m)" = "Linux x86_64" ] || die "there is no binary for $(uname -s) $(uname -m)"
	[ "$(id -u)" -ne 0 ] || die "run it as your own user, not as root"

	tmp=$(mktemp -d)
	trap 'rm -rf "$tmp"' EXIT

	version=${VERSION:-}
	if [ -z "$version" ]; then
		fetch "https://api.github.com/repos/$repo/releases/latest" "$tmp/latest.json"
		version=$(sed -n 's/.*"tag_name": *"\([^"]*\)".*/\1/p' "$tmp/latest.json")
		[ -n "$version" ] || die "could not find the latest release"
	fi
	version=${version#v}

	file=ohmycap_${version}_linux_amd64.tar.gz
	url=https://github.com/$repo/releases/download/v$version
	fetch "$url/$file" "$tmp/$file"
	fetch "$url/checksums.txt" "$tmp/checksums.txt"
	grep -F "  $file" "$tmp/checksums.txt" >"$tmp/sum" || die "$file is not listed in checksums.txt"
	(cd "$tmp" && sha256sum -c --quiet sum) || die "checksum mismatch for $file"

	tar -xzf "$tmp/$file" -C "$tmp" ohmycap
	bin_dir=${BIN_DIR:-$HOME/.local/bin}
	mkdir -p "$bin_dir"
	# Remove first: overwriting a running binary fails with "Text file busy".
	rm -f "$bin_dir/ohmycap"
	cp "$tmp/ohmycap" "$bin_dir/ohmycap"
	chmod 755 "$bin_dir/ohmycap"
	echo "ohmycap $version installed to $bin_dir/ohmycap"

	case ":$PATH:" in
	*":$bin_dir:"*) ;;
	*) echo "warning: $bin_dir is not in your PATH" >&2 ;;
	esac
}

main
