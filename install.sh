#!/bin/sh
# Install whichport on Linux or macOS.
#
#   curl -fsSL https://raw.githubusercontent.com/bograh/whichport/main/install.sh | sh
#
# Environment overrides:
#   WHICHPORT_VERSION  release tag to install, e.g. v0.2.0 (default: latest)
#   INSTALL_DIR        where to put the binary (default: /usr/local/bin if
#                      writable, otherwise ~/.local/bin)
set -eu

REPO="bograh/whichport"
BIN="whichport"

info() { printf '\033[1;35m==>\033[0m %s\n' "$*"; }
fail() { printf '\033[1;31merror:\033[0m %s\n' "$*" >&2; exit 1; }

need() { command -v "$1" >/dev/null 2>&1 || fail "'$1' is required but not installed"; }

download() { # url dest
	if command -v curl >/dev/null 2>&1; then
		curl -fsSL "$1" -o "$2"
	elif command -v wget >/dev/null 2>&1; then
		wget -qO "$2" "$1"
	else
		fail "curl or wget is required"
	fi
}

os=$(uname -s | tr '[:upper:]' '[:lower:]')
case "$os" in
	linux | darwin) ;;
	mingw* | msys* | cygwin*) fail "on Windows use: irm https://raw.githubusercontent.com/$REPO/main/install.ps1 | iex" ;;
	*) fail "unsupported OS: $os" ;;
esac

arch=$(uname -m)
case "$arch" in
	x86_64 | amd64) arch=amd64 ;;
	aarch64 | arm64) arch=arm64 ;;
	*) fail "unsupported architecture: $arch" ;;
esac

need tar
asset="${BIN}_${os}_${arch}.tar.gz"
version="${WHICHPORT_VERSION:-latest}"
if [ "$version" = "latest" ]; then
	base="https://github.com/$REPO/releases/latest/download"
else
	base="https://github.com/$REPO/releases/download/$version"
fi

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT INT TERM

info "Downloading $asset ($version)"
download "$base/$asset" "$tmp/$asset" || fail "could not download $base/$asset"

if download "$base/checksums.txt" "$tmp/checksums.txt" 2>/dev/null; then
	expected=$(grep " $asset\$" "$tmp/checksums.txt" | awk '{print $1}')
	if command -v sha256sum >/dev/null 2>&1; then
		actual=$(sha256sum "$tmp/$asset" | awk '{print $1}')
	elif command -v shasum >/dev/null 2>&1; then
		actual=$(shasum -a 256 "$tmp/$asset" | awk '{print $1}')
	else
		actual=""
	fi
	if [ -n "$expected" ] && [ -n "$actual" ]; then
		[ "$expected" = "$actual" ] || fail "checksum mismatch for $asset"
		info "Checksum verified"
	fi
fi

tar -xzf "$tmp/$asset" -C "$tmp"
[ -f "$tmp/$BIN" ] || fail "archive did not contain $BIN"

if [ -n "${INSTALL_DIR:-}" ]; then
	dir="$INSTALL_DIR"
elif [ -w /usr/local/bin ]; then
	dir=/usr/local/bin
else
	dir="$HOME/.local/bin"
fi
mkdir -p "$dir"

if [ -w "$dir" ]; then
	install -m 0755 "$tmp/$BIN" "$dir/$BIN"
else
	info "Installing to $dir requires sudo"
	sudo install -m 0755 "$tmp/$BIN" "$dir/$BIN"
fi

info "Installed $("$dir/$BIN" -version) to $dir/$BIN"

case ":$PATH:" in
	*":$dir:"*) ;;
	*) printf '\n%s is not on your PATH. Add this to your shell profile:\n  export PATH="%s:$PATH"\n' "$dir" "$dir" ;;
esac

printf '\nRun \033[1mwhichport\033[0m to explore ports (use sudo to see processes owned by other users).\n'
