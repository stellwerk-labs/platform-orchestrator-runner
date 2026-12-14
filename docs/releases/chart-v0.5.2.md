# Kubernetes agent runner chart 0.5.2

Native operators can reference a dedicated pricing credential Secret with
`native.pricingExistingSecret`. The chart's existing non-root init container
copies its `api-key` item into a private, memory-backed file for Native workers
and storage initialization Jobs. The Runner sees that file through a read-only
mount. See the [chart instructions](../../charts/platform-orchestrator-kubernetes-agent-runner/README.md#native-cost-estimation)
for the configuration path and catalogue Job requirements.

Install with `--version 0.5.2`. This chart uses the existing Runner `v3.4.1`
image. Leave the new value empty to retain the current workload configuration.
