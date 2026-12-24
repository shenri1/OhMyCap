#!/usr/bin/env bash
# Title: Python
# Group: Languages
# Source: Fedora (python3-devel, python3-pip, uv, ruff); basedpyright from PyPI, with uv
# Note: Removing keeps python3 itself, which Fedora needs.
set -euo pipefail
# shellcheck source=scripts/lib.sh
source "$(dirname "$0")/../lib.sh"

export PATH="$PATH:$HOME/.local/bin"
packages=(python3-devel python3-pip uv ruff)

# uv and ruff count however they got here.
status() {
	has python3-devel python3-pip &&
		command -v uv >/dev/null &&
		command -v ruff >/dev/null &&
		command -v basedpyright-langserver >/dev/null
}

install() {
	sudo dnf install "${packages[@]} -y"
	command -v basedpyright-langserver >/dev/null || uv tool install basedpyright
}

remove() {
	if command -v uv >/dev/null && uv tool list 2>/dev/null | grep -q '^basedpyright '; then
		uv tool uninstall basedpyright
	fi
	sudo dnf remove -y --no-autoremove "${packages[@]}"
}

main "$@"
