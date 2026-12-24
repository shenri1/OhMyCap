#!/usr/bin/env bash
# Title: Docker
# Group: Containers
# Source: Docker's official repository, https://docs.docker.com/engine/install/fedora/
# Note: Engine, CLI, containerd, Buildx and Compose. The service is enabled.
# Note: Whoever is in the docker group is root in practice. You are asked before joining it.
set -euo pipefail
# shellcheck source=scripts/lib.sh
source "$(dirname "$0")/../lib.sh"

packages=(docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin)
repo=/etc/yum.repos.d/docker-ce.repo

status() { command -v dockerd >/dev/null; }

install() {
	[[ -e $repo ]] || sudo dnf config-manager addrepo --from-repofile https://download.docker.com/linux/fedora/docker-ce.repo
	say "If dnf asks about Docker's key, the fingerprint must be:"
	echo "060A 61C5 1B55 8A7F 742B 77AA C52F EB6B 621E 9F35"
	sudo dnf install "${packages[@]}" -y
	sudo systemctl enable --now docker
	[[ " $(id -nG "$USER") " == *" docker "* ]] && return
	say "The docker group lets you run docker without sudo. It equals root: a container can change any file."
	if ask "Add $USER to the docker group?"; then
		sudo usermod -aG docker "$USER"
		say "Log out and in again for it to take effect."
	fi
}

remove() {
	has docker-ce || die "Docker was not installed from Docker's packages; remove it the way you installed it"
	sudo dnf remove -y --no-autoremove "${packages[@]}"
	sudo rm -f "$repo"
	if ask "Also delete every image, container and volume (/var/lib/docker, /var/lib/containerd)? There is no way back."; then
		sudo rm -rf /var/lib/docker /var/lib/containerd
	fi
}

main "$@"
