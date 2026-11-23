#!/usr/bin/env bash
# Read-only infrastructure preview before the remote state bucket exists.
# Never use this empty-state preview for an existing deployment or apply it.
set -euo pipefail
umask 077
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
SOURCE="$ROOT/shipshape/infra/terraform/shipshape"
TEMP=$(mktemp -d)
trap 'rm -rf "$TEMP"' EXIT
for FILE in "$SOURCE"/*.tf; do
  if [ "$(basename "$FILE")" != backend.tf ]; then cp "$FILE" "$TEMP/"; fi
done
cp "$SOURCE/.terraform.lock.hcl" "$TEMP/"
printf '%s\n' 'READ-ONLY EMPTY-STATE PREVIEW: does not use the deployment backend; do not apply.'
"$ROOT/scripts/terraform.sh" -chdir="$TEMP" init -input=false -lockfile=readonly >/dev/null
"$ROOT/scripts/terraform.sh" -chdir="$TEMP" plan -input=false \
  -var="lambda_zip_path=$ROOT/shipshape/api/bin/lambda/function.zip" "$@"
