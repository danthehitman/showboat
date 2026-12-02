# Showboat hosting ownership

## Current state

The existing arkcolabs.com hosting is managed by the Showboat Terraform root,
`shipshape/infra/terraform/showboat/`. The operator confirmed eight imports with
zero additions, changes or deletions, followed by a no-change plan.

The old site is still served. Showboat assets, browser API routing and cookie
configuration have not been deployed. Importing ownership does not replace site
files or alter DNS/certificates.

## State boundaries

| Root | State |
| --- | --- |
| bootstrap | Private local state; no migration |
| shipshape | `shipshape/dev/terraform.tfstate` |
| showboat | `showboat/dev/terraform.tfstate` |

Remote keys use the existing private, encrypted/versioned bucket
`showboat-tfstate-961720441535-us-east-1`, with native S3 locking. Each root owns
a separate resource set; never let multiple states manage the same resource.

## Managed resources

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

DNS, certificates, managed CloudFront policies, simple-api and Shipshape backend
resources remain outside this root's ownership. Import blocks may remain in
configuration; already tracked resources are not imported again.

## Configuration constraints

The baseline deliberately preserves existing tags, static routing, cache/origin
forwarding policies, 403/404 SPA fallback, encryption, private access and disabled
bucket versioning. These cache/forwarding/fallback settings must be reviewed
before adding authenticated API traffic. Do not combine that redesign with an
ownership operation.

Bucket/distribution/OAC have Terraform `prevent_destroy`; bucket `force_destroy`
is false. CloudFront's `retain_on_delete` remains false. Terraform lifecycle guards
are not AWS-level deletion protection and do not protect against other tools.
The old simple-showcase deployment syncs with `--delete`; do not run it against
this bucket while developing/deploying its replacement. Old site source is in
GitHub; no separate deployed-asset archive is required. Rebuilding source is not
a backup of bucket data or Terraform state.

## Verification and future changes

`make tf-check` validates all roots using mock-provider plan-only tests. Imported
resources are explicitly overridden in tests; tests never adopt real AWS objects.
`make showboat-import-plan` refreshes the hosting root and saves its plan. Despite
the target name, the current baseline should report **no changes**.

Any infrastructure modification, import, state operation, DNS change or deletion
requires a separately reviewed plan and explicit operator approval. Saved plans
are private and must be regenerated/reviewed after configuration/state changes.
A failed apply may partially succeed; inspect state and re-plan rather than
blindly replaying a plan or deleting resources.

Next hosting work is a separate plan for static release layout, credential-free
static forwarding, API routing/cache/error handling and ownership tags. Existing
hosting charges continue; Terraform ownership adds only small state/locking
storage/request costs, not a new fixed-fee hosting service.

See [hosting map](arkcolabs-hosting-map.md) and
[browser session direction](browser-sessions-and-hosting.md).
