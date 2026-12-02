# AWS ownership inventory

Read-only discovery baseline plus the operator-applied bootstrap and development
application (2026-11-09). This is an ownership guide, not a complete bill or
authoritative all-region asset export.

## Account and shared resources

Personal account `961720441535`, profile `arkcolabs`, initial workload region
`us-east-1`. The profile has AdministratorAccess; plans/read-only discovery do
not grant permission to apply without separate approval.

| Classification | Resources | Ownership decision |
| --- | --- | --- |
| Existing project | simple-api Lambda, HTTP API, DynamoDB tables, log group, supporting role | Leave under existing management; do not import/modify |
| Showboat-managed hosting | `arkcolabs.com` static bucket/controls, OAC `E245K5EB32RQ86`, CloudFront `E29RTBON404Z16` | Eight imports completed without infrastructure changes; follow-up plan had no changes; see [ownership](../../docs/showboat-hosting-adoption.md) |
| Other existing websites | Other S3 buckets and distributions | Leave alone; separate review if cleanup is wanted |
| Shared | arkcolabs.com, arkco.design, arkcodesign.com Route 53 zones | Reuse by reference, not Terraform ownership transfer |
| Shared | Existing issued arkcolabs.com/wildcard certificates | Reference an eligible regional certificate |
| Shared | Verified SES domains/recipients; sandbox account | Reuse arkcolabs.com sender domain; no identity recreation |
| AWS support/default | X-Ray Default group/rule, Resource Explorer indexes/view, AWS-managed KMS keys | Not evidence of running application workloads; do not delete to reduce the list |
| Review separately | Default networking, old EC2 key pair/security groups, other unfamiliar entries | Verify dependencies and cost before any cleanup |

Discovery found 59 indexed us-east-1 Resource Explorer entries. One API appears
as multiple entries (API, integration, routes, stage). Default cache parameter
sets/users, Athena metadata, and EventBridge's default bus also inflate the list.
Resource Explorer indexes exist in multiple regions with a us-east-1 aggregator.
The two inspected KMS keys are AWS-managed for Lambda/ACM, not customer-managed
monthly-fee keys. No billing/Cost Explorer query was made to verify actual spend.

The existing simple-api log group has unlimited retention and very little data;
changing retention is a separate decision, not part of Shipshape deployment.

## Created: shared Terraform state bucket

`showboat-tfstate-961720441535-us-east-1` is managed by the bootstrap root.
Verified: public access blocked, policy not public, HTTPS required, AES256
encryption, versioning enabled, and a follow-up Terraform plan with no changes.
Tags: Project=showboat, Environment=shared, ManagedBy=terraform, Owner=dan.
Bootstrap state remains local and private; no remote state migration was done.

## Deployed Shipshape resources

The operator reported 16 application resources created, followed by Lambda code
and inline IAM policy updates. The application root owns:

- Lambda `shipshape-dev`, role `shipshape-dev-lambda`, inline runtime policy,
  and API Gateway invoke permission.
- HTTP API `9oai79w753`, integration, route, stage, custom domain/mapping, and
  the new `shipshape-api.arkcolabs.com` A-alias record in the shared zone.
- DynamoDB `shipshape-dev-auth` (including non-Terraform-managed `USER#` data).
- Log groups `/aws/lambda/shipshape-dev` and `/aws/apigateway/shipshape-dev`.
- Budget `showboat-dev-account-monthly` and Resource Group `shipshape-dev`.

Separately, the operator created Standard SecureString
`/showboat/shipshape/dev/otp-hmac-key`, encrypted using `alias/aws/ssm` and outside
Terraform state/ownership. Terraform teardown will not remove it.

Application state: bucket `showboat-tfstate-961720441535-us-east-1`, key
`shipshape/dev/terraform.tfstate`. Routine releases must use that state, never
an empty-state preview. See the [operations runbook](aws-operations.md).

Taggable application resources use Project=shipshape and Environment=dev.
ManagedBy identifies terraform versus manual-bootstrap; Owner=dan records who
maintains them. The deployed Resource Group is the everyday project view, while
Resource Explorer remains the broader discovery tool. Budget alerts are
account-wide, not a tagged cost-allocation report.

Maintain this document when ownership changes. Do not automatically adopt
existing resources into Terraform, bulk-tag AWS-managed defaults, or delete
anything merely because it is unfamiliar. See [deployment plan](aws-deployment.md).
