#!/usr/bin/env bash
# Project-local Terraform toolchain; never installs into system directories.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
VERSION=1.17.1
case "$(uname -s)/$(uname -m)" in
  Linux/x86_64) PLATFORM=linux_amd64 ;;
  Linux/aarch64) PLATFORM=linux_arm64 ;;
  Darwin/x86_64) PLATFORM=darwin_amd64 ;;
  Darwin/arm64) PLATFORM=darwin_arm64 ;;
  *) echo 'Unsupported platform for project Terraform wrapper' >&2; exit 1 ;;
esac
DEST="$ROOT/.tools/terraform/$VERSION/$PLATFORM"
if [ ! -x "$DEST/terraform" ]; then
  mkdir -p "$DEST"
  TEMP=$(mktemp -d)
  trap 'rm -rf "$TEMP"' EXIT
  FILE="terraform_${VERSION}_${PLATFORM}.zip"
  BASE="https://releases.hashicorp.com/terraform/$VERSION"
  curl --fail --silent --show-error --location "$BASE/$FILE" -o "$TEMP/$FILE"
  curl --fail --silent --show-error --location "$BASE/terraform_${VERSION}_SHA256SUMS" -o "$TEMP/checksums"
  EXPECTED=$(awk -v file="$FILE" '$2 == file {print $1}' "$TEMP/checksums")
  test -n "$EXPECTED"
  if command -v sha256sum >/dev/null; then
    ACTUAL=$(sha256sum "$TEMP/$FILE" | awk '{print $1}')
  else
    ACTUAL=$(shasum -a 256 "$TEMP/$FILE" | awk '{print $1}')
  fi
  if [ "$EXPECTED" != "$ACTUAL" ]; then echo 'Terraform checksum mismatch' >&2; exit 1; fi
  unzip -q "$TEMP/$FILE" terraform -d "$TEMP"
  chmod 755 "$TEMP/terraform"
  mv "$TEMP/terraform" "$DEST/terraform"
  rm -rf "$TEMP"
  trap - EXIT
fi
export TF_PLUGIN_CACHE_DIR="${TF_PLUGIN_CACHE_DIR:-$ROOT/.tools/terraform/providers}"
mkdir -p "$TF_PLUGIN_CACHE_DIR"
exec "$DEST/terraform" "$@"
