#!/usr/bin/env bash
# Title: Papirus icons
# Group: Desktop
# Source: Fedora
# Note: The papirus-icon-theme package. Installing it does not change the icons in use.
set -euo pipefail
# shellcheck source=scripts/lib.sh
source "$(dirname "$0")/../lib.sh"

status() { has papirus-icon-theme; }

install() { sudo dnf install papirus-icon-theme -y; }

remove() { sudo dnf remove -y --no-autoremove papirus-icon-theme; }

main "$@"
