#!/bin/sh
# Installs netfuse on macOS or Linux, the easiest way the machine allows:
#
#   curl -fsSL https://raw.githubusercontent.com/GouthamSER/NetFuse/main/install.sh | sh
#
# It installs the release tarball (this edition has no apt/dnf/Homebrew repositories), and adds a
# `net-merge` command that points to `netfuse`, so old habits and scripts keep working.
# Then it starts the tray. NET_MERGE_NO_START=1 leaves the tray off.
#
# Uninstall, however it was installed:
#
#   curl -fsSL https://raw.githubusercontent.com/GouthamSER/NetFuse/main/install.sh | sh -s -- uninstall
set -eu

REPO=https://github.com/GouthamSER/NetFuse
BASE=https://pkg.net-merge.org
FPR=0168C7AB77721656904811AE904F61E7F4F1C2A1

say() { printf '\033[1;32m==>\033[0m %s\n' "$*"; }
die() { printf 'netfuse install: %s\n' "$*" >&2; exit 1; }
have() { command -v "$1" >/dev/null 2>&1; }
fetch() { # fetch URL: the body on stdout
    if have curl; then curl -fsSL "$1"; elif have wget; then wget -qO- "$1"; else die "needs curl or wget"; fi
}

if [ "$(id -u)" = 0 ]; then SUDO=
elif have sudo; then SUDO=sudo
elif have doas; then SUDO=doas
else die "run it as root, or install sudo"; fi

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

# ---- the release tarball, for any CPU netfuse is built for
tarball() {
    if [ "$(uname -s)" = Darwin ]; then
        name=macos-universal
    else
        case $(uname -m) in
            i?86) name=linux-i686 ;;
            armv8l) name=linux-armv7l ;;
            *) name=linux-$(uname -m) ;;
        esac
    fi
    say "Downloading netfuse ($name)"
    fetch "$REPO/releases/latest/download/netfuse-$name.tar.gz" | tar -xz -C "$tmp" netfuse ||
        die "no download for $name; see $REPO/releases"
    if [ "$(uname -s)" = Darwin ]; then
        $SUDO "$tmp/netfuse" install   # copies it to /usr/local/bin, lets the tray start without a password
    else
        $SUDO install -D -m 755 "$tmp/netfuse" /usr/local/bin/netfuse
        if have setcap; then
            $SUDO setcap cap_net_admin,cap_net_raw+ep /usr/local/bin/netfuse
        else
            say "setcap not found: install libcap, then run: sudo setcap cap_net_admin,cap_net_raw+ep /usr/local/bin/netfuse"
        fi
    fi
    $SUDO ln -sf netfuse /usr/local/bin/net-merge   # the old command name
}

# ---- Homebrew (as the user: brew refuses root)
homebrew() {
    say "Installing with Homebrew"
    brew install net-merge/tap/netfuse
    bin=$(brew --prefix)/bin/netfuse
    if [ "$(uname -s)" = Darwin ]; then
        $SUDO "$bin" install
    else
        $SUDO setcap cap_net_admin,cap_net_raw+ep "$(readlink -f "$bin")"
    fi
}

# ---- the system package manager, from the signed repositories
apt_install() {
    say "Installing with apt"
    fetch "$BASE/apt/key.gpg" > "$tmp/key.gpg"
    $SUDO install -D -m 644 "$tmp/key.gpg" /usr/share/keyrings/netfuse.gpg
    echo "deb [signed-by=/usr/share/keyrings/netfuse.gpg] $BASE/apt stable main" | $SUDO tee /etc/apt/sources.list.d/netfuse.list >/dev/null
    $SUDO apt-get update -qq
    $SUDO env DEBIAN_FRONTEND=noninteractive apt-get install -y -qq netfuse
}
rpm_install() { # rpm_install dnf|yum
    say "Installing with $1"
    fetch "$BASE/rpm/netfuse.repo" > "$tmp/netfuse.repo"
    $SUDO install -m 644 "$tmp/netfuse.repo" /etc/yum.repos.d/netfuse.repo
    $SUDO "$1" install -y netfuse
}
zypper_install() {
    say "Installing with zypper"
    $SUDO zypper --non-interactive lr netfuse >/dev/null 2>&1 || $SUDO zypper --non-interactive addrepo "$BASE/rpm/netfuse.repo"
    $SUDO zypper --non-interactive --gpg-auto-import-keys refresh netfuse
    $SUDO zypper --non-interactive install netfuse
}
apk_install() {
    say "Installing with apk"
    fetch "$BASE/apk/netfuse.rsa.pub" > "$tmp/netfuse.rsa.pub"
    $SUDO install -m 644 "$tmp/netfuse.rsa.pub" /etc/apk/keys/netfuse.rsa.pub
    grep -qx "$BASE/apk" /etc/apk/repositories || echo "$BASE/apk" | $SUDO tee -a /etc/apk/repositories >/dev/null
    $SUDO apk add netfuse
}
pacman_install() {
    say "Installing with pacman"
    # a fresh system may have no local pacman key yet, which signing ours needs
    $SUDO pacman-key --list-secret-keys 2>/dev/null | grep -q '^sec' || $SUDO pacman-key --init
    if ! $SUDO pacman-key --list-keys "$FPR" >/dev/null 2>&1; then
        fetch "$BASE/apt/key.asc" > "$tmp/key.asc"
        $SUDO pacman-key --add "$tmp/key.asc"
        $SUDO pacman-key --lsign-key "$FPR"
    fi
    grep -q '^\[netfuse\]' /etc/pacman.conf ||
        printf '\n[netfuse]\nSigLevel = Required\nServer = %s/arch/$arch\n' "$BASE" | $SUDO tee -a /etc/pacman.conf >/dev/null
    $SUDO pacman -Sy --needed --noconfirm netfuse
}

# ---- uninstall: stop it, then remove it the way it was installed, with the repository it came from
uninstall() {
    say "Stopping netfuse"
    if have netfuse; then
        netfuse quit >/dev/null 2>&1 || true           # the tray
        $SUDO netfuse off >/dev/null 2>&1 || true      # system-wide mode started from a terminal
        netfuse autostart off >/dev/null 2>&1 || true  # start at sign-in
        sleep 2
    fi
    if [ "$(uname -s)" = Darwin ]; then
        for exe in /opt/netfuse/bin/netfuse /usr/local/bin/netfuse; do
            [ -x "$exe" ] && { $SUDO "$exe" uninstall || true; break; }   # the root-owned copy and the sudoers rule
        done
        if have brew && brew list --formula netfuse >/dev/null 2>&1; then
            say "Removing with Homebrew"
            brew uninstall netfuse
            brew untap net-merge/tap >/dev/null 2>&1 || true
            brew untap rohit267/tap >/dev/null 2>&1 || true   # the old name of the tap
        fi
        $SUDO rm -rf /var/run/netfuse "/Library/Application Support/netfuse" "$HOME/Library/Logs/netfuse.log"
    else
        if have dpkg && dpkg -s netfuse >/dev/null 2>&1; then
            say "Removing with apt"
            $SUDO env DEBIAN_FRONTEND=noninteractive apt-get remove -y -qq netfuse
            $SUDO rm -f /etc/apt/sources.list.d/netfuse.list /usr/share/keyrings/netfuse.gpg
        elif have rpm && rpm -q netfuse >/dev/null 2>&1; then
            if have zypper; then
                say "Removing with zypper"
                $SUDO zypper --non-interactive remove netfuse
                $SUDO zypper --non-interactive removerepo netfuse >/dev/null 2>&1 || true
            else
                pm=dnf; have dnf || pm=yum
                say "Removing with $pm"
                $SUDO "$pm" remove -y netfuse
                $SUDO rm -f /etc/yum.repos.d/netfuse.repo
            fi
        elif have apk && apk info -e netfuse >/dev/null 2>&1; then
            say "Removing with apk"
            $SUDO apk del netfuse
            $SUDO sed -i "\#^$BASE/apk\$#d" /etc/apk/repositories
            $SUDO rm -f /etc/apk/keys/netfuse.rsa.pub
        elif have pacman && pacman -Q netfuse >/dev/null 2>&1; then
            say "Removing with pacman"
            $SUDO pacman -R --noconfirm netfuse
            $SUDO sed -i '/^\[netfuse\]$/,/^Server = .*netfuse/d' /etc/pacman.conf
            $SUDO pacman-key --delete "$FPR" >/dev/null 2>&1 || true
        fi
        if have brew && brew list --formula netfuse >/dev/null 2>&1; then
            say "Removing with Homebrew"
            brew uninstall netfuse
            brew untap net-merge/tap >/dev/null 2>&1 || true
            brew untap rohit267/tap >/dev/null 2>&1 || true   # the old name of the tap
        fi
        $SUDO rm -f /usr/local/bin/netfuse /usr/local/bin/net-merge   # the tarball and the old-name link
        rm -rf "${XDG_CACHE_HOME:-$HOME/.cache}/netfuse"
    fi
    hash -r 2>/dev/null || true
    have netfuse && die "a netfuse is still at $(command -v netfuse); remove it by hand"
    say "netfuse is uninstalled. Your network settings are back to normal."
}

case ${1:-} in
    uninstall|--uninstall) uninstall; exit 0 ;;
    '') ;;
    *) die "unknown option $1 (use: uninstall)" ;;
esac

# ---- pick the way: the release tarball. The package repositories at pkg.net-merge.org belong to the
# original net-merge and carry its package, not this edition.
if [ "$(uname -s)" = Darwin ]; then
    # a running tray holds the old binary: stop it before replacing it
    pgrep -qf 'netfuse tray' && { netfuse quit 2>/dev/null || true; sleep 2; }
    $SUDO mkdir -p /usr/local/bin   # where `netfuse install` puts its root-owned copy
    tarball
elif [ "$(uname -s)" = Linux ]; then
    if [ -f /etc/NIXOS ]; then
        die "on NixOS use the module instead: $REPO#nixos"
    fi
    tarball
else
    die "this script is for macOS and Linux; on Windows run in PowerShell: irm https://raw.githubusercontent.com/GouthamSER/NetFuse/main/install.ps1 | iex"
fi

have netfuse || PATH=$PATH:/usr/local/bin
say "Installed $(netfuse version)"

# ---- start the tray: on a Mac, or on a Linux desktop session that isn't root's
if [ "${NET_MERGE_NO_START:-}" = 1 ]; then
    say "Start it with: netfuse tray"
elif [ "$(uname -s)" = Darwin ] || { [ -n "${DISPLAY:-}${WAYLAND_DISPLAY:-}" ] && [ "$(id -u)" != 0 ]; }; then
    nohup netfuse tray >/dev/null 2>&1 &
    say "Started: look for the netfuse icon in the menu bar or tray. To start it at sign-in: netfuse autostart on"
else
    say "Start it with: netfuse tray (from your desktop session), or netfuse run (any terminal, as root)"
fi
