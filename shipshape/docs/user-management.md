# Managing who can sign in

Who may sign in is **application data**, not infrastructure. It is edited outside
Terraform, so changing it never requires an apply and never causes drift.

## The two kinds of account

| Kind | Where it lives | Edited by | Lookup |
| --- | --- | --- | --- |
| **Permanent administrator** | `SHIPSHAPE_ADMIN_EMAILS`, set from Terraform's `admin_emails` | `terraform apply` | None. Never needs a record. |
| **User** | A `USER#<email>` item in the auth table | AWS console today, an admin API later | One strongly consistent `GetItem` per request |

Administrators are the membership safeguard. Because they need no `USER#` record,
a bad membership edit or user-lookup failure does not remove their eligibility.
They still require the shared DynamoDB auth store, SES delivery and startup SSM
access: this is not an outage bypass. Keep at least one (the app refuses to start
with none). Both kinds get the same thing: the ability to sign in. Neither grants
GitHub or administrator permissions.

## Add a user (AWS console)

Two steps while SES is in sandbox mode (it currently is):

1. **Verify their email in SES.** SES, Verified identities, Create identity, Email
   address. They must click the link SES sends them. While in the sandbox SES only
   delivers to verified recipients, so without this the code is never delivered.
   (Addresses at a verified domain such as `arkcolabs.com` are already covered.)
2. **Add their user record.** DynamoDB, Tables, `shipshape-dev-auth`, Explore
   table items, Create item, JSON view:

   ```json
   { "pk": { "S": "USER#friend@example.com" } }
   ```

   - The email **must be lowercase with no spaces.** The app lowercases what a
     person types, then looks up that exact key. A mistyped key means they are
     silently never allowed, with no error.
   - Extra attributes (a note, who added them) are ignored and safe to add.
   - **Do not add a `ttl` attribute.** DynamoDB would delete the user when it passes.

They can sign in immediately. No deploy, restart, or cache expiry is involved.

## Remove a user

Delete their item. It takes effect on their **very next request**: their existing
session is rejected and destroyed (not merely hidden), they receive no new codes,
and re-adding them later does not revive the old session.

## What is not covered

- **Administrators cannot be removed this way.** They are infrastructure. To change
  them, edit `admin_emails` and apply.
- **A failed membership lookup denies access.** User accounts get an error rather
  than access. Administrators skip this lookup, but still need the auth store.
  A valid session is not destroyed by a lookup outage; it works again once the
  store is readable, provided it has not expired or been revoked.
- **IAM no longer pins recipients.** It pins the exact sender address and scopes
  SES identities to this account and region (`identity/*`), not a single domain
  identity. It grants neither raw nor templated sends. Before leaving the SES sandbox,
  add a replacement control for who can be emailed (for example a domain
  restriction), because the sandbox is what limits recipients today.
- **The console is a privileged path.** Anyone who can write this table can add
  users, and can also write sessions. Protect it as you would the auth service.

## Local development (LocalStack)

`make up` starts the standard local-aws development project. Administrators come
from compose.dev.yaml; no user records are pre-seeded. To add a user:

```sh
AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 \
  aws --endpoint-url http://127.0.0.1:4566 dynamodb put-item \
  --table-name shipshape-ft-auth \
  --item '{"pk":{"S":"USER#friend@example.com"}}'
```

Use `delete-item` with `--key` to remove. The fake credentials are required by the
CLI and are not real. The functional suite (`TestDataDrivenUsers`) exercises the
whole add, sign in, remove, revoked cycle.

## Design notes

- `iface.UserStore` has one method, `FindUser`, returning `(nil, nil)` for an
  unknown email and an error only when the answer is unknown. Add and remove
  methods will arrive with the admin API.
- Only the DynamoDB store hits the network; the memory backend has no users beyond
  administrators.
- Only accounts that pass the check can create one-time-code state, so callers
  cannot grow storage by submitting arbitrary emails.
- An unknown email now costs one DynamoDB read. API Gateway throttling bounds
  that. Response timing between known and unknown emails was already
  distinguishable (an allowed account triggers a synchronous email send).
