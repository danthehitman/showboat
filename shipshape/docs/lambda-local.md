# Thin local Lambda verification

This layer tests the Lambda boundary, not a replica of AWS. It is separate from
our full HTTP/SES/DynamoDB functional suite.

## Commands

From the repository root, with Docker Compose and Make:

```sh
make unit-tests    # Includes Lambda event/HTTP adapter tests; requires host Go
make lambda-build  # Build local Lambda image only
make lambda-smoke  # Build, invoke packaged runtime, clean up on success/failure
make lambda-down   # Remove only the local Lambda containers/network
```

No SAM installation, AWS login, LocalStack Lambda service, Docker socket mount,
or cloud resource is needed. The AWS AL2023 OS-only image includes the Runtime
Interface Emulator (RIE); we use it directly because this smoke test needs only
invocations, not an API Gateway simulation or infrastructure deployment.

## Implementation

- `cmd.ComposeHandler` (service providers + `BuildHandler`) composes the same HTTP
  handler for `cmd/server` and `cmd/lambda`.
- Lambda builds dependencies once at initialization and reuses them for warm
  invocations. The invocation context passes into request-driven operations.
- `internal/web/lambda/handler.go` uses AWS Labs' `httpadapter.NewV2`, explicitly
  accepting payload-v2 HTTP events. It preserves `RawPath`; it does not depend
  on `pathParameters.proxy` or enable automatic event-type detection.
- HTTP API v2 and Function URL-shaped events are covered. REST API v1 and ALB
  events are unsupported and rejected; actual Function URL deployment is not
  configured or tested.
- The `lambda-build` Docker stage builds a CGO-disabled Linux/amd64 executable
  named `bootstrap`, with `lambda.norpc` for the modern custom runtime.
- The local image copies it to `/var/task/bootstrap` and invokes it through RIE
  from a digest-pinned `public.ecr.aws/lambda/provided:al2023` image.

The image's RIE entrypoint is **local-only**, not a production Lambda entrypoint.
`make lambda-zip` separately packages the same bootstrap build stage at the root
of a deployment ZIP, without RIE. Terraform and an explicit AWS runtime mode now
exist as a proposed, not-applied development deployment. See
[AWS deployment](aws-deployment.md) for plan review, key creation, and deployment
guards; do not deploy the local RIE image as-is.

The initial architecture is explicitly amd64. ARM hosts need amd64 container
emulation or a deliberate architecture change; cross-architecture support is
not claimed by this test.

## What is tested

`test/unit/web/lambda/` uses representative JSON events and public handlers:

- HTTP API path routing even with a conflicting proxy parameter.
- Function URL-style routing without any proxy parameter.
- Bearer header forwarding and rejection, status codes, JSON, and cache headers.
- Base64 JSON input and sign-in/logout response conversion.
- Raw/encoded paths, repeated query parameters, and percent encoding.
- Invocation context/deadline propagation and binary response encoding.
- Rejection of unsupported event shapes and invalid base64 bodies.

`test/functional/lambda/` checks the packaged executable in the actual local
RIE process: a health invocation, followed by a warm invocation of `/api/me`
that must return 401. It uses `memory` mode, does not request OTPs, and requires
no AWS adapters. The existing functional suite tests those adapters separately.

The runtime suite requires both `functional` and `lambda_local` build tags and
an explicit `SHIPSHAPE_LAMBDA_INVOKE_URL`. It is not selected by ordinary unit
tests or the existing `make functional-tests` workflow. Missing configuration
fails the selected test rather than silently skipping it.

This proves that the local executable starts, consumes Runtime API invocations,
and converts representative events/responses. It does not prove IAM, deployed
API Gateway configuration, real cold-start latency, concurrency/scaling,
network access in AWS, or the security of a publicly deployed endpoint.

## Manual debugging

```sh
docker compose -f compose.lambda.yaml up --build --detach lambda
curl --retry 10 --retry-connrefused --retry-delay 1 \
  -H 'Content-Type: application/json' \
  --data-binary @shipshape/api/test/unit/web/lambda/testdata/http-api-v2.json \
  http://127.0.0.1:19000/2015-03-31/functions/function/invocations
docker compose -f compose.lambda.yaml logs lambda
make lambda-down
```

This URL is RIE's invocation endpoint: POST a Lambda event, not a normal HTTP
request to `/healthz`. The outer HTTP response is from RIE; the inner JSON
`statusCode` is the application's HTTP result.

Only host loopback is published. `SHIPSHAPE_LAMBDA_PORT` can override host port
19000. Containers run as UID/GID 10001 with read-only filesystems, dropped
capabilities, and no-new-privileges; RIE receives a bounded writable `/tmp` tmpfs.
The dedicated bridge network is not an outbound sandbox. No host credentials,
source tree, or Docker socket are mounted. Development-only configuration
remains mandatory for this local image. The separate aws backend and Terraform
scaffold are not selected by these tests and have not been deployed.

`make lambda-smoke` removes its own containers/network on success or failure,
printing runtime logs on failure. It does not reset or stop `showboat-ft`.
Manually started Lambda containers stay up until `make lambda-down`.
