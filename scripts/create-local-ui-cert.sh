#!/usr/bin/env bash
# Local HTTPS prerequisite; no AWS calls or trust-store changes.
set -euo pipefail
ROOT=$(cd "$(dirname "$0")/.." && pwd)
LOCAL="$ROOT/.local/ui"
umask 077
mkdir -p "$LOCAL"
CERT="$LOCAL/localhost.pem"
KEY="$LOCAL/localhost-key.pem"
if [ ! -e "$CERT" ] && [ ! -e "$KEY" ]; then
  openssl req -x509 -newkey rsa:2048 -sha256 -nodes -days 30 \
    -subj '/CN=localhost' -addext 'subjectAltName=DNS:localhost,IP:127.0.0.1' \
    -keyout "$KEY" -out "$CERT" >/dev/null 2>&1
fi
if [ ! -f "$CERT" ] || [ ! -f "$KEY" ]; then
  echo 'Incomplete local certificate pair; inspect .local/ui before retrying.' >&2
  exit 1
fi
if ! openssl x509 -checkend 0 -noout -in "$CERT" >/dev/null; then
  echo 'Local certificate expired. Remove only the two .local/ui/localhost*.pem files to regenerate.' >&2
  exit 1
fi
printf 'Local HTTPS certificate ready. No trust-store changes made.\n'
