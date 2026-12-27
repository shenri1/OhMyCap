#!/usr/bin/env bash
# Title: Lua
# Group: Languages
# Source: Fedora (lua, lua-devel, luarocks); lua-language-server from github.com/LuaLS/lua-language-server
# Note: lua-language-server is the latest release, checked against GitHub's sha256, in ~/.local/share/lua-language-server. Neovim uses it for its own configuration too.
# Note: In Zed, install the Lua extension: it finds this server.
# Note: Removing keeps lua itself, which other programs may use.
set -euo pipefail
# shellcheck source=scripts/lib.sh
source "$(dirname "$0")/../lib.sh"

export PATH="$PATH:$HOME/.local/bin"
packages=(lua lua-devel luarocks)
dir=$HOME/.local/share/lua-language-server
link=$HOME/.local/bin/lua-language-server

status() { has "${packages[@]}" && command -v lua-language-server >/dev/null; }

install() {
	sudo dnf install "${packages[@]}" jq -y
	# A server that isn't ours stays as it is.
	if command -v lua-language-server >/dev/null && [[ $(command -v lua-language-server) != "$link" || $(readlink "$link") != "$dir/bin/lua-language-server" ]]; then
		say "lua-language-server is already installed: $(command -v lua-language-server)"
		return
	fi
	tmp=$(mktemp -d)
	trap 'rm -rf "$tmp"' EXIT
	fetch https://api.github.com/repos/LuaLS/lua-language-server/releases/latest "$tmp/release.json"
	local url digest
	read -r url digest < <(jq -r '.assets[] | select(.name | endswith("linux-x64.tar.gz")) | "\(.browser_download_url) \(.digest)"' "$tmp/release.json") || true
	[[ ${digest:-} == sha256:* ]] || die "no lua-language-server download with a checksum"
	fetch "$url" "$tmp/server.tar.gz"
	echo "${digest#sha256:}  $tmp/server.tar.gz" | sha256sum -c --quiet || die "wrong checksum: $url"
	mkdir "$tmp/server"
	tar -xzf "$tmp/server.tar.gz" -C "$tmp/server"
	mkdir -p "${dir%/*}" "${link%/*}"
	rm -rf "$dir"
	mv "$tmp/server" "$dir"
	ln -sfn "$dir/bin/lua-language-server" "$link"
}

remove() {
	if [[ $(readlink "$link") == "$dir/bin/lua-language-server" ]]; then
		rm -f "$link"
		rm -rf "$dir"
	fi
	sudo dnf remove -y --no-autoremove lua-devel luarocks
}

main "$@"
