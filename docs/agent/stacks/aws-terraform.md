<!-- prize-agent: stacks/aws-terraform.md @ 0e7f08d -->
# AWS with Terraform

- Use Terraform for infrastructure. Pin the Terraform toolchain, declare provider version constraints, and commit `.terraform.lock.hcl` for each root configuration. Reusable modules declare compatibility constraints rather than owning provider selections.
- Separate ownership boundaries. Keep shared resources as references unless taking ownership is explicitly approved.
- Use local state only for disposable experiments and for the root that creates the state backend; keep that bootstrap state private and backed up outside the repo. Shared or deployed infrastructure uses a private S3 backend with encryption, versioning, and state locking. Keep state, saved plans, and raw secrets out of source control.
- Terraform may reference a runtime secret by name or ARN; it must not read or manage its raw value into plans or state.
- `make tf-check` runs formatting checks, validation, and mock-provider tests without AWS credentials or AWS writes. Plans against real accounts are separate, explicitly requested operations. Verify the account, region, resource scope, costs, and rollback implications before changes.
- Default to explicit operator approval of the exact reviewed plan before applying. A changed plan needs fresh approval. Treat imports, state changes, destructive operations, and secret creation as distinct operations. Broader authorization must be explicit and state its allowed accounts, environments, operations, and expiry; never infer it from an earlier approval or successful check.
