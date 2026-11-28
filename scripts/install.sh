#!/bin/sh
# Drenyra Engram installer for Linux and macOS.
#
#   curl -fsSL https://raw.githubusercontent.com/arkelythex/drenyra-engram/main/scripts/install.sh | sh
#
# Downloads a release archive over HTTPS, verifies its SHA-256 against the
# release's checksums.txt, verifies its signed SLSA provenance with the gh CLI
# when available, and installs the drenyra-engram binary. It fails closed: a
# missing checksum entry, a checksum mismatch, a failed provenance check, a
# failed download, or an invalid version installs nothing. Windows: use the .zip from the releases
# page (docs/INSTALLATION.md).
#
# Environment:
#   DRENYRA_ENGRAM_VERSION       release to install, e.g. 0.9.0 (default: latest)
#   DRENYRA_ENGRAM_INSTALL_DIR   target directory (default: $HOME/.local/bin)
#   DRENYRA_ENGRAM_RELEASE_BASE  releases URL (default: the GitHub releases page)
#   DRENYRA_ENGRAM_VERIFY_PROVENANCE
#                                auto (default): verify the signed provenance when
#                                an authenticated gh CLI is available; required:
#                                gh must verify it; off: skip
#   DRENYRA_ENGRAM_GH            gh CLI to use (default: gh on PATH)
set -eu

releases="${DRENYRA_ENGRAM_RELEASE_BASE:-https://github.com/arkelythex/drenyra-engram/releases}"
install_dir="${DRENYRA_ENGRAM_INSTALL_DIR:-${HOME:?HOME is not set}/.local/bin}"
version="${DRENYRA_ENGRAM_VERSION:-}"
provenance="${DRENYRA_ENGRAM_VERIFY_PROVENANCE:-auto}"
gh_cli="${DRENYRA_ENGRAM_GH:-gh}"
repo="arkelythex/drenyra-engram"
signer_workflow="$repo/.github/workflows/release.yml"

say() { printf 'drenyra-engram install: %s\n' "$*" >&2; }
die() {
	say "error: $*"
	exit 1
}
need() { command -v "$1" >/dev/null 2>&1 || die "missing required command: $1"; }
# HTTPS only, TLS 1.2+, fail on HTTP errors, follow redirects.
fetch() { curl --proto '=https' --tlsv1.2 -fsSL "$@"; }

case "$provenance" in
auto | required | off) ;;
*) die "DRENYRA_ENGRAM_VERIFY_PROVENANCE must be auto, required, or off, got '$provenance'" ;;
esac

need curl
need tar
need uname
need mktemp

case "$(uname -s)" in
Linux) os=linux ;;
Darwin) os=darwin ;;
*) die "unsupported OS: $(uname -s) (Windows: use the .zip from the releases page)" ;;
esac
case "$(uname -m)" in
x86_64 | amd64) arch=amd64 ;;
aarch64 | arm64) arch=arm64 ;;
*) die "unsupported architecture: $(uname -m)" ;;
esac

if command -v sha256sum >/dev/null 2>&1; then
	sha256() { sha256sum "$1" | cut -d ' ' -f 1; }
elif command -v shasum >/dev/null 2>&1; then
	sha256() { shasum -a 256 "$1" | cut -d ' ' -f 1; }
else
	die "missing required command: sha256sum or shasum"
fi

if [ -n "$version" ]; then
	version="${version#v}"
	case "$version" in
	'' | *[!0-9A-Za-z.+-]*) die "invalid version: '${DRENYRA_ENGRAM_VERSION}'" ;;
	esac
else
	latest_url=$(fetch -I -o /dev/null -w '%{url_effective}' "$releases/latest") ||
		die "cannot resolve the latest release from $releases/latest"
	version="${latest_url##*/}"
	version="${version#v}"
	case "$version" in
	'' | *[!0-9A-Za-z.+-]*) die "invalid latest release tag in $latest_url" ;;
	esac
fi

archive="drenyra-engram_${version}_${os}_${arch}.tar.gz"
base="$releases/download/v$version"
tmp=$(mktemp -d)
staged=""
# Remove the download directory and any half-written staged binary on every
# exit path, including interrupts.
trap 'rm -rf "$tmp"; [ -z "$staged" ] || rm -f "$staged"' EXIT
trap 'exit 1' INT TERM

fetch -o "$tmp/$archive" "$base/$archive" || die "download failed: $base/$archive"
fetch -o "$tmp/checksums.txt" "$base/checksums.txt" || die "download failed: $base/checksums.txt"

expected=$(awk -v f="$archive" '$2 == f || $2 == "*" f { print $1; exit }' "$tmp/checksums.txt")
[ -n "$expected" ] || die "no checksum for $archive in checksums.txt"
actual=$(sha256 "$tmp/$archive")
[ "$expected" = "$actual" ] || die "checksum mismatch for $archive (expected $expected, got $actual)"

# The checksum proves integrity against checksums.txt from the same release;
# the Sigstore-signed SLSA provenance proves the archive was built by this
# repository's release workflow.
# Releases before v0.9.0 were published before the release workflow attested
# artifacts, so they carry no provenance to verify.
pre_provenance=false
case "$version" in
0.[0-8].* | 0.[0-8]) pre_provenance=true ;;
esac
gh_ready=false
if [ "$pre_provenance" = true ]; then
	[ "$provenance" != required ] || die "drenyra-engram $version has no signed provenance (published before v0.9.0); DRENYRA_ENGRAM_VERIFY_PROVENANCE=required cannot be met"
	[ "$provenance" = off ] || say "drenyra-engram $version was published before signed provenance (v0.9.0); checksum verified only"
elif [ "$provenance" != off ] && command -v "$gh_cli" >/dev/null 2>&1 && "$gh_cli" auth status --hostname github.com >/dev/null 2>&1; then
	gh_ready=true
fi
if [ "$gh_ready" = true ]; then
	# Pin the signer to the release workflow, not just the repository.
	if ! verify_out=$(cd "$tmp" && "$gh_cli" attestation verify "$archive" -R "$repo" \
		--signer-workflow "$signer_workflow" --hostname github.com 2>&1); then
		die "provenance verification failed for $archive: $verify_out
If this is a transient GitHub API error, retry. To install without the provenance check, set DRENYRA_ENGRAM_VERIFY_PROVENANCE=off."
	fi
	say "verified signed provenance for $archive"
elif [ "$pre_provenance" = true ]; then
	:
elif [ "$provenance" = required ]; then
	die "DRENYRA_ENGRAM_VERIFY_PROVENANCE=required requires an authenticated gh CLI ($gh_cli)"
elif [ "$provenance" = auto ]; then
	say "provenance not verified (no gh CLI authenticated to github.com); checksum verified. To check it: gh attestation verify $archive -R $repo --signer-workflow $signer_workflow"
fi

tar -xzf "$tmp/$archive" -C "$tmp" drenyra-engram || die "archive $archive does not contain drenyra-engram"

target="$install_dir/drenyra-engram"
[ ! -d "$target" ] || die "$target is a directory; remove it or choose another DRENYRA_ENGRAM_INSTALL_DIR"
mkdir -p "$install_dir" || die "cannot create $install_dir"
staged="$install_dir/.drenyra-engram.install.$$"
cp "$tmp/drenyra-engram" "$staged" || die "cannot write to $install_dir"
chmod 0755 "$staged" || die "cannot make $staged executable"
mv -f "$staged" "$target" || die "cannot install into $install_dir"
staged=""

say "installed drenyra-engram $version to $target"
case ":${PATH:-}:" in
*":$install_dir:"*) ;;
*) say "add $install_dir to your PATH" ;;
esac
say "next: drenyra-engram setup claude-code"
