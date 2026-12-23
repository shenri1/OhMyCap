# Written by ohmycap, Dotfiles page. Your own settings go in config.fish.

type -q nvim; and set -gx EDITOR nvim
set -gx GOPATH $HOME/go
set -gx PNPM_HOME $HOME/.local/share/pnpm
fish_add_path -g $PNPM_HOME/bin $HOME/go/bin $HOME/.cargo/bin $HOME/.opencode/bin $HOME/.local/bin

# Format man pages
if type -q bat
    set -gx MANROFFOPT -c
    set -gx MANPAGER "sh -c 'col -bx | bat -l man -p'"
end

status is-interactive; or return

set -g CDPATH . $HOME
set -g fish_key_bindings fish_vi_key_bindings

if type -q starship
    # Where the zsh setup of these dotfiles kept it.
    if not set -q STARSHIP_CONFIG; and not test -f $HOME/.config/starship.toml; and test -f $HOME/.config/starship/starship.toml
        set -gx STARSHIP_CONFIG $HOME/.config/starship/starship.toml
    end
    starship init fish | source
end

function backup -d 'Copy a file to file.bak'
    if test -n "$argv[1]"
        cp $argv[1] $argv[1].bak
    else
        echo 'Usage: backup <filename>'
    end
end

function copy -d 'cp that copies a folder without -r'
    if test (count $argv) -eq 2; and test -d $argv[1]
        command cp -r (string trim -r -c / -- $argv[1]) $argv[2]
    else
        command cp $argv
    end
end

function mkcd -d 'Make a folder and enter it'
    mkdir -p $argv[1]; and cd $argv[1]
end

function extract -d 'Extract an archive'
    set -l file $argv[1]
    if not test -f "$file"
        echo "'$file' is not a valid file"
        return 1
    end
    switch $file
        case '*.tar.bz2' '*.tbz2'
            tar xjf $file
        case '*.tar.gz' '*.tgz'
            tar xzf $file
        case '*.bz2'
            bunzip2 $file
        case '*.rar'
            unrar x $file
        case '*.gz'
            gunzip $file
        case '*.tar'
            tar xvf $file
        case '*.zip'
            unzip $file
        case '*.Z'
            uncompress $file
        case '*.7z'
            7z x $file
        case '*'
            echo "'$file' cannot be extracted"
            return 1
    end
end

# ls replacements
if type -q eza
    alias ls 'eza -al --color=always --group-directories-first --icons=always'
    alias la 'eza -a --color=always --group-directories-first --icons=always'
    alias ll 'eza -l --color=always --group-directories-first --icons=always'
    alias lt 'eza -aT --color=always --group-directories-first --icons=always'
end
if type -q dust
    alias du dust
end

# Navigation
alias .. 'cd ..'
alias ... 'cd ../..'
alias .... 'cd ../../..'
alias ..... 'cd ../../../..'
alias ...... 'cd ../../../../..'

# System helpers
alias tarnow 'tar -acf'
alias untar 'tar -zxvf'
function wget
    command wget -c $argv
end
alias psmem 'ps auxf | sort -nr -k 4'
alias psmem10 'ps auxf | sort -nr -k 4 | head -10'

# Fedora helpers
alias update 'sudo dnf update -y'
alias mirror 'dnf repolist -v'
alias cleanup 'sudo dnf autoremove'

# Shortcuts
alias please sudo
alias jctl 'journalctl -p 3 -xb'
alias ff fastfetch
alias uf uwufetch
alias q exit
alias h history
alias cls clear

# Git shortcuts
alias gs 'git status'
alias ga 'git add'
alias gc 'git commit -m'
alias gcl 'git clone'
alias gl 'git log --oneline'
alias gd 'git diff'
alias gpush 'git push'
alias gpull 'git pull'

# System control
alias wifi nmtui
alias install 'sudo dnf install -y'
alias search 'dnf search'
alias lsearch 'dnf list installed | grep -i'
alias remove 'sudo dnf remove -y'
