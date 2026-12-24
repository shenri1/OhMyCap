#!/usr/bin/env bash
# Title: Starship
# Group: Terminal
# Source: COPR atim/starship
# Note: The shell prompt. The COPR is a third party's repository, not Fedora's nor Starship's.
set -euo pipefail
# shellcheck source=scripts/lib.sh
source "$(dirname "$0")/../lib.sh"

status() { command -v starship >/dev/null || [[ -x $HOME/.local/bin/starship ]]; }

install() {
	sudo dnf copr enable atim/starship -y
	sudo dnf install starship -y
}

remove() {
	has starship || die "starship is not from a package; delete the binary yourself"
	sudo dnf remove -y --no-autoremove starship
	if [[ $(dnf repolist --enabled) == *atim:starship* ]]; then sudo dnf copr disable atim/starship; fi
}

main "$@"
