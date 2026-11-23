#!/usr/bin/env bash
# Build the same bootstrap as the local RIE image; AWS authentication is not used.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
OUT="$ROOT/shipshape/api/bin/lambda"
mkdir -p "$OUT"
docker build --platform linux/amd64 --target lambda-build -t showboat-lambda-build "$ROOT/shipshape/api"
CONTAINER=$(docker create --entrypoint /bin/true showboat-lambda-build)
trap 'docker rm "$CONTAINER" >/dev/null' EXIT
docker cp "$CONTAINER:/out/bootstrap" "$OUT/bootstrap"
chmod 755 "$OUT/bootstrap"
rm -f "$OUT/function.zip"
(cd "$OUT" && zip -X -q function.zip bootstrap)
echo "Built $OUT/function.zip (Linux/amd64 bootstrap at ZIP root)"
