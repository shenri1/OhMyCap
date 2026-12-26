#!/usr/bin/env bash
# Title: Terminal kit
# Group: Terminal
# Source: Fedora
# Note: fish, kitty, Neovim, btop, fastfetch, and what the fish aliases call: bat, eza and dust. LazyVim needs git, which stays when this is removed.
set -euo pipefail
# shellcheck source=scripts/lib.sh
source "$(dirname "$0")/../lib.sh"

packages=(fish kitty neovim git btop fastfetch bat eza du-dust ripgrep fd-find fzf)

status() { has "${packages[@]}"; }

install() { sudo dnf install "${packages[@]}" -y; }

remove() {
	# Without its login shell a user can't log in.
	[[ $(getent passwd "$USER") != *fish ]] || die "fish is your login shell: change it first, in Dotfiles"
	# kitty stays: it may be the only terminal left.
	sudo dnf remove -y --no-autoremove fish neovim btop fastfetch bat eza du-dust ripgrep fd-find fzf
}

main "$@"
