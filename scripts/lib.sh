# shellcheck shell=bash
# What the scripts share. Sourced, not run.

say() { printf '\n==> %s\n' "$*"; }

warn() { printf 'warning: %s\n' "$*" >&2; }

die() {
	printf 'error: %s\n' "$*" >&2
	exit 1
}

ask() {
	local answer
	read -rp "$1 [y/N] " answer
	[[ $answer == [yY]* ]]
}

# has PACKAGE...: are all of them installed?
has() { rpm -q "$@" &>/dev/null || return 1; }

# fetch URL FILE
fetch() { curl -fsSL --proto '=https' --tlsv1.2 -o "$2" "$1" || die "download failed: $1"; }

# run_remote URL [ARG...]: runs someone else's installer, after offering it for
# reading.
run_remote() {
	local url=$1 file code=0
	shift
	file=$(mktemp)
	fetch "$url" "$file"
	say "Downloaded $url"
	if ask "Read it first?"; then "${PAGER:-less}" "$file"; fi
	if ask "Run it?"; then bash "$file" "$@" || code=$?; else code=1; fi
	rm -f "$file"
	return "$code"
}

# main ACTION: every script ends with it.
main() {
	case ${1:-} in
	install | remove | status) "$1" ;;
	*) die "usage: ${0##*/} install|remove|status" ;;
	esac
}
