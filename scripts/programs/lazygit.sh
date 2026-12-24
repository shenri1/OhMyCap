#!/usr/bin/env bash
# Title: lazygit
# Group: Terminal
# Source: Fedora
# Note: Git in the terminal. Fedora's package is newer than the dejan/lazygit COPR.
set -euo pipefail
# shellcheck source=scripts/lib.sh
source "$(dirname "$0")/../lib.sh"

status() { command -v lazygit >/dev/null; }

install() { sudo dnf install lazygit -y; }

remove() {
	local package
	package=$(rpm -qf --qf '%{NAME}' "$(command -v lazygit)") || die "lazygit is not from a package; delete $(command -v lazygit) yourself"
	sudo dnf remove -y --no-autoremove "$package"
}

main "$@"
