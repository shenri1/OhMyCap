#!/usr/bin/env bash
# Title: C and C++
# Group: Languages
# Source: Fedora (gcc, clang, cmake, ninja, gdb, valgrind, clang-tools-extra)
# Note: Compilers, build tools, debuggers, and clangd for Zed and Neovim.
# Note: Removing keeps gcc and make, which other things use.
set -euo pipefail
# shellcheck source=scripts/lib.sh
source "$(dirname "$0")/../lib.sh"

packages=(gcc gcc-c++ clang clang-tools-extra cmake ninja-build make gdb valgrind)

status() { has "${packages[@]}"; }

install() { sudo dnf install "${packages[@]} -y"; }

remove() { sudo dnf remove -y --no-autoremove gcc-c++ clang clang-tools-extra cmake ninja-build gdb valgrind; }

main "$@"
