#!/bin/sh
# goweeb installer: fetches a release, verifies it against the published
# checksums, and installs both binaries locally.
#
# Usage:
#   curl -fsSL https://raw.githubusercontent.com/EliasLd/goweeb/main/install.sh | sh
#
# Environment:
#   GOWEEB_VERSION  release tag to install, with or without the leading v
#                   (default: the latest published release)
#   INSTALL_DIR     where to place the binaries (default: ~/.local/bin)

set -eu

repo="EliasLd/goweeb"
release_page="https://github.com/${repo}/releases/latest"

die() {
    printf 'install.sh: %s\n' "$1" >&2
    exit 1
}

# Hash of the given file, whichever sha256 tool the platform ships.
hash_of() {
    if command -v sha256sum >/dev/null 2>&1; then
        sha256sum "$1" | cut -d ' ' -f1
    elif command -v shasum >/dev/null 2>&1; then
        shasum -a 256 "$1" | cut -d ' ' -f1
    elif command -v openssl >/dev/null 2>&1; then
        openssl dgst -sha256 -r "$1" | cut -d ' ' -f1
    else
        die "no sha256 tool found (need sha256sum, shasum or openssl)"
    fi
}

# Refuses to install the given archive unless its hash matches the
# one the release's checksum file carries for it.
verify() {
    name=$1
    expected=$(grep -F -- "$name" "$sums" | head -n 1 | cut -d ' ' -f1)
    [ -n "$expected" ] \
        || die "the checksum file carries no entry for ${name}"
    got=$(hash_of "${tmp}/${name}")
    [ "$got" = "$expected" ] \
        || die "the checksum of ${name} does not match (got ${got}, expected ${expected}); refusing to install"
}

# Installs the single binary member of the given archive under the
# given target name. Pre-rename releases pack the CLI as "goweeb",
# later ones as "goweeb-cli": the candidate list covers both.
install_from() {
    archive=$1
    target=$2
    shift 2

    found=""
    for candidate in "$@"; do
        if tar -tzf "${tmp}/${archive}" 2>/dev/null | grep -Fxq -- "$candidate"; then
            found=$candidate
            break
        fi
    done
    [ -n "$found" ] \
        || die "the archive ${archive} carries none of: $* (or it is unreadable)"

    tar -xzf "${tmp}/${archive}" -C "$tmp" "$found"
    install -m 755 "${tmp}/${found}" "${INSTALL_DIR}/${target}"
}

command -v curl >/dev/null 2>&1 || die "curl is required"
command -v tar >/dev/null 2>&1 || die "tar is required"

if [ -z "${INSTALL_DIR:-}" ]; then
    [ -n "${HOME:-}" ] \
        || die "HOME is unset and INSTALL_DIR is empty: set INSTALL_DIR"
    INSTALL_DIR="${HOME}/.local/bin"
fi

case "$(uname -s)" in
    MINGW*|MSYS*|CYGWIN*|Windows_NT)
        die "this script targets Linux and macOS; on Windows use the zip archives from ${release_page}"
        ;;
    Linux)
        os=linux
        archive_os=linux
        ;;
    Darwin)
        os=darwin
        archive_os=macos
        ;;
    *)
        die "unsupported platform: $(uname -s); see ${release_page}"
        ;;
esac

case "$(uname -m)" in
    x86_64|amd64)
        arch=amd64
        ;;
    aarch64|arm64)
        arch=arm64
        ;;
    *)
        die "unsupported architecture: $(uname -m); see ${release_page}"
        ;;
esac

if [ "$os" = "linux" ] && [ "$arch" = "arm64" ]; then
    die "no goweeb archives are published for linux/arm64 yet; see ${release_page}"
fi

if [ -n "${GOWEEB_VERSION:-}" ]; then
    tag=${GOWEEB_VERSION}
    case $tag in
        v*) ;;
        *) tag="v${tag}" ;;
    esac
else
    latest=$(curl -fsSL -H 'Accept: application/vnd.github+json' \
        "https://api.github.com/repos/${repo}/releases/latest") \
        || die "could not reach the GitHub API; set GOWEEB_VERSION to pin a release"
    tag=$(printf '%s\n' "$latest" \
        | sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p')
    [ -n "$tag" ] \
        || die "could not read the latest release tag (rate limit?); set GOWEEB_VERSION to pin a release"
fi

tmp=$(mktemp -d) || die "could not create a temporary directory"
trap 'rm -rf "$tmp"' EXIT INT TERM

base="https://github.com/${repo}/releases/download/${tag}"
cli_archive="goweeb-${tag}-${archive_os}-${arch}.tar.gz"
tui_archive="goweeb-tui-${tag}-${archive_os}-${arch}.tar.gz"

printf 'Installing goweeb %s (%s/%s) into %s\n' "$tag" "$os" "$arch" "$INSTALL_DIR"

for file in "$cli_archive" "$tui_archive"; do
    printf 'Downloading %s\n' "$file"
    curl -fsSL "${base}/${file}" -o "${tmp}/${file}" \
        || die "could not download ${file}; is ${tag} published for ${os}/${arch}?"
done

sums="${tmp}/SHA256SUMS.txt"
if curl -fsSL "${base}/SHA256SUMS.txt" -o "$sums" 2>/dev/null; then
    verify "$cli_archive"
    verify "$tui_archive"
else
    printf 'note: %s publishes no checksum file; skipping verification\n' "$tag"
fi

mkdir -p "$INSTALL_DIR" || die "could not create ${INSTALL_DIR}"

install_from "$cli_archive" "goweeb-cli" "goweeb-cli" "goweeb"
install_from "$tui_archive" "goweeb" "goweeb"

case ":${PATH}:" in
    *":${INSTALL_DIR}:"*) ;;
    *)
        printf 'note: %s is not in your PATH; add it to your shell profile\n' "$INSTALL_DIR"
        ;;
esac

printf '\nInstalled %s:\n' "$tag"
printf '  %s/goweeb      (TUI)\n' "$INSTALL_DIR"
printf '  %s/goweeb-cli  (CLI)\n' "$INSTALL_DIR"
printf 'Re-run this script to update in place.\n'
