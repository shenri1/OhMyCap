#!/usr/bin/env bash
# Removes the packages of unwanted apps: debloat.sh remove PACKAGE...
# It rehearses first and stops if the removal would take anything the desktop
# needs, unused dependencies included. User files are not touched.
set -euo pipefail
# shellcheck source=scripts/lib.sh
source "$(dirname "$0")/lib.sh"

essential=('plasma-*' 'kwin*' 'kscreenlocker*' 'sddm*' 'dolphin*' konsole-part spectacle 'kf6-kwallet*'
	'pam-kwallet*' xdg-desktop-portal-kde 'polkit-kde*' 'NetworkManager*' 'dnf5*' sudo 'kitty*')

# Prints the package names of dnf's transaction table, or fails when the table
# isn't exactly what is expected.
transaction() {
	awk '
		/^Package +Arch +Version/ { table = 1; next }
		/^Transaction Summary:/ { table = 0; summary = 1; next }
		table && /^Removing[^:]*:$/ { next }
		table && /^ [^ ]+ +(x86_64|i686|noarch) / { print $1; found++; next }
		table && /^$/ { next }
		table { bad = 1 }
		summary && /^ Removing: +[0-9]+ packages?$/ { total = $2; next }
		summary && /^ [A-Z]/ { bad = 1 }
		END { exit bad || !found || found != total }
	'
}

remove() {
	(($#)) || die "no packages given"
	local arg name pattern out list kept=()
	for arg; do
		[[ $arg == [[:alnum:]]* ]] || die "not a package name: $arg"
		[[ $arg != konsole ]] || command -v kitty >/dev/null || die "install kitty first: Konsole may be the only terminal"
	done

	say "Rehearsing the removal (nothing is changed yet)"
	# dnf exits with 1 when told no, so the table decides.
	out=$(LC_ALL=C dnf remove --assumeno "$@" </dev/null) || true
	list=$(transaction <<<"$out") || {
		printf '%s\n' "$out"
		die "nothing to remove, or dnf's list can't be read: nothing was removed"
	}

	while read -r name; do
		for pattern in "${essential[@]}"; do
			# shellcheck disable=SC2053 # a glob on purpose
			[[ $name != $pattern ]] || kept+=("$name")
		done
	done <<<"$list"

	printf '%s\n' "$out"
	((${#kept[@]} == 0)) || die "this would also remove essential packages (${kept[*]}): nothing was removed"

	sudo dnf remove "$@"
}

[[ ${1:-} == remove ]] || die "usage: ${0##*/} remove PACKAGE..."
shift
remove "$@"
