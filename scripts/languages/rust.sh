#!/usr/bin/env bash
# Title: Rust
# Group: Languages
# Source: Fedora (rustup); the toolchain and rust-analyzer from rustup
# Note: rustup downloads Rust into ~/.rustup and ~/.cargo and checks it itself.
# Note: Your shell needs ~/.cargo/bin on PATH. A rustup from rustup.rs is used as it is.
set -euo pipefail
# shellcheck source=scripts/lib.sh
source "$(dirname "$0")/../lib.sh"

export PATH="$HOME/.cargo/bin:$PATH"

# The proxy in ~/.cargo/bin exists even without the component: ask rustup.
status() { RUSTUP_AUTO_INSTALL=0 rustup which rust-analyzer &>/dev/null || return 1; }

install() {
	if ! command -v rustup >/dev/null; then
		! has rust || die "Fedora's rust package gets in the way of rustup: remove it first"
		# gcc links what rustc compiles.
		sudo dnf install rustup gcc -y
		rustup-init --no-modify-path
	fi
	rustup show active-toolchain &>/dev/null || rustup default stable
	rustup component add rust-analyzer
}

remove() {
	if ! command -v rustup >/dev/null; then
		die "rustup is not installed"
	fi
	if ! ask "Uninstall all of Rust? This deletes ~/.rustup and ~/.cargo, with the programs cargo installed."; then
		rustup component remove rust-analyzer
		return
	fi
	rustup self uninstall
	if has rustup; then sudo dnf remove -y --no-autoremove rustup; fi
}

main "$@"
