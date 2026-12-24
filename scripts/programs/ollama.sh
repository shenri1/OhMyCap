#!/usr/bin/env bash
# Title: Ollama
# Group: Editors and AI
# Source: Official installer, https://ollama.com/install.sh
# Note: Installs only: no models, no settings. The service is enabled, and you join the ollama group.
# Note: The Radeon RX 7600 is supported by ROCm, which the installer downloads and gives the render and video groups. Vulkan also works.
# TODO: THE RX 7600 IS MAINTAINER GPU, DO IT FOR OTHERS
set -euo pipefail
# shellcheck source=scripts/lib.sh
source "$(dirname "$0")/../lib.sh"

status() { command -v ollama >/dev/null || [[ -x /usr/local/bin/ollama ]]; }

install() { run_remote https://ollama.com/install.sh; }

remove() {
	local bin prefix unit=/etc/systemd/system/ollama.service
	bin=$(command -v ollama || echo /usr/local/bin/ollama)
	if rpm -qf "$bin" &>/dev/null; then
		sudo dnf remove -y --no-autoremove "$(rpm -qf --qf '%{NAME}' "$bin")"
		return
	fi
	case $bin in
	/usr/local/bin/ollama | /usr/bin/ollama | /bin/ollama) prefix=${bin%/bin/ollama} ;;
	*) die "ollama is at $bin; remove it the way you installed it" ;;
	esac
	if [[ -e $unit ]]; then
		sudo systemctl disable --now ollama
		sudo rm "$unit"
		sudo systemctl daemon-reload
	fi
	sudo rm -rf "$prefix/lib/ollama"
	sudo rm "$bin"
	# The user owns the models, so both go together.
	if ask "Also delete the downloaded models (/usr/share/ollama) and the ollama user? There is no way back."; then
		if id ollama &>/dev/null; then sudo userdel ollama; fi
		if getent group ollama >/dev/null; then sudo groupdel ollama; fi
		sudo rm -rf /usr/share/ollama
	fi
}

main "$@"
