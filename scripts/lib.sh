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

# preview_font DIR FAMILY: shows the font in a kitty window of its own. The fonts
# in DIR are seen by that window only: nothing is installed.
preview_font() {
	local conf=$1/../preview.conf demo=$1/../demo
	if ! command -v kitty >/dev/null || [[ -z ${WAYLAND_DISPLAY:-}${DISPLAY:-} ]]; then
		warn "no preview: it needs kitty and a desktop session. See https://www.nerdfonts.com/font-downloads"
		return
	fi
	cat >"$conf" <<-CONF
		<?xml version="1.0"?>
		<!DOCTYPE fontconfig SYSTEM "urn:fontconfig:fonts.dtd">
		<fontconfig>
		  <cachedir>$1/../cache</cachedir>
		  <dir>$1</dir>
		  <include ignore_missing="yes">/etc/fonts/fonts.conf</include>
		</fontconfig>
	CONF
	{
		printf '\n  \e[1m%s\e[0m\n\n' "$2"
		cat <<-'DEMO'
			  ABCDEFGHIJKLMNOPQRSTUVWXYZ
			  abcdefghijklmnopqrstuvwxyz
			  0123456789  ação coração você àéîõü ñ ß €
			  Easy to mix up:  0O  1lI|  5S  8B  `' "  ,.  ;:
			  Ligatures:  -> => != == === <= >= && || :: |> www

			  func main() {
			      for i := 0; i <= 10; i++ { fmt.Println("Olá, mundo!", i) }
			  }

		DEMO
		printf '  \e[1mBold\e[0m   \e[3mItalic\e[0m   \e[1;3mBold italic\e[0m\n\n'
		printf '  Icons:  \uf30a  \uf17c  \ue0a0  \uf07b  \uf15b  \ue7a8  \ue606  \ue627  \uf121  \uf013\n\n'
		printf '  Press any key to close.'
	} >"$demo"
	say "Showing $2 in another window. Close it to go on."
	# shellcheck disable=SC2016
	FONTCONFIG_FILE=$conf kitty --config NONE --title "$2" -o "font_family=$2" -o font_size=16 \
		-o remember_window_size=no -o initial_window_width=78c -o initial_window_height=22c \
		-o confirm_os_window_close=0 -o update_check_interval=0 \
		bash -c 'cat "$1"; read -rsn1' _ "$demo" || warn "kitty could not show the preview"
}

# offer_font FROM FAMILY TO: shows the font, and installs it if the answer is yes.
offer_font() {
	preview_font "$1" "$2"
	if ! ask "Install $2?"; then
		say "Nothing was installed"
		return
	fi
	mkdir -p "$3"
	cp -r "$1/." "$3"
	fc-cache -f "$3"
}

# install_nerd_font ARCHIVE FAMILY: downloads, checks and offers a font of Nerd Fonts.
install_nerd_font() {
	local tag file=$1.tar.xz dir=$HOME/.local/share/fonts/$1Nerd
	local releases=https://github.com/ryanoasis/nerd-fonts/releases
	tag=$(curl -fsSLI -o /dev/null -w '%{url_effective}' "$releases/latest") || die "could not find the latest release"
	tag=${tag##*/}
	tmp=$(mktemp -d)
	trap 'rm -rf "$tmp"' EXIT
	fetch "$releases/download/$tag/$file" "$tmp/$file"
	fetch "$releases/download/$tag/SHA-256.txt" "$tmp/SHA-256.txt"
	grep -F "  $file" "$tmp/SHA-256.txt" >"$tmp/sum" || die "$file is not in SHA-256.txt"
	(cd "$tmp" && sha256sum -c sum) || die "checksum mismatch for $file"
	mkdir "$tmp/font"
	tar -xJf "$tmp/$file" -C "$tmp/font"
	offer_font "$tmp/font" "$2" "$dir"
}

# remove_nerd_font ARCHIVE FAMILY
remove_nerd_font() {
	local dir=$HOME/.local/share/fonts/$1Nerd
	[[ -d $dir ]] || die "the font was not installed by ohmycap (see: fc-list '$2' file); remove it the way you installed it"
	rm -rf "$dir"
	fc-cache -f
}

# main ACTION: every script ends with it.
main() {
	case ${1:-} in
	install | remove | status) "$1" ;;
	*) die "usage: ${0##*/} install|remove|status" ;;
	esac
}
