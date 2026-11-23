# Shipshape development operations

## Deployment record (2026-11-09)

Operator-applied, personal AWS account `961720441535`, profile `arkcolabs`,
region `us-east-1`:

| Item | Value |
| --- | --- |
| Public API | `https://shipshape-api.arkcolabs.com` |
| Direct gateway | `https://9oai79w753.execute-api.us-east-1.amazonaws.com` |
| Lambda | `shipshape-dev` |
| Execution role / inline policy | `shipshape-dev-lambda` / `shipshape-dev-runtime` |
| Auth table | `shipshape-dev-auth` |
| OTP parameter | `/showboat/shipshape/dev/otp-hmac-key` |
| Application state | `s3://showboat-tfstate-961720441535-us-east-1/shipshape/dev/terraform.tfstate` |

The initial apply added 16 resources. Later updates added safe AWS diagnostic
fields to Lambda logs and changed the SES identity resource to `identity/*` in
this account/region. The operator confirmed health, emailed OTP, session creation,
correct `/api/me` identity, logout, and rejection of the logged-out token.
This record is not an assertion that every local test passed against real AWS.

## Routine release

Run from `/home/dan/dev/showboat`. The operator runs AWS writes, with a separate
review and approval for each plan. Do not recreate the state bucket or OTP key.

1. Preserve a known-good source revision/private snapshot and release ZIP before
   replacing it. `make aws-plan` overwrites the working ZIP and saved plan;
   `publish = false` means Lambda has no published-version rollback history.
2. Run local checks:

   ```sh
   make unit-tests
   make tf-check
   make lambda-smoke
   ```

   Use `make functional-tests` for auth/storage changes; it is destructive to
   **local fixtures only**, never a real-AWS test command.
3. Authenticate if necessary and generate the real remote-state plan:

   ```sh
   aws sso login --profile arkcolabs
   make aws-plan
   scripts/terraform.sh -chdir=shipshape/infra/terraform/shipshape show reviewed.tfplan
   ```

   Planning builds the ZIP, reads AWS resources, uses the S3 state backend and
   briefly writes a state lock. It does not deploy application resources.
4. Review every change. A code-only release should normally update just Lambda.
   Unexpected deletion/replacement, IAM, DNS or shared-resource changes require
   investigation. Never use `aws-preview` for updates to this deployment.
5. Only after approval, run `make aws-apply` and type `apply shipshape-dev`.
   It checks the ZIP hash and parameter metadata, not the secret value. Source
   edits after planning are not automatically deployed: rebuild and re-plan.
6. After IAM changes, allow propagation time. Check health and exercise the
   affected real flow. A generic OTP `202` is not evidence of email delivery.
   Keep codes/tokens in the operator's client, not chat, command history or logs.

A failed apply can leave some changes applied. Preserve the output and state;
inspect current state and generate a fresh reviewed plan. Do not blindly rerun
an old plan or manually delete resources. To roll back code, restore known-good
source (or deliberately select a preserved ZIP with `lambda_zip_path`), generate
and review a new plan, and apply it. A code rollback does not roll back data,
IAM or secrets. Recovery procedures below are guidance, not rehearsed restores.

## Diagnose a failure

- **Custom URL fails, gateway works:** inspect DNS and API custom-domain/mapping
  status. Both URLs are public; DNS changes alone do not disable the API.
- **Both health URLs fail:** inspect API Gateway/Lambda status and
  `/aws/lambda/shipshape-dev` in CloudWatch. Startup requires SSM, table metadata,
  and SES verification reads; successful startup does not prove send/write access.
- **OTP `202`, no code:** first search inbox/spam for `Shipshape sign-in code`.
  In Lambda logs find `OTP request failed` with the response `X-Request-ID`.
  The app emits only the error type and available `aws_service`, `aws_operation`,
  `aws_error_code`, `aws_request_id`; no raw dependency message or email/code.
  An unknown user or request limit can also return `202` without an error log.
  Three recorded requests within five minutes suppress further sends, including
  attempts where storage succeeded but sending failed. Wait out that window;
  do not repeatedly request codes or clear production data to bypass it.
- **SES denied:** verify the deployed role/policy, exact sender, account/region,
  SES account status and verified identities. Allow for IAM propagation and use
  a fresh timestamp, not an earlier log. Simulator success is not proof of real
  sending. If a fresh denial persists, gather the AWS request ID for further
  diagnosis; do not grant `ses:*` or log raw SDK errors as a shortcut.
- **User gets `401`:** check token expiry/replacement/logout and the lowercase
  `USER#<email>` item. Permanent administrators bypass membership lookup only:
  they still need DynamoDB for OTPs and sessions, and SES for delivery.
- **DynamoDB/SSM outage:** fail closed. Repair availability/access; do not switch
  the deployed backend to memory or generate an emergency random key.

See [HTTP logging](http-observability.md) for field/redaction details and
[user management](user-management.md) for console procedures. Do not paste
secret parameter values, OTPs, bearer tokens or credential-bearing raw errors.

## Recovery: auth table

`shipshape-dev-auth` has on-demand billing, TTL and deletion protection; **PITR is
not enabled and no scheduled data backup is configured by this project**.
Terraform state is infrastructure metadata, not a backup of table contents.

- Lost `OTP#` records: pending codes stop working; request new ones.
- Lost `SESSION#` / `TOKEN#` records: affected sessions stop working; sign in again.
- Lost `USER#` records: non-admin users lose eligibility. Restore only reviewed,
  lowercase membership records from a trusted private inventory/backup, or
  reauthorize them individually. Do not assume all previously removed users
  should return. Keep membership recovery material outside Git and logs.
- Whole table lost: cold starts fail table checks and warm instances cannot use
  storage. Review a plan to recreate the protected table/schema, then restore
  approved membership; users must sign in again. Recreating infrastructure does
  not recover its data. The admin safeguard avoids dependence on `USER#` records,
  not dependence on the table itself.
- Avoid restoring historical OTP/session records. Old sessions, eligibility and
  rate-limit state may be resurrected by a data restore. Prefer membership-only
  recovery into empty auth state; require new sign-ins.

For the current personal deployment, session loss is recoverable by signing in;
membership loss requires manual reconstruction unless the operator keeps a
trusted private inventory. Backups/PITR would be a separate cost/retention choice.

## Recovery: OTP HMAC key

The SSM Standard SecureString is encrypted under `alias/aws/ssm`, outside
Terraform state. Deleting it is not recoverable from Terraform or the ZIP.
No separate secret backup is configured by this project.

- If access is broken, repair IAM/SSM availability first; do not rotate a healthy
  key to work around a permission error.
- If an approved, secure copy/version of the same key remains available, a
  deliberate restoration can preserve pending-code compatibility. Do not print
  or copy it through chat, ordinary files, plans or logs.
- If irretrievably lost, approve replacement as a rotation: generate a new key
  through a reviewed secret-handling procedure, invalidate/discard pending OTPs,
  and recycle all execution environments so warm instances cannot keep using the
  old key. Use a new parameter reference and coordinated rollout rather than an
  unplanned overwrite. The current creation script is intentionally fixed-name,
  no-overwrite; it is **not** a rotation/restore tool for a live deployment.
- Existing session digests are independent of the OTP key, but startup requires
  a readable valid key. Restoring availability does not automatically revoke
  sessions. Suspected compromise needs a separate session-revocation decision.

## Recovery: Terraform state

Application state is versioned in S3; bootstrap state is local, ignored and
private. The same-directory `.tfstate.backup` is not an off-machine backup.
Preserve a secure off-machine bootstrap-state backup; none has been verified by
this project. Preserve provider lock files and known-good source too.

If state is missing/corrupt, stop all writers and inspect version history and
resource ownership before an explicitly reviewed restore/import. Do not plan
against empty state and recreate everything. An old S3 state version may not
match current AWS resources; restoring it is a recovery write requiring review.
Never force-unlock without proving no live apply owns the lock. Deleting a state
object does not delete AWS resources and can make them harder to manage.

## Teardown

There is no automatic destroy target. All deletion and protection changes need
explicit approval and a reviewed destroy plan.

1. Decide whether to retain membership, logs and state; capture approved private
   recovery material first. Auth table deletion protection and Terraform
   `prevent_destroy` must be deliberately removed before table destruction.
2. Review teardown of the application root. It removes the API, custom domain,
   **new DNS record**, Lambda/role/policy, auth table/data, log groups, budget and
   Resource Group. Existing zone, certificate, SES identities and other projects
   remain outside its ownership.
3. Decide separately whether to delete the manually created SSM parameter; app
   teardown will leave it behind. Treat this as irreversible without a backup.
4. Keep the separate bootstrap bucket/state until application teardown is
   complete. Bucket destruction needs removal of its own `prevent_destroy` and
   deliberate handling of all object versions/delete markers (`force_destroy`
   is false). Review sensitive state retention before deleting any backups.

## SES permission review

Known-working send statement follows. The [controlled domain-only
experiment](aws-ses-experiment.md) returned a fresh `AccessDenied` after the
operator's propagation wait. Domain-only scope remains deployed; local source
now restores the wildcard below. Operator plan review, apply and real-send
verification are still required to finish restoration.

Accepted working send statement:

```text
Action:    ses:SendEmail
Resource:  arn:aws:ses:us-east-1:961720441535:identity/*
Condition: StringEquals ses:FromAddress = no-reply@arkcolabs.com
```

This bounds authorization to SES identities in the personal account and region
and fixes the sender address. It grants no `SendRawEmail`, `SendTemplatedEmail`,
identity-management, or wildcard SES actions. Startup verification is a separate
read-only grant. Recipient membership is application data, not an IAM recipient
allowlist. The current sandbox further restricts recipients to verified
identities, but that is **not** an application authorization boundary or a
permanent anti-abuse strategy.

What the evidence establishes:

- Original domain-only send scope returned `AccessDenied`.
- The account/regional wildcard was applied; another denial followed shortly.
- Read-only checks showed the expected deployed policy/sender, a healthy SES
  account and verified identities; an IAM simulation allowed the tested call.
- A subsequent real request delivered the code and the full auth flow worked.

A subsequent controlled domain-only test failed after the propagation wait,
while deployed simple-api inspection showed broader `Resource: "*"` send grants.
This supports restoring the working wildcard, not further broadening.

What it does **not** establish: the original denied identity/resource or whether
recipient-identity authorization caused it. IAM propagation plausibly explains the transient failure
after the update; it does not prove the initial cause. The wildcard is retained
as an explicitly reviewed practical scope, not claimed as proven least privilege.
It authorizes additional identity resources, but does not remove the fixed sender
condition. Changing the configured SES domain later would not automatically
narrow this wildcard.

A future narrowing experiment should have a separately approved policy plan,
a real send test after propagation, and a reviewed rollback path. No further
permission broadening is justified by these results. Before leaving the sandbox,
review recipient abuse controls and SES quotas independently of this statement.
