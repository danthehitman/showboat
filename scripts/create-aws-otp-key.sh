#!/usr/bin/env bash
# Explicit, one-time AWS write. Never run automatically from Terraform or plans.
# The raw key is neither a CLI argument nor a Terraform/state/output value.
set +x
set -euo pipefail
PROFILE="${AWS_PROFILE:-arkcolabs}"
REGION=us-east-1
ACCOUNT=961720441535
NAME=/showboat/shipshape/dev/otp-hmac-key
ACTUAL=$(aws sts get-caller-identity --profile "$PROFILE" --query Account --output text --no-cli-pager)
if [ "$ACTUAL" != "$ACCOUNT" ]; then echo 'Wrong AWS account; refusing to create secret' >&2; exit 1; fi
printf 'Create a NEW SecureString %s in account %s (%s)? Type create: ' "$NAME" "$ACCOUNT" "$REGION"
read -r ANSWER
if [ "$ANSWER" != create ]; then echo 'Cancelled'; exit 1; fi
umask 077
TEMP=$(mktemp)
trap 'rm -f "$TEMP"' EXIT
openssl rand -hex 32 | tr -d '\n' > "$TEMP"
# No --overwrite: an existing key must NEVER be silently rotated.
aws ssm put-parameter --profile "$PROFILE" --region "$REGION" --no-cli-pager \
  --name "$NAME" --type SecureString --tier Standard --key-id alias/aws/ssm \
  --value "file://$TEMP" \
  --tags Key=Project,Value=shipshape Key=Environment,Value=dev Key=ManagedBy,Value=manual-bootstrap Key=Owner,Value=dan \
  --query '{Version:Version,Tier:Tier}' --output json
printf 'Created %s; key value was not printed. Do not rotate without a rollout plan.\n' "$NAME"
