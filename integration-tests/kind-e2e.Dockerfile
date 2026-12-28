ARG BASE_IMAGE
FROM ${BASE_IMAGE}

COPY --chown=65534:65534 integration-tests/.kind-e2e/runner /opt/runner/runner
