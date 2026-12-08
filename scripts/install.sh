#!/usr/bin/env sh
set -eu

VERSION="${OAR_VERSION:-v0.4.0}"
REPO="neko233-com/OpenAgentRule"
INSTALL_DIR="${OAR_INSTALL_DIR:-$HOME/.local/bin}"
GITHUB_PREFIX="${OAR_GITHUB_PREFIX:-}"
RELEASE_BASE_URL="${OAR_RELEASE_BASE_URL:-}"
ARCHIVE_FILE="${OAR_ARCHIVE_FILE:-}"
CHECKSUMS_FILE="${OAR_CHECKSUMS_FILE:-}"

case "$VERSION" in
  v[0-9]*.[0-9]*.[0-9]*) ;;
  *) echo "Invalid version: $VERSION (expected v0.4.0)" >&2; exit 1 ;;
esac
case "${VERSION#v}" in
  *[!0-9A-Za-z.\-]*) echo "Invalid version: $VERSION" >&2; exit 1 ;;
esac

os="$(uname -s | tr '[:upper:]' '[:lower:]')"
case "$os" in
  linux) os=linux ;;
  darwin) os=darwin ;;
  *) echo "Unsupported OS: $os; use the Windows archive" >&2; exit 1 ;;
esac
arch="$(uname -m)"
case "$arch" in
  x86_64|amd64) arch=amd64 ;;
  arm64|aarch64) arch=arm64 ;;
  *) echo "Unsupported architecture: $arch" >&2; exit 1 ;;
esac

asset="oar_${VERSION}_${os}_${arch}.tar.gz"
base_url="https://github.com/$REPO/releases/download/$VERSION"
if [ -n "$RELEASE_BASE_URL" ]; then
  case "$RELEASE_BASE_URL" in
    http://*|https://*) ;;
    *) echo "OAR_RELEASE_BASE_URL must be an http(s) URL" >&2; exit 1 ;;
  esac
  base_url="${RELEASE_BASE_URL%/}"
elif [ -n "$GITHUB_PREFIX" ]; then
  case "$GITHUB_PREFIX" in
    http://*|https://*) ;;
    *) echo "OAR_GITHUB_PREFIX must be an http(s) URL prefix" >&2; exit 1 ;;
  esac
  base_url="${GITHUB_PREFIX%/}/$base_url"
fi

download() {
  url="$1"
  destination="$2"
  echo "Downloading $url"
  if command -v curl >/dev/null 2>&1; then
    curl -fL --retry 2 --connect-timeout 15 --max-time 180 "$url" -o "$destination"
  elif command -v wget >/dev/null 2>&1; then
    wget -O "$destination" --timeout=180 --tries=3 "$url"
  else
    echo "curl or wget is required" >&2
    exit 1
  fi
}

tmp="$(mktemp -d "${TMPDIR:-/tmp}/oar-install.XXXXXX")"
trap 'rm -rf "$tmp"' EXIT HUP INT TERM
archive="$tmp/$asset"
checksums="$tmp/checksums.txt"
if [ -n "$ARCHIVE_FILE" ]; then
  cp "$ARCHIVE_FILE" "$archive"
else
  download "$base_url/$asset" "$archive"
fi
if [ -n "$CHECKSUMS_FILE" ]; then
  cp "$CHECKSUMS_FILE" "$checksums"
else
  download "$base_url/checksums.txt" "$checksums"
fi

expected="$(awk -v asset="$asset" '{ name=$2; sub(/^\*/, "", name); if (name == asset) { print $1; exit } }' "$checksums")"
if [ -z "$expected" ]; then
  echo "No SHA-256 entry for $asset" >&2
  exit 1
fi
if command -v sha256sum >/dev/null 2>&1; then
  actual="$(sha256sum "$archive" | awk '{print $1}')"
elif command -v shasum >/dev/null 2>&1; then
  actual="$(shasum -a 256 "$archive" | awk '{print $1}')"
else
  echo "sha256sum or shasum is required to verify the download" >&2
  exit 1
fi
if [ "$actual" != "$expected" ]; then
  echo "SHA-256 verification failed for $asset" >&2
  echo "Expected $expected" >&2
  echo "Actual   $actual" >&2
  echo "Do not execute this archive until the source is trusted." >&2
  exit 1
fi
echo "SHA-256 verified: $actual"

tar -xzf "$archive" -C "$tmp"
binary="$(find "$tmp" -type f -name oar | head -n 1)"
if [ -z "$binary" ]; then
  echo "Release archive does not contain oar" >&2
  exit 1
fi
mkdir -p "$INSTALL_DIR"
install -m 0755 "$binary" "$INSTALL_DIR/oar"
"$INSTALL_DIR/oar" --version
echo "Installed oar to $INSTALL_DIR/oar"
case ":$PATH:" in
  *":$INSTALL_DIR:"*) ;;
  *) echo "Add $INSTALL_DIR to PATH if needed: export PATH=\"$INSTALL_DIR:\$PATH\"" ;;
esac

