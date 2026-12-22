#!/usr/bin/env bash
# Title: Node.js
# Group: Languages
# Source: pnpm from get.pnpm.io; Node and vtsls with pnpm
# Note: pnpm manages the Node versions. The installer checks its own signature.
# Note: Your shell needs ~/.local/share/pnpm/bin on PATH; the installer is told not to edit its files.
# Note: Removing takes vtsls, and Node if you say so. pnpm stays, with whatever else it installed.
set -euo pipefail
# shellcheck source=scripts/lib.sh
source "$(dirname "$0")/../lib.sh"

export PNPM_HOME=${PNPM_HOME:-$HOME/.local/share/pnpm}
export PATH="$PNPM_HOME/bin:$PNPM_HOME:$PATH"

status() {
	command -v node >/dev/null &&
		command -v pnpm >/dev/null &&
		command -v vtsls >/dev/null
}

install() {
	if [[ ! -x $PNPM_HOME/bin/pnpm && ! -x $PNPM_HOME/pnpm ]]; then
		PNPM_NO_MODIFY_PATH=1 run_remote https://get.pnpm.io/install.sh
	fi
	[[ -x $PNPM_HOME/bin/node || -x $PNPM_HOME/node ]] || pnpm runtime set node lts -g
	pnpm add -g @vtsls/language-server
}

remove() {
	command -v pnpm >/dev/null || die "pnpm is not installed: nothing here was installed by it"
	pnpm remove -g @vtsls/language-server
	if [[ -x $PNPM_HOME/bin/node ]] && ask "Also remove the Node that pnpm installed?"; then
		pnpm runtime unset node -g
	fi
}

main "$@"
