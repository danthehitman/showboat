# SES domain-only authorization experiment

## Status

On 2026-11-09 the operator applied domain-only scope and reported a fresh
`SendEmail` / `AccessDenied` after waiting at least five minutes. Read-only
inspection confirmed domain-only scope remains deployed. Terraform source and
the regression test now restore the known-working `identity/*` statement below;
**the operator still needs to plan, review, apply and verify that restoration**.
The assistant performed no AWS writes.

## Known-working rollback reference

The send statement below was read from the deployed inline policy before this
experiment and a real OTP send subsequently succeeded. It is nonsecret policy
configuration, not credentials or a full replacement for the runtime policy.

```json
{
  "Sid": "SendOTPFromPinnedSender",
  "Effect": "Allow",
  "Action": "ses:SendEmail",
  "Resource": "arn:aws:ses:us-east-1:961720441535:identity/*",
  "Condition": {
    "StringEquals": { "ses:FromAddress": "no-reply@arkcolabs.com" }
  }
}
```

The experiment changes only that Resource to:

```text
arn:aws:ses:us-east-1:961720441535:identity/arkcolabs.com
```

Sender, action, recipient, SES sandbox status, Lambda package and other policy
statements should remain unchanged. Existing sessions do not need SES to
authenticate; OTP sign-in can fail during the experiment. Schedule this when no
other user depends on signing in. Do not delete table records, change SES
identities or rotate the key to run this test.

## Operator procedure

1. From the repository root, run `make aws-plan`. Review the saved plan: expect
   exactly one in-place inline IAM policy update, narrowing that Resource only.
   Stop if code, other permissions or other resources change unexpectedly.
2. After separate approval, run `make aws-apply` and use its typed confirmation.
   Record completion time (UTC). Do not apply an old saved plan.
3. Wait at least five minutes before the first send test, and allow any prior
   three-requests-per-five-minutes OTP limit window to pass. Five minutes is a
   practical observation interval, **not a guaranteed IAM convergence bound**.
4. Request one OTP for the same verified initial recipient:

   ```sh
   curl -i https://shipshape-api.arkcolabs.com/auth/otp \
     -H 'Content-Type: application/json' \
     -d '{"email":"danthehitman@gmail.com"}'
   ```

   Record response `X-Request-ID`, time and actual delivery outcome. HTTP `202`
   alone is not success. If delivered, verify it is the new code and complete
   sign-in locally; do not record the OTP or token here.
5. If denied, retain the fresh error's operation, AWS error code and AWS request
   ID. Keep raw SDK messages out of logs/chat. Wait another observation interval
   and make at most one confirmation attempt before drawing conclusions; avoid
   rapid retries that hit rate limits or confuse stale logs with new results.
6. A persistent denial is evidence to investigate, not proof that recipients are
   the cause. Use the request IDs for targeted diagnosis (potentially AWS support)
   rather than widening permissions further or logging raw errors. It is fine
   to restore availability while investigation continues.

## Rollback if needed

Restore only the Resource expression in
`shipshape/infra/terraform/shipshape/iam.tf` to:

```hcl
Resource = "arn:aws:ses:${local.region}:${local.account_id}:identity/*"
```

Restore the expected resource in
`shipshape/infra/terraform/shipshape/test/unit/stack.tftest.hcl` to the literal
known-working ARN above, and adjust its explanatory comment/test message.
Run `make tf-check`, then `make aws-plan`, review the single policy update and
approve `make aws-apply` separately. Allow propagation and verify a fresh send.
Do not edit IAM directly in the console or replay an earlier binary plan.
The known-working scope is a rollback reference, not a guarantee of instant
recovery or a reason to skip verification.

## Results

- Narrowing apply completion time: not recorded; the operator confirmed waiting
  at least five minutes before testing.
- Failure time: `2026-11-09T04:46:33.64627102Z`.
- Application request ID: `4K7NO3YQ4G43FDAN5LZ7Y6LSER`.
- AWS request ID: `117a3e3e-eb1e-451d-b559-567edf63a5ff`.
- Failure: SES `SendEmail`, `AccessDenied` (not merely a generic HTTP `202`).
- Decision: restore known-working account/regional wildcard; prepared locally.
  Restoration apply and real send verification remain pending.

This controlled difference supports retaining the working scope for this flow.
It does not identify the denied identity/resource or prove that recipient
identity authorization caused the failure. Propagation is not an adequate sole
explanation of the original observations; simulator success alone did not
predict runtime success. Further root-cause work is deferred.

## Read-only simple-api comparison

Deployed AWS configuration, inspected after this test:

| Setting | simple-api | Shipshape working reference |
| --- | --- | --- |
| Sender | `no-reply@arkcolabs.com` | Same |
| SES region | `us-east-1` | Same |
| SendEmail resource | `*` | Account/regional `identity/*` |
| Sender condition | Exact `ses:FromAddress` | Same |
| Raw sending | `ses:SendRawEmail` granted | Not granted |

The `simple-api-lambda-service-access` inline policy on role
`simple-api-lambda` contains repeated send/raw-send grants. Those duplicates
add no permissions beyond their combined grants. Neither role has a permissions
boundary. Simple-api's broader resource scope explains why its success is not
proof that domain-only scope should work here; it does not establish the exact
SES authorization path. Shipshape retains tighter action/resource scope than
simple-api. No simple-api resources or policies were changed.
