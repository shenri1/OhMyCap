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

# run_reviewed FILE [ARG...]: runs someone else's script, after offering it for
# reading.
run_reviewed() {
	local file=$1
	shift
	if ask "Read it first?"; then "${PAGER:-less}" "$file"; fi
	ask "Run it?" || return 1
	bash "$file" "$@"
}

# run_remote URL [ARG...]: the same for an installer to download.
run_remote() {
	local url=$1 file code=0
	shift
	file=$(mktemp)
	fetch "$url" "$file"
	say "Downloaded $url"
	run_reviewed "$file" "$@" || code=$?
	rm -f "$file"
	return "$code"
}

# fetch_repo OWNER/NAME DIR: the files of a GitHub repository, as they are now.
fetch_repo() {
	mkdir -p "$2"
	fetch "https://github.com/$1/archive/HEAD.tar.gz" "$2.tar.gz"
	tar -xzf "$2.tar.gz" -C "$2" --strip-components=1
}

# Where the icon themes that aren't packages go.
icons=$HOME/.local/share/icons

# has_icons THEME: for this user or for everyone?
has_icons() { [[ -d $icons/$1 || -d $HOME/.icons/$1 || -d /usr/share/icons/$1 ]]; }

# remove_icons THEME FOLDER...: deletes the folders, if the theme is in $icons.
remove_icons() {
	[[ -d $icons/$1 ]] || die "$1 is not in $icons; remove it the way you installed it"
	rm -rf "${@:2}"
}

# main ACTION: every script ends with it.
main() {
	case ${1:-} in
	install | remove | status) "$1" ;;
	*) die "usage: ${0##*/} install|remove|status" ;;
	esac
}
