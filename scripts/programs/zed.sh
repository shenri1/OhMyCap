#!/usr/bin/env bash
# Title: Zed
# Group: Editors and AI
# Source: Official installer, https://zed.dev/install.sh
# Note: Editor. It goes to ~/.local and updates itself.
set -euo pipefail
# shellcheck source=scripts/lib.sh
source "$(dirname "$0")/../lib.sh"

bin=$HOME/.local/bin/zed

status() { command -v zed >/dev/null || [[ -x $bin ]] || has zed; }

install() { run_remote https://zed.dev/install.sh; }

remove() {
	if [[ -d $HOME/.local/zed.app && -x $bin ]]; then
		# Zed asks by itself whether to keep the settings.
		"$bin" --uninstall
	elif has zed; then
		sudo dnf remove -y --no-autoremove zed
	else
		die "Zed was installed some other way (Flatpak?); remove it that way"
	fi
}

main "$@"
