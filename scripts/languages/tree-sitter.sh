#!/usr/bin/env bash
# Title: Tree-sitter
# Group: Tools
# Source: Fedora (tree-sitter-cli, gcc, gcc-c++)
# Note: nvim-treesitter needs them to build its parsers.
# Note: Removing keeps the compilers.
set -euo pipefail
# shellcheck source=scripts/lib.sh
source "$(dirname "$0")/../lib.sh"

export PATH="$PATH:$HOME/.cargo/bin:$HOME/.local/bin"

status() {
	command -v tree-sitter >/dev/null &&
		command -v gcc >/dev/null &&
		command -v g++ >/dev/null
}

install() { sudo dnf install tree-sitter-cli gcc gcc-c++ -y; }

remove() { sudo dnf remove -y --no-autoremove tree-sitter-cli; }

main "$@"
