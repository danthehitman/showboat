#!/bin/sh
set -eu

# Runs inside the pinned LocalStack image; never provision real AWS here.
export AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1
TABLE=shipshape-ft-auth
if ! awslocal dynamodb describe-table --table-name "$TABLE" >/dev/null 2>&1; then
  awslocal dynamodb create-table --table-name "$TABLE" \
    --attribute-definitions AttributeName=pk,AttributeType=S \
    --key-schema AttributeName=pk,KeyType=HASH \
    --billing-mode PAY_PER_REQUEST >/dev/null
fi
awslocal dynamodb wait table-exists --table-name "$TABLE"
STATUS=$(awslocal dynamodb describe-time-to-live --table-name "$TABLE" --query 'TimeToLiveDescription.TimeToLiveStatus' --output text)
if [ "$STATUS" != ENABLED ] && [ "$STATUS" != ENABLING ]; then
  awslocal dynamodb update-time-to-live --table-name "$TABLE" \
    --time-to-live-specification 'Enabled=true,AttributeName=ttl' >/dev/null
fi
awslocal ses verify-email-identity --email-address shipshape@example.com >/dev/null
