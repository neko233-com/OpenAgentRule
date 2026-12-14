#!/usr/bin/env sh
set -eu

VERSION="${OAR_VERSION:-latest}"
REPO="neko233-com/OpenAgentRule"
DEFAULT_INSTALL_DIR="${HOME}/.local/bin"
INSTALL_DIR="${OAR_INSTALL_DIR:-$DEFAULT_INSTALL_DIR}"
PERSIST_PATH=1
if [ -n "${OAR_INSTALL_DIR:-}" ]; then PERSIST_PATH=0; fi
if [ "${OAR_NO_PATH_UPDATE:-0}" = "1" ]; then PERSIST_PATH=0; fi
GITHUB_PREFIX="${OAR_GITHUB_PREFIX:-}"
RELEASE_BASE_URL="${OAR_RELEASE_BASE_URL:-}"
ARCHIVE_FILE="${OAR_ARCHIVE_FILE:-}"
CHECKSUMS_FILE="${OAR_CHECKSUMS_FILE:-}"

case "$VERSION" in
  latest|v[0-9]*.[0-9]*.[0-9]*) ;;
  *) echo "Invalid version: $VERSION (expected latest or v0.4.0)" >&2; exit 1 ;;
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

download() {
  url="$1"
  destination="$2"
  if command -v curl >/dev/null 2>&1; then
    curl -fsSL --retry 1 --connect-timeout 8 --max-time 300 "$url" -o "$destination"
  elif command -v wget >/dev/null 2>&1; then
    wget -q -O "$destination" --timeout=300 --tries=2 "$url"
  else
    echo "curl or wget is required" >&2
    exit 1
  fi
}

api_url="https://api.github.com/repos/$REPO/releases/latest"
if [ "$VERSION" = "latest" ]; then
  if [ -n "$RELEASE_BASE_URL" ]; then
    VERSION="$(basename "${RELEASE_BASE_URL%/}")"
  else
    echo "Resolving the latest release..."
    latest_tmp="$(mktemp "${TMPDIR:-/tmp}/oar-latest.XXXXXX")"
    if ! download "$api_url" "$latest_tmp"; then
      for prefix in ${OAR_UPDATE_MIRRORS:-"https://ghfast.top/ https://ghproxy.net/ https://gh-proxy.com/"}; do
        echo "GitHub API unavailable; trying $prefix" >&2
        if download "${prefix}${api_url}" "$latest_tmp"; then break; fi
      done
    fi
    VERSION="$(sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' "$latest_tmp" | head -n 1)"
    rm -f "$latest_tmp"
    if [ -z "$VERSION" ]; then
      echo "Could not resolve the latest version; set OAR_VERSION=vX.Y.Z" >&2
      exit 1
    fi
  fi
fi
case "$VERSION" in
  v[0-9]*.[0-9]*.[0-9]*) ;;
  *) echo "Resolved invalid version: $VERSION" >&2; exit 1 ;;
esac

asset="oar_${VERSION}_${os}_${arch}.tar.gz"
direct_base="https://github.com/$REPO/releases/download/$VERSION"
bases=""
if [ -n "$RELEASE_BASE_URL" ]; then
  case "$RELEASE_BASE_URL" in
    http://*|https://*) ;;
    *) echo "OAR_RELEASE_BASE_URL must be an http(s) URL" >&2; exit 1 ;;
  esac
  bases="${RELEASE_BASE_URL%/}"
elif [ -n "$GITHUB_PREFIX" ]; then
  case "$GITHUB_PREFIX" in
    http://*|https://*) ;;
    *) echo "OAR_GITHUB_PREFIX must be an http(s) URL prefix" >&2; exit 1 ;;
  esac
  bases="${GITHUB_PREFIX%/}/$direct_base"
else
  bases="$direct_base"
  for prefix in ${OAR_UPDATE_MIRRORS:-"https://ghfast.top/ https://ghproxy.net/ https://gh-proxy.com/"}; do
    bases="$bases ${prefix%/}/$direct_base"
  done
fi

tmp="$(mktemp -d "${TMPDIR:-/tmp}/oar-install.XXXXXX")"
trap 'rm -rf "$tmp"' EXIT HUP INT TERM
archive="$tmp/$asset"
checksums="$tmp/checksums.txt"

download_release_file() {
  filename="$1"
  destination="$2"
  if [ "$filename" = "$asset" ] && [ -n "$ARCHIVE_FILE" ]; then
    cp "$ARCHIVE_FILE" "$destination"
    return 0
  fi
  if [ "$filename" = "checksums.txt" ] && [ -n "$CHECKSUMS_FILE" ]; then
    cp "$CHECKSUMS_FILE" "$destination"
    return 0
  fi
  last_error=""
  for base in $bases; do
    echo "Downloading $base/$filename"
    if download "$base/$filename" "$destination"; then return 0; fi
    last_error="$base/$filename"
  done
  echo "Download failed: ${last_error:-$filename}" >&2
  return 1
}

download_release_file "$asset" "$archive"
download_release_file checksums.txt "$checksums"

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
  *)
    echo "Add $INSTALL_DIR to PATH if needed: export PATH=\"$INSTALL_DIR:\$PATH\""
    if [ "$PERSIST_PATH" = "1" ]; then
      shell_name="$(basename "${SHELL:-/bin/sh}")"
      case "$shell_name" in
        zsh) profile="${HOME}/.zshrc" ;;
        fish) profile="${HOME}/.config/fish/config.fish" ;;
        bash)
          if [ -f "${HOME}/.bashrc" ]; then profile="${HOME}/.bashrc"; else profile="${HOME}/.bash_profile"; fi
          ;;
        *) profile="${HOME}/.profile" ;;
      esac
      mkdir -p "$(dirname "$profile")"
      if ! grep -F "# oar: PATH" "$profile" >/dev/null 2>&1; then
        {
          echo ""
          echo "# oar: PATH for the global per-user binary"
          if [ "$shell_name" = "fish" ]; then
            echo "fish_add_path \"$INSTALL_DIR\""
          else
            echo "export PATH=\"$INSTALL_DIR:\$PATH\""
          fi
        } >> "$profile"
        echo "Added $INSTALL_DIR to PATH in $profile; open a new shell or source it."
      fi
    fi
    ;;
esac
