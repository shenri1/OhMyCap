#!/usr/bin/env bash
# Title: OpenCode Desktop
# Group: Editors and AI
# Source: Official RPM, https://opencode.ai/download
# Note: The RPM is not signed, and dnf upgrade does not update it.
# Note: It is a package called opencode: it replaces a CLI installed by dnf under that name.
set -euo pipefail
# shellcheck source=scripts/lib.sh
source "$(dirname "$0")/../lib.sh"

status() { [[ -e /usr/share/applications/opencode-desktop.desktop ]]; }

install() { sudo dnf install https://opencode.ai/update/api/latest/desktop/opencode/opencode-desktop-linux-x86_64.rpm; }

remove() {
	has opencode || die "OpenCode Desktop was not installed from the RPM; remove it the way you installed it"
	sudo dnf remove -y --no-autoremove opencode
}

main "$@"
