#!/usr/bin/env bash
# Removes the packages of unwanted programs: debloat.sh remove PACKAGE...
# It rehearses first and stops if the removal would take anything the system
# needs. User files are not touched.
# debloat.sh clean removes the dependencies nothing uses any more.
# debloat.sh protect has every program that uses dnf refuse too; unprotect ends it.
# debloat.sh list prints the programs: "locked", "free" or "unused", name and
# summary.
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

protection=/etc/dnf/protected.d/ohmycap.conf

# Prints the installed packages named above, dnf's own list and the login shell.
roots() {
	local names shell file
	mapfile -t names < <(for file in /etc/dnf/protected.d/*.conf; do
		[[ $file == "$protection" ]] || grep -hE '^[[:alnum:]]' "$file"
	done)
	shell=$(getent passwd "$(id -u)" | cut -d: -f7)
	shell=$(rpm -qf --qf '%{NAME}\n' "$shell" 2>/dev/null) && names+=("$shell")
	# Names that match nothing are fine: not everyone has sddm.
	dnf -q repoquery --installed --qf '%{name}\n' "${essential[@]}" "${names[@]}" 2>/dev/null | grep -vE "$optional" | sort -u
}

# Prints every installed package the system needs.
locked() {
	local roots names name
	roots=$(roots) || true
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
	local needed programs apps unused leftover
	exec {unused}< <(dnf -q repoquery --unneeded --qf '%{name}\n' 2>/dev/null) # meanwhile
	leftover=$!
	needed=$(locked) || die "could not find out what the system needs"
	# What someone or the Fedora installer chose, and everything in the menu; the
	# rest are dependencies, listed once nothing uses them.
	programs=$(dnf -q repoquery --userinstalled --qf '%{name}\n' 2>/dev/null) || die "dnf could not list the programs"
	mapfile -t apps < <(grep -LE '^(NoDisplay|Hidden)=true' /usr/share/applications/*.desktop)
	programs+=$'\n'$(rpm -qf --qf '%{NAME}\n' "${apps[@]}" 2>/dev/null | grep -v ' ') || true
	unused=$(cat <&"$unused")
	wait "$leftover" || die "dnf could not list the unused packages"
	rpm -qa --qf '%{NAME}\t%{SUMMARY}\n' | sort -u -t $'\t' -k1,1 | awk -F'\t' '
		FILENAME == ARGV[1] { needed[$1]; next }
		FILENAME == ARGV[2] { program[$1]; next }
		FILENAME == ARGV[3] { unused[$1]; next }
		$1 in unused { print "unused\t" $0; next }
		$1 in program { print ($1 in needed ? "locked" : "free") "\t" $0 }
	' <(echo "$needed") <(echo "$programs") <(echo "$unused") -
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

# rehearse ARG...: stops unless "dnf ARG..." can go ahead.
rehearse() {
	local out list needed kept
	say "Rehearsing the removal (nothing is changed yet)"
	# dnf exits with 1 when told no, so the table decides.
	out=$(LC_ALL=C dnf "$@" --assumeno </dev/null) || true
	list=$(transaction <<<"$out") || {
		printf '%s\n' "$out"
		die "nothing to remove, or dnf's list can't be read: nothing was removed"
	}

	needed=$(locked) || die "could not find out what the system needs: nothing was removed"
	kept=$(grep -Fx "$needed" <<<"$list" | paste -sd ' ') || true

	printf '%s\n' "$out"
	[[ -z $kept ]] || die "this would remove packages the system needs ($kept): nothing was removed"
}

# Neither one asks again: the caller did, and the rehearsal passed.
remove() {
	(($#)) || die "no packages given"
	local arg
	for arg; do
		[[ $arg == [[:alnum:]]* ]] || die "not a package name: $arg"
		[[ $arg != konsole ]] || command -v kitty >/dev/null || die "install kitty first: Konsole may be the only terminal"
	done
	# What they leave unused stays for clean, where it can be read first: it may
	# be something in use, as Node.js is for Neovim.
	rehearse remove --no-autoremove "$@"
	sudo dnf remove -y --no-autoremove "$@"
}

clean() {
	rehearse autoremove
	sudo dnf autoremove -y
	sudo dnf clean packages
}

# protect has dnf itself refuse to remove what the system needs, whoever asks:
# lazymanager, a terminal. dnf adds what those packages require.
protect() {
	local names
	locked >/dev/null || die "could not find out what the system needs"
	# Protected kernels would stop dnf from replacing old ones in an update.
	names=$(roots | grep -vE '^(kernel|kmod|akmod)')
	printf '# Written by ohmycap: packages dnf must not remove.\n%s\n' "$names" | sudo tee "$protection" >/dev/null
	say "dnf now refuses to remove $(wc -l <<<"$names") packages, and what they require"
}

unprotect() { sudo rm -f "$protection"; }

case ${1:-} in
list | clean | protect | unprotect) "$1" ;;
remove) remove "${@:2}" ;;
*) die "usage: ${0##*/} list | clean | protect | unprotect | remove PACKAGE..." ;;
esac
