# syntax=docker/dockerfile:1
FROM golang:1.26.11-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ ./cmd/
COPY internal/ ./internal/
RUN CGO_ENABLED=0 go build -trimpath -o /out/server ./cmd/server

FROM build AS ui-build
RUN CGO_ENABLED=0 go build -trimpath -o /out/ui-dev ./cmd/ui-dev

FROM build AS test-build
COPY test/functional/ ./test/functional/
RUN CGO_ENABLED=0 go test -c -tags=functional -o /out/functional.test ./test/functional

FROM alpine:3.23 AS runtime
RUN addgroup -S -g 10001 shipshape && adduser -S -D -H -u 10001 -G shipshape shipshape \
    && mkdir -p /state && chown 10001:10001 /state && chmod 700 /state
USER 10001:10001
WORKDIR /app

FROM runtime AS api
COPY --from=build /out/server /app/server
EXPOSE 8080
ENTRYPOINT ["/app/server"]

FROM runtime AS ui-dev
COPY --from=ui-build /out/ui-dev /app/ui-dev
EXPOSE 8443
ENTRYPOINT ["/app/ui-dev"]

FROM runtime AS functional-tests
COPY --from=test-build /out/functional.test /app/functional.test
ENTRYPOINT ["/app/functional.test", "-test.v", "-test.count=1", "-test.timeout=60s"]

# Separate local-only Lambda targets; ordinary API/FT targets stay unchanged.
FROM build AS lambda-build
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -tags=lambda.norpc -o /out/bootstrap ./cmd/lambda

FROM build AS lambda-test-build
COPY test/functional/lambda/ ./test/functional/lambda/
RUN CGO_ENABLED=0 go test -c -tags=functional,lambda_local -o /out/lambda.test ./test/functional/lambda

FROM public.ecr.aws/lambda/provided:al2023@sha256:b419ebba0f018a555467401d3e7eaafe3eb455a6a612ca06834887fdefde2621 AS lambda-local
COPY --from=lambda-build /out/bootstrap /var/task/bootstrap
ENV HOME=/tmp
USER 10001:10001
# RIE is already included in AWS's OS-only base image. This entrypoint is for
# local invocations, not the production Lambda Runtime API.
ENTRYPOINT ["/usr/local/bin/aws-lambda-rie", "/var/task/bootstrap"]
CMD []

FROM runtime AS lambda-smoke
COPY --from=lambda-test-build /out/lambda.test /app/lambda.test
ENTRYPOINT ["/app/lambda.test", "-test.v", "-test.count=1", "-test.timeout=60s"]
