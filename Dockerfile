FROM golang:1.27 AS builder
ARG GOOS
ARG GOARCH
ARG APP_NAME

WORKDIR /app

RUN --mount=type=cache,target=/go/pkg/mod/ \
    --mount=type=bind,source=go.sum,target=go.sum \
    --mount=type=bind,source=go.mod,target=go.mod \
    go mod download

# Lint
FROM builder AS lint-internal
COPY --from=golangci/golangci-lint:v2.16.0 /usr/bin/golangci-lint /usr/bin/golangci-lint
RUN --mount=type=cache,target=/go/pkg/mod/ \
    --mount=type=bind,target=. \
    golangci-lint run

## Export the lint results only
FROM scratch AS lint
COPY --from=lint-internal /app /

# Test
FROM builder AS test-internal
RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/go/pkg/mod/ \
    --mount=type=bind,target=. \
    scripts/test.sh

# Test examples
FROM builder AS test-examples
RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/go/pkg/mod/ \
    --mount=type=bind,target=. \
    go run internal/main.go run ./examples/**/*/kaptest.yaml

## Export the test results only
FROM scratch AS test
COPY --from=test-internal /app /

# Build the binary
FROM builder AS build
RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/go/pkg/mod/ \
    --mount=type=bind,target=.,rw \
    scripts/build-engines.sh ${GOOS:-linux}/${GOARCH:-amd64} && \
    CGO_ENABLED=0 GOOS=${GOOS:-linux} GOARCH=${GOARCH:-amd64} go build -a -tags embed_engines -o /${APP_NAME:-kaptest} ./internal/main.go

FROM scratch AS export-binary
ARG APP_NAME
COPY --from=build /${APP_NAME:-kaptest} /

FROM builder AS credits
ARG GOCREDITS_VERSION
RUN set -x && \
    go install github.com/Songmu/gocredits/cmd/gocredits@${GOCREDITS_VERSION}
# gocredits lists the modules found in the module cache, so start with an empty one to get the same result everywhere.
RUN --mount=type=tmpfs,target=/go/pkg/mod/ \
    --mount=type=bind,target=/src \
    set -x && \
    go -C /src mod download && \
    for mod in /src/mods/*.mod; do go -C /src mod download -modfile="$mod" || exit 1; done && \
    LC_ALL=C sort -u /src/go.sum /src/mods/*.sum >go.sum && \
    ls -alh /go/pkg/mod/github.com && \
    gocredits -skip-missing . >/CREDITS

FROM scratch AS export-credits
COPY --from=credits /CREDITS /
