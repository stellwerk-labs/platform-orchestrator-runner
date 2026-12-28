#!/bin/sh
set -eu

# This broker is private to this invocation. Never reuse a live or shared NATS URL.
image="${RESULT_DELIVERY_NATS_IMAGE:-nats@sha256:0991889c3f87631b510ecdf0cd0a93cc119bd4107c07f992419a1bd9349c6f7f}"
container=""
cleanup() {
    if [ -n "$container" ]; then
        docker rm --force "$container" >/dev/null
    fi
}
trap cleanup EXIT INT TERM

command -v tofu >/dev/null
container="$(docker run --detach --pull=never \
    --mount "type=bind,src=$PWD/integration-tests/nats-test.conf,dst=/runner-test-nats.conf,readonly" \
    --label com.stellwerk.test=result-delivery -p 127.0.0.1::4222 "$image" --config /runner-test-nats.conf)"
ready=0
for _ in 1 2 3 4 5 6 7 8 9 10; do
    if docker logs "$container" 2>&1 | grep -q 'Server is ready'; then
        ready=1
        break
    fi
    sleep 1
done
[ "$ready" = 1 ]

# The test runs the workspace Runner as a real process against a real apply.
mkdir -p integration-tests/.result-delivery
GOWORK=off go build -o integration-tests/.result-delivery/runner ./cmd/runner
NATS_TEST_URL="nats://$(docker port "$container" 4222/tcp)" \
    RUNNER_DELIVERY_TEST_BINARY="$PWD/integration-tests/.result-delivery/runner" \
    GOWORK=off go test -tags=integration ./integration-tests/resultdelivery -run '^TestResultDeliveryAfterApply$' -count=1 -timeout=150s -v
