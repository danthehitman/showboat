<!-- prize-agent: stacks/aws-terraform.md @ 8a5b24f -->
# AWS with Terraform

- Use Terraform for infrastructure. Pin the toolchain and provider constraints, commit provider lock files, and separate ownership boundaries. Keep shared resources as references unless taking ownership is explicitly approved.
- Keep state private and encrypted, with locking and versioned recovery for shared state. Keep state, saved plans, and raw secrets out of source control. Terraform may reference a runtime secret by name or ARN; it must not read or manage its raw value into plans or state.
- Run formatting, validation, and mock-provider plan tests for routine verification. A plan against a real account is a separate operator activity. Verify the account, region, resource scope, costs, and rollback implications before changes.
- Default to explicit operator approval of the exact reviewed plan before applying. A changed plan needs fresh approval. Treat imports, state changes, destructive operations, and secret creation as distinct operations. Broader authorization must be explicit and state its allowed accounts, environments, operations, and expiry; never infer it from an earlier approval or successful check.
