FROM alpine:3.23.7@sha256:eaa20f3de212fa5cda0c64dc715b55ce28619928536d0d2a97ec1a922c1edce8 AS legacy-tofu

RUN apk --no-cache add curl gpg gpg-agent

RUN curl --proto '=https' --tlsv1.2 -fsSL \
    https://raw.githubusercontent.com/opentofu/get.opentofu.org/3d354dfa62d9a36f33df16cdd6bb506ace1e6e2e/static/install-opentofu.sh \
    -o install-opentofu.sh \
    && echo 'e4e899ae7bd86241fd17ad99e9d32f5b2d20a11b1a40d088acabb6e06dba49c5  install-opentofu.sh' | sha256sum -c - \
    && chmod +x ./install-opentofu.sh
RUN set -eu; \
    export GNUPGHOME="$(mktemp -d)"; \
    trap 'status=$?; trap - EXIT; gpgconf --homedir "$GNUPGHOME" --kill all || status=1; rm -rf "$GNUPGHOME" || status=1; exit "$status"' EXIT; \
    ./install-opentofu.sh --install-method standalone --opentofu-version 1.13.2 \
    --gpg-key-id E3E6E43D84CB852EADB0051D0C0AF313E5FD9F80 \
    --install-path /legacy --symlink-path -

FROM --platform=$BUILDPLATFORM golang:1.26.12-alpine3.24@sha256:f473c015711368d851c672cbbffac9492ca04923772cac4ca142e41a1c18f183 AS builder

WORKDIR /app

ENV CGO_ENABLED=0 GOOS=linux GOWORK=off

COPY . .
RUN sh scripts/install-go-licenses.sh /usr/local/bin

ARG TARGETARCH
# -w drops only DWARF. Never add -s: check-go-security.sh binary needs symbols.
RUN --mount=target=. \
    --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    GOARCH="$TARGETARCH" go build -trimpath -ldflags=-w -o /opt/runner/runner ./cmd/runner

FROM --platform=$BUILDPLATFORM golang:1.26.12-alpine3.24@sha256:f473c015711368d851c672cbbffac9492ca04923772cac4ca142e41a1c18f183 AS tofu

WORKDIR /app
COPY . .
ARG TARGETARCH
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    sh scripts/prepare-opentofu.sh /opentofu-build
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    sh scripts/build-opentofu.sh /opentofu-build/source /tofu "$TARGETARCH"

FROM scratch AS tofu-test-export
COPY --from=tofu /tofu /tofu

FROM builder AS infracost

RUN apk add --no-cache curl
RUN sh /app/scripts/prepare-infracost.sh /infracost-source
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    GOTOOLCHAIN=local GOMAXPROCS=2 go run -p=2 ./scripts/noticecheck prepare-infracost /infracost-build /infracost-source /app
WORKDIR /infracost-build/source
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    sh /app/scripts/build-infracost.sh /infracost-build/source /opt/infracost/infracost "$TARGETARCH"

FROM tofu-test-export AS pipeline-test-export

COPY --from=infracost /opt/infracost/infracost /infracost

FROM infracost AS security

WORKDIR /app

ENV INFRACOST_SOURCE_DIR=/infracost-source INFRACOST_BINARY=/opt/infracost/infracost INFRACOST_BUILD_DIR=/infracost-build OPENTOFU_BUILD_DIR=/opentofu-build OPENTOFU_BINARY=/opt/runner/tofu
COPY --from=tofu /tofu /opt/runner/tofu
COPY --from=tofu /opentofu-build /opentofu-build
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    sh scripts/check-go-security.sh binary /opt/runner/runner \
    && sh scripts/check-go-security.sh binary /opt/infracost/infracost \
    && sh scripts/check-go-security.sh binary /opt/runner/tofu \
    && export OPENTOFU_GO="$(GOTOOLCHAIN=go1.27.5 go env GOROOT)/bin/go" \
    && GOARCH="$TARGETARCH" sh scripts/collect-licenses.sh /opt/licenses ./cmd/runner

FROM builder AS artifact-test-builder

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    GOARCH="$TARGETARCH" go test -tags=integration -c -o /opt/runner/artifact-tests ./internal/runner

FROM alpine:3.23.7@sha256:eaa20f3de212fa5cda0c64dc715b55ce28619928536d0d2a97ec1a922c1edce8 AS artifact-integration

RUN apk add --no-cache git
COPY --from=artifact-test-builder /opt/runner/artifact-tests /opt/runner/artifact-tests
COPY --from=tofu /tofu /usr/local/bin/tofu
COPY --from=legacy-tofu /legacy/tofu /opt/runner/legacy-tofu
COPY --from=infracost /opt/infracost/infracost /opt/runner/infracost
RUN --network=none /usr/local/bin/tofu version && /usr/local/bin/tofu version -json
RUN --network=none /opt/runner/artifact-tests -test.run '^TestInfracost' -test.v
RUN --network=none IAC_LEGACY_BINARY=/opt/runner/legacy-tofu \
    /opt/runner/artifact-tests -test.run '^TestArtifactExecutionPreservesLegacyHistory$' -test.v
RUN --network=none IAC_TEST_BINARIES=tofu \
    /opt/runner/artifact-tests -test.run '^TestObservationHTTPBackendLocksCancellationAndNoStateWrites$' -test.v

FROM alpine:3.23.7@sha256:eaa20f3de212fa5cda0c64dc715b55ce28619928536d0d2a97ec1a922c1edce8 AS final

LABEL org.opencontainers.image.source="https://github.com/stellwerk-labs/platform-orchestrator-runner"

# The base image still ships vulnerable versions of these packages. The minimum versions make the build fail
# instead of using those. Drop the minimums once the pinned base image includes the fixes.
RUN apk add --no-cache git openssh-client \
    'busybox>=1.37.0-r34' 'libcrypto3>=3.5.10-r0' 'libssl3>=3.5.10-r0' 'zlib>=1.4-r0'

ARG NOBODY_UID=65534
ARG NOBODY_GID=65534

WORKDIR /opt/runner
# Precreate and chown number of local cache paths that are commonly written to by Terraform providers for example, the
# Helm provider uses .cache. For security, the customer may run with readOnlyRootFileSystem and mount emptyDir to these
# locations via the runner configuration.
RUN mkdir /.cache /.config /.local /opt/runner/tofu
RUN chown ${NOBODY_UID}:${NOBODY_GID} /.cache /.config /.local /opt/runner/tofu

USER ${NOBODY_UID}
COPY --chown=${NOBODY_UID}:${NOBODY_GID} --from=security /opt/runner/runner /opt/runner/runner
COPY --chown=${NOBODY_UID}:${NOBODY_GID} --from=security /opt/runner/tofu /usr/local/bin/tofu
COPY --from=security /opt/infracost/infracost /opt/runner/infracost
COPY --chown=${NOBODY_UID}:${NOBODY_GID} --from=security /opt/licenses /licenses
RUN --mount=type=bind,source=scripts/validate-notices.sh,target=/tmp/validate-notices.sh,readonly \
    sh /tmp/validate-notices.sh /licenses
ENTRYPOINT ["/opt/runner/runner"]
