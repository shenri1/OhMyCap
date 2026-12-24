#!/usr/bin/env bash
# Title: Go
# Group: Languages
# Source: Fedora (golang, delve, gopls, libtree-sitter-go)
# Note: The compiler, the delve debugger, and gopls for Zed and Neovim.
set -euo pipefail
# shellcheck source=scripts/lib.sh
source "$(dirname "$0")/../lib.sh"

packages=(golang delve gopls libtree-sitter-go)

status() { has "${packages[@]}"; }

install() { sudo dnf install "${packages[@]} -y"; }

remove() { sudo dnf remove -y --no-autoremove "${packages[@]}"; }

main "$@"
