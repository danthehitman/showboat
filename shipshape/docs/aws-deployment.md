# Shipshape AWS development deployment

**Status (2026-11-09): development application deployed; basic real-AWS auth smoke passed.**
The operator created the OTP SecureString and applied 16 application resources,
including the API DNS record. Application state is in the S3 backend. Subsequent
updates deployed safe AWS error diagnostics and broadened SES identity scope
within this account/region while preserving the exact sender condition.
Health, OTP delivery, sign-in, `/api/me`, logout, and rejection of the logged-out
token were confirmed by the operator. This is not a blanket production-readiness
claim. Every further apply, secret creation, rotation, or recovery write still
requires explicit approval.

**Current exception:** a later domain-only SES experiment reproduced
`AccessDenied`. Domain-only scope remains deployed; local source restores the
known-working account/regional wildcard, pending operator plan/apply and a fresh
send check. See [experiment results and comparison](aws-ses-experiment.md).
The earlier successful smoke test is historical, not a current delivery claim.

For routine releases, diagnosis, recovery and teardown, see the
[operations runbook](aws-operations.md).

## Agreed target and ownership

- Personal account `961720441535`, SSO profile `arkcolabs`, region `us-east-1`.
- New endpoint: `https://shipshape-api.arkcolabs.com`.
- Permanent sign-in administrator: `danthehitman@gmail.com`; other eligible users
  are console-managed DynamoDB records (not Terraform resources).
- Sender: `no-reply@arkcolabs.com`, using the existing verified SES domain.
- Existing `arkcolabs.com` Route 53 zone and issued wildcard certificate are
  **data sources**, not imported or owned by this stack. Existing simple-api,
  websites, DNS records, and SES identities are not managed or changed.
- The new DNS record explicitly forbids overwriting an existing record.

All new taggable application resources use Project=shipshape, Environment=dev,
ManagedBy=terraform, Owner=dan. The deployed Resource Group `shipshape-dev`
provides a tag-filtered console view; not every supporting resource type is
supported by Resource Groups. The state bucket belongs to Project=showboat,
Environment=shared. A separately created SSM key is tagged manual-bootstrap.

See [AWS inventory](aws-inventory.md) for existing/shared/default classifications.

## Infrastructure roots

```text
shipshape/infra/terraform/
├── bootstrap/          # Private/versioned/encrypted state bucket, local state
├── shipshape/          # Dev API, remote S3 state + native S3 locking
└── showboat/           # Existing public hosting adoption; separate state key
```

Bootstrap now manages one S3 bucket, represented by five Terraform resources for
bucket/security/versioning/policy configuration. The app manages 16 Terraform
resources: Lambda, execution role/policy, DynamoDB, HTTP API/integration/route/
stage, two log groups, invoke permission, custom domain/mapping, new DNS record,
budget, and a tag-based Resource Group. Counts are Terraform objects, not running
servers or separate fixed monthly fees.

The API root references existing shared resources without adopting them. The
separate Showboat root manages eight imported public-hosting resources with a
verified no-change baseline; see [hosting ownership](../../docs/showboat-hosting-adoption.md).
These are separate from the API's 16-resource state; the old public site remains.
The HMAC parameter is deliberately
not a Terraform resource or data source, so its value never enters state/plans.

## Tooling and local checks

```sh
make tf-check
make unit-tests
make lambda-smoke
make lambda-zip
```

`scripts/terraform.sh` downloads Terraform 1.17.1 from HashiCorp into ignored
`.tools/`, checks its SHA-256 against the published HTTPS checksum file, and
never installs system-wide. This is a transport/checksum check, not a separate
GPG verification of the Terraform executable. Provider signatures and versions
are verified/pinned by committed `.terraform.lock.hcl` files. Do not use
`init -upgrade` casually. First runs need network access for tool/provider downloads.

`tf-check` validates both roots and runs **mock-provider, plan-only** tests under
each root's `test/unit/`. It does not create AWS resources. `lambda-zip` builds
Linux/amd64 bootstrap from the same Docker stage used by RIE, then packages it
at the ZIP root under ignored `shipshape/api/bin/lambda/`. Local builds require
Docker and zip, not AWS login. The Make deployment hash guard uses sha256sum.

## Read-only plans before bootstrap

```sh
aws sso login --profile arkcolabs
make aws-bootstrap-plan
make aws-preview
```

- Bootstrap saves a private, ignored `bootstrap.tfplan` in its root. Review it
  with `scripts/terraform.sh -chdir=shipshape/infra/terraform/bootstrap show bootstrap.tfplan`.
- `aws-preview` copies the application configuration into a temporary directory
  **without the S3 backend**, reads existing account/zone/certificate metadata,
  and previews new resources against empty state. It deletes that temporary
  directory afterward and produces no applyable saved plan.
- This preview is **only for initial design review**, never an update workflow
  or a substitute for the real deployment plan. Do not apply its empty-state
  configuration to an existing deployment.

Both providers restrict the account to `961720441535`. `AWS_PROFILE=...` can
select another SSO profile for that same account. No static access keys are used.

## After explicit approval: bootstrap and key creation (AWS WRITES)

```sh
make aws-bootstrap-apply    # Requires typing: apply state
make aws-create-otp-key     # Requires typing: create
```

Bootstrap has already been applied; do not reapply its old saved plan. Generate
and review a fresh plan for any future bootstrap changes.

Bootstrap uses local state because the backend bucket cannot store its own
initial state before it exists. The current files are
`shipshape/infra/terraform/bootstrap/terraform.tfstate` and a same-directory
`.tfstate.backup` copy, both mode 0600 and Git-ignored. This local copy is not an
off-machine disaster-recovery backup. No state migration has been performed.
Keep a private backup of the bootstrap state
and lock files; never delete/lose that state or commit it. Move/backup it into a
secure state-management location once bootstrap is complete. The state bucket
is private, versioned, SSE-S3 encrypted, HTTPS-only, and protected from Terraform
destruction. No extra DynamoDB locking table or customer-managed KMS key is used.

The key command checks account identity, generates 32 random bytes, and creates
`/showboat/shipshape/dev/otp-hmac-key` as a **Standard SecureString** with
`alias/aws/ssm`. It does not print the value, put it in process arguments, write
it to the repo, or overwrite an existing key. A temporary mode-0600 file is
removed on exit. Do not run it with shell tracing or change it to `--overwrite`.
Terraform stores only the parameter name. The parameter is intentionally not
removed by Terraform teardown. It has already been created: do not repeat this
step for routine releases or overwrite it during troubleshooting.

## After explicit approval: deployment (AWS WRITES)

```sh
make aws-plan             # Build ZIP; initialize existing remote backend; save plan
make aws-apply            # Requires typing: apply shipshape-dev
```

`aws-init` uses `backend.dev.hcl`, the actual development backend configuration,
containing public account/region/bucket/profile settings, not credentials. Initialization requires the approved bucket
to exist. Remote state uses `shipshape/dev/terraform.tfstate`, encryption,
versioning, and S3 lock files. Treat state and saved plans as private even though
the HMAC value is not in them.

Review the real `reviewed.tfplan` before applying. Make records the ZIP hash
after planning and checks it at apply; don't rebuild/change the artifact between
those steps. Apply also checks **metadata only** to ensure the OTP SecureString
exists. Terraform's saved plan binds the expected state; regenerate and review
if code/config/state changes. Applying a saved plan does not itself ask for
confirmation; the Make targets add the explicit typed confirmation first.
Terraform does not automatically roll back a whole failed apply: it may leave a
partial deployment. Inspect state and generate a fresh reviewed plan after errors,
rather than blindly retrying or attempting manual cleanup.

Do not run raw apply/destroy commands casually. The table has AWS deletion
protection and Terraform prevent_destroy; the state bucket also has
prevent_destroy. Removing those protections needs an explicit data-retention
and cleanup decision. There is no automatic destroy target.

## Runtime security and readiness

`SHIPSHAPE_BACKEND=aws` is separate from memory/local-aws. It requires the Lambda
runtime marker, disallows dev mode, inline OTP keys and endpoint overrides, and
requires `AWS_IGNORE_CONFIGURED_ENDPOINT_URLS=true`. It uses SDK execution-role
credentials, standard regional endpoints, and SSM decryption at cold start.
There is no fallback to memory, local emulation, or a newly generated key.

Startup checks the existing table and the **domain** SES identity. The role has
item access only to its auth table; SES send permission only for the selected
pinned sender address and account/regional identities (`identity/*`, rather than
one domain identity; recipients are not pinned); parameter access only to the HMAC
name; KMS decrypt constrained to SSM and that parameter's encryption context;
and writes only to the function log group. SES verification needs a read-only
wildcard-resource action restricted to the region. No application credentials
or tokens are included in logs or API access logs.

The shared key remains in memory across warm invocations. Rotation must account
for pending OTPs and warm execution environments: deliberately roll out a new
parameter/version reference and recycle environments, rather than overwriting
an existing key silently. Session-token digests are independent of this key.

The public endpoints are application-authenticated, not IAM-authenticated.
`/healthz` and OTP request/session creation are public; the user check is
not an abuse-prevention boundary. No CORS policy is added until browser design.

**Who may sign in** is data, not infrastructure. `admin_emails` (initially only
`danthehitman@gmail.com`) are permanent break-glass administrators. Everyone else
is a `USER#<email>` item in the auth table, added and removed in the console with
no Terraform apply and no drift. See [user management](user-management.md). IAM
therefore pins the sender address and scopes identity resources to this account
and region, but does **not pin recipients**, which IAM cannot follow when the list
lives in DynamoDB. The deployed identity wildcard is an accepted operational
trade-off, **not proven minimum privilege**. Real sending succeeded after the
change and propagation time, but the original denied resource was never captured;
recipient-identity authorization was a hypothesis, not an established cause.
See the [SES permission review](aws-operations.md#ses-permission-review).
While SES is in sandbox mode, SES itself delivers only to verified recipients.
Review replacement controls before leaving the sandbox.

## Cost choices and limits

- Lambda: 256 MB, 10-second timeout, reserved concurrency 2; no provisioned
  concurrency. Account discovery confirmed sufficient concurrency quota.
- HTTP API: rate 2 requests/second, burst 5. Application auth-route IP limit 30
  per minute per warm environment; it is not a distributed limiter.
- DynamoDB on-demand, TTL, default AWS-owned encryption; PITR off for disposable
  auth-only dev data. TTL is cleanup, not authorization.
- Seven-day application/API logs; no bodies, tokens, emails, or query strings in
  API access logs. No active X-Ray tracing, VPC/NAT, load balancer, or new zone.
- Reuse certificate/SES identity. S3 state storage/requests and Standard SSM/KMS
  requests add small usage costs; no Secrets Manager or customer-managed key fee.
- Deployed **$5/month account-wide** budget alerts at 80% actual and 100%
  forecasted cost. This includes existing resources and is configurable via
  monthly_budget_usd. It is neither a project-only report nor a spending cap.

These are low-cost defaults, not a guarantee of a maximum bill. Public request
abuse can still incur gateway/Lambda costs despite throttling and alerts.

## Real-AWS verification

SES is sandboxed (observed quota: 200 sends/day, 1/second); the initial recipient
is verified. On 2026-11-09 the operator confirmed health, OTP delivery, sign-in,
correct `/api/me` identity, logout, and rejection of the revoked token. Detailed
live results for session replacement and console-managed user removal were not
recorded here; local automated coverage is not proof of deployed behavior.

Do not run the local functional suite against AWS: it resets fixtures and uses
emulator-only APIs. Check logs/metrics without logging credentials. A successful
Terraform apply alone does not prove IAM, mail delivery, or API Gateway behavior.
CI/OIDC deployment permissions, broader abuse controls, production operations,
and any public agent capabilities remain separate work.
