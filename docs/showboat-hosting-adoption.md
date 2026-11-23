# Adopting existing Showboat hosting into Terraform

## Status and scope

Configuration and real import-only plan prepared; **not applied**. The user
chose to reuse existing arkcolabs.com hosting and manage it in this repository.
No site files have been uploaded/deleted, no DNS/certificate changes made, and
no API routing or cookie authentication added.

New root: `shipshape/infra/terraform/showboat/`. It is alongside the bootstrap
and Shipshape API roots for now, not a new application service. State uses the
existing encrypted/versioned private bucket but a distinct key:

| Root | State |
| --- | --- |
| bootstrap | Existing private local state; no migration |
| shipshape | `shipshape/dev/terraform.tfstate` |
| showboat | `showboat/dev/terraform.tfstate` (first written on adoption apply) |

All remote keys above use bucket
`showboat-tfstate-961720441535-us-east-1`. `backend.dev.hcl` specifies native S3
locking and the expected account/profile. Reusing the bucket does not merge the
states: each root owns a different resource set.

## Ownership discovery

- The old `simple-showcase` README identifies this bucket/distribution and
  documents deployment by S3 sync with `--delete`, then CloudFront invalidation.
  Do not run that old deployment while adopting/replacing Showboat assets.
- No `.tf`/`.tfstate` files or CloudFormation templates were found in the checked
  `simple-api` and `simple-showcase` project directories.
- CloudFormation lookups by bucket/distribution physical ID in us-east-1 reported
  no owning stack. This is not proof that no external Terraform state or other
  deployment system exists. If another owner is discovered, stop and coordinate
  state ownership; never let two Terraform states manage the same resource.

The existing GitHub project source is the accepted way to retain old site code;
no redundant asset archive was requested. Restoring from source may still require
rebuilding and deploying it. The import plan captures baseline infrastructure
configuration, not a backup of S3 object contents.

## Eight imports

| Terraform address | Existing object |
| --- | --- |
| `aws_cloudfront_distribution.site` | `E29RTBON404Z16` |
| `aws_cloudfront_origin_access_control.site` | `E245K5EB32RQ86` |
| `aws_s3_bucket.site` | `arkcolabs.com` |
| `aws_s3_bucket_public_access_block.site` | Same bucket |
| `aws_s3_bucket_ownership_controls.site` | Same bucket |
| `aws_s3_bucket_server_side_encryption_configuration.site` | Same bucket |
| `aws_s3_bucket_versioning.site` | Same bucket |
| `aws_s3_bucket_policy.site` | Same bucket |

The bucket is one physical bucket; separate Terraform resources manage its
configuration. DNS, ACM certificates, managed CloudFront cache/forwarding
policies, simple-api, and Shipshape backend resources are **not** imported here.
The CloudFront certificate/policy IDs are references, not owned resources.

## Why the configuration preserves settings we want to change later

Adoption and redesign are separate operations. This baseline preserves:

- Existing `Name=arkcolabs` distribution tag and untagged bucket; no provider
  default tags silently added during import.
- Static-only routing, existing cache/origin-forwarding policies, and 403/404
  SPA fallback. These are **not** approved settings for a personalized API.
- Existing bucket encryption, OAC policy, private access and ownership controls.
- Versioning Disabled, which reflects never-enabled bucket versioning. Enabling
  it or changing retention requires a later plan and cost decision.

Bucket/distribution/OAC have Terraform `prevent_destroy`; bucket `force_destroy`
is false. CloudFront's provider-local `retain_on_delete` stays false to match the
imported baseline; `prevent_destroy` is the deletion guard. Lifecycle guards are
not an AWS-level deletion block and can be bypassed by removing configuration
or using other management tools.

## Review and operator adoption

`make tf-check` includes mock-provider, plan-only tests for all three roots.
New-root tests explicitly override imported resources; they do not import real
AWS objects or create test resources. Provider lock hashes/version are reused
from the existing root without an upgrade.

The real plan was generated with:

```sh
make showboat-import-plan
```

Expected and verified result:

```text
Plan: 8 to import, 0 to add, 0 to change, 0 to destroy.
```

Review it yourself from the repository root:

```sh
scripts/terraform.sh -chdir=shipshape/infra/terraform/showboat show hosting-import.tfplan
```

Planning reads AWS and briefly writes the backend lock; it does not adopt
resources. The ignored plan file is private. Do not apply if it includes changes,
replacement, deletion or different import IDs. Regenerate/review after any
configuration or state change; stale plans are not recovery artifacts.

Only after explicit approval, the operator may apply that saved plan:

```sh
scripts/terraform.sh -chdir=shipshape/infra/terraform/showboat apply hosting-import.tfplan
```

**A saved-plan apply does not prompt for approval again.** There is intentionally
no automatic adoption apply in Make. This operation writes the new S3 state and
records ownership of eight objects; it should not update the live site. Import
blocks can remain as historical declarations once objects are tracked.

After adoption, run `make showboat-import-plan` again: expect **no changes**, not
another eight imports. Record the apply and follow-up results before describing
hosting as managed. If apply fails, inspect state and re-plan; do not delete live
resources or replay an old plan blindly. Planning alone requires no rollback.
Undoing an ownership adoption would be a separately reviewed state operation,
not destroying the hosting.

## What happens next

Prepare a separate modification plan for static release layout, credential-free
static forwarding, API behavior/cache/error handling, and standard ownership
tags. Explain every resource change before apply. No new fixed-fee service is
introduced by this adoption; existing hosting usage charges continue, with small
state/locking storage/request costs. Future retained asset versions would add
storage costs and need deliberate retention.

See [current hosting map](arkcolabs-hosting-map.md) and
[browser session direction](browser-sessions-and-hosting.md).
