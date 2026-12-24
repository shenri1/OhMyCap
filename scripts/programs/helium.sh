#!/usr/bin/env bash
# Title: Helium
# Group: Desktop
# Source: COPR imput/helium, package helium-bin
# Note: A Chromium browser without Google. The COPR is a third party's repository, run by Helium's authors, not Fedora.
set -euo pipefail
# shellcheck source=scripts/lib.sh
source "$(dirname "$0")/../lib.sh"

status() { command -v helium >/dev/null || has helium-bin; }

install() {
	sudo dnf copr enable imput/helium -y
	sudo dnf install helium-bin -y
}

remove() {
	has helium-bin || die "Helium was not installed from the helium-bin package; remove it the way you installed it"
	# The profile in ~/.config stays.
	sudo dnf remove -y --no-autoremove helium-bin
	if [[ $(dnf repolist --enabled) == *imput:helium* ]]; then sudo dnf copr disable imput/helium; fi
}

main "$@"
