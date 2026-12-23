#!/usr/bin/env bash
# Removes the packages of unwanted programs: debloat.sh remove PACKAGE...
# It rehearses first and stops if the removal would take anything the system
# needs, unused dependencies included. User files are not touched.
# debloat.sh list prints the programs: "locked" or "free", name and summary.
set -euo pipefail
# shellcheck source=scripts/lib.sh
source "$(dirname "$0")/lib.sh"

# Without these the machine may not start, go online, log in or show a desktop.
# What they require is just as essential.
essential=(
	# Start, hardware and disks
	kernel 'kernel-*' 'grub2-*' 'shim-*' 'dracut*' 'plymouth*' efibootmgr 'systemd*' '*-firmware' microcode_ctl
	'*nvidia*' 'akmod*' 'mesa-*' 'libglvnd*' btrfs-progs e2fsprogs xfsprogs dosfstools cryptsetup lvm2 mdadm 'udisks2*'
	'zram-generator*'
	# Base
	glibc bash coreutils util-linux shadow-utils passwd sudo 'polkit*' 'pam*' authselect 'sssd-*' 'selinux-policy*' rpm
	'dnf5*' 'fedora-release*' 'fedora-repos*' flatpak chrony
	# Network, sound and Bluetooth
	'NetworkManager*' wpa_supplicant ModemManager firewalld iproute 'pipewire*' wireplumber 'alsa-ucm*' bluez bluedevil
	# Desktop
	'plasma-*' 'kwin*' 'kscreen*' 'sddm*' kcm-plasmalogin 'kde-settings*' 'xdg-desktop-portal*' xorg-x11-server-Xwayland
	'default-fonts-core-*' 'dolphin*' konsole-part spectacle 'kf6-kwallet*' 'kitty*'
)
# Named like the desktop, but it runs without them.
optional='^plasma-(welcome|discover|systemmonitor|print-manager|nm-)'

# Prints every installed package the system needs.
locked() {
	local roots names shell
	mapfile -t names < <(cat /etc/dnf/protected.d/*.conf 2>/dev/null | grep -E '^[[:alnum:]]')
	shell=$(getent passwd "$(id -u)" | cut -d: -f7)
	shell=$(rpm -qf --qf '%{NAME}\n' "$shell" 2>/dev/null) && names+=("$shell")
	# Names that match nothing are fine: not everyone has sddm.
	roots=$(dnf -q repoquery --installed --qf '%{name}\n' "${essential[@]}" "${names[@]}" 2>/dev/null | grep -vE "$optional") || true
	mapfile -t names <<<"$roots"
	# Only Fedora's own packages: browsers from elsewhere claim to provide the
	# system libraries they bundle. The rehearsal still catches a real need.
	roots+=$'\n'$(dnf -q repoquery --installed --providers-of=requires --recursive --qf '%{name}\n' "${names[@]}" 2>/dev/null |
		grep -Fx "$(rpm -qa --qf '%{VENDOR}\t%{NAME}\n' | sed -n 's/^Fedora Project\t//p')") || true
	# Fail rather than leave the system unprotected.
	for name in glibc systemd kernel-core dnf5 rpm; do
		grep -qx "$name" <<<"$roots" || return 1
	done
	sort -u <<<"$roots" | grep .
}

list() {
	local needed programs apps
	needed=$(locked) || die "could not find out what the system needs"
	# What someone or the Fedora installer chose, and everything in the menu; the
	# rest are dependencies, which go away with their programs.
	programs=$(dnf -q repoquery --userinstalled --qf '%{name}\n' 2>/dev/null) || die "dnf could not list the programs"
	mapfile -t apps < <(grep -LE '^(NoDisplay|Hidden)=true' /usr/share/applications/*.desktop)
	programs+=$'\n'$(rpm -qf --qf '%{NAME}\n' "${apps[@]}" 2>/dev/null | grep -v ' ') || true
	rpm -qa --qf '%{NAME}\t%{SUMMARY}\n' | sort -u -t $'\t' -k1,1 | awk -F'\t' '
		FILENAME == ARGV[1] { needed[$1]; next }
		FILENAME == ARGV[2] { program[$1]; next }
		$1 in program { print ($1 in needed ? "locked" : "free") "\t" $0 }
	' <(echo "$needed") <(echo "$programs") -
}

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
	local arg out list needed kept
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

	needed=$(locked) || die "could not find out what the system needs: nothing was removed"
	kept=$(grep -Fx "$needed" <<<"$list" | paste -sd ' ') || true

	printf '%s\n' "$out"
	[[ -z $kept ]] || die "this would remove packages the system needs ($kept): nothing was removed"

	# The caller asked already, and the rehearsal passed.
	sudo dnf remove -y "$@"
}

case ${1:-} in
list) list ;;
remove) remove "${@:2}" ;;
*) die "usage: ${0##*/} list | remove PACKAGE..." ;;
esac
