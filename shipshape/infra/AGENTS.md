# Shipshape infrastructure conventions

Root `AGENTS.md` also applies. Infrastructure code here is Terraform, not an
application-layer exception or a second deployment system.

- Existing shared account resources remain data sources. Explicit exception:
  the user approved preparing Showboat ownership of the existing arkcolabs.com
  static bucket/controls, OAC and CloudFront distribution in a separate root.
  Adoption requires a reviewed import-only plan and separate operator apply;
  no import has been performed by preparing configuration. Keep shared DNS and
  certificates referenced, and do not adopt unrelated applications.
- Use account allowlists, fixed dev region, SSO profiles, default project/env/
  ownership tags, version constraints, and committed provider lock files.
- Keep credentials, raw OTP keys, state, local tfvars, and saved plans out of Git.
- Never put a secret into a Terraform resource/data source merely because its
  variable/output is marked sensitive: sensitive values still enter state.
- Runtime OTP keys are separately created SecureStrings; Terraform knows only
  the name. Secret creation must be explicit and must never overwrite silently.
- No apply, destroy, import, state migration, DNS update, or key rotation without
  explicit review/approval. Empty-state previews are not deployment plans.
- Keep the bootstrap and app roots separate. Use encrypted/versioned private S3
  state with native locking for the app; protect state bucket and auth data from
  accidental destruction. Preserve private bootstrap state after its first apply.
- Use on-demand services, bounded logs/concurrency/throttling and budget alerts.
  Record cost implications, including fixed fees and limits that are not caps.
- Test with mock providers and command=plan only under each root's `test/unit/`.
  Do not let native Terraform tests create/delete real AWS resources.
- Run `make tf-check`; review real-account read-only plans separately. Do not
  infer runtime/IAM correctness from plan success or emulation alone.
- See `shipshape/docs/aws-deployment.md` and `aws-inventory.md` for ownership,
  operational steps, resource counts, and current deployment status; see
  `shipshape/docs/aws-operations.md` for releases, recovery and SES scope.
