#!/usr/bin/env bash
# Title: Hermes Agent
# Group: Editors and AI
# Source: Official installer, https://hermes-agent.nousresearch.com
# Note: Optional AI agent from Nous Research. The browser, computer use and the background service are extras: you are asked.
set -euo pipefail
# shellcheck source=scripts/lib.sh
source "$(dirname "$0")/../lib.sh"

bin=$HOME/.local/bin/hermes

status() { [[ -x $bin ]] || command -v hermes >/dev/null; }

install() {
	local args=()
	ask "Install the browser (Chromium) for web tasks?" || args+=(--skip-browser)
	ask "Install computer use (controls the desktop)?" || args+=(--skip-computer-use)
	if ask "Run the gateway as a background service that starts on login?"; then
		args+=(--install-gateway-service)
	else
		args+=(--no-gateway-service)
	fi
	run_remote https://hermes-agent.nousresearch.com/install.sh "${args[@]}"
}

remove() {
	[[ -x $bin ]] || die "hermes is at $(command -v hermes); remove it the way you installed it"
	# Its uninstaller asks what to keep.
	"$bin" uninstall
}

main "$@"
