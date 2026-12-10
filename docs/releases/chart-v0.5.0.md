# Kubernetes agent runner chart 0.5.0

This chart uses Runner `v3.4.0` by default. Keep the stable default or pin the
qualified image digest explicitly for both the worker and its initialization
container. Install with `--version 0.5.0`.

For native mode, follow the execution catalogue upgrade in the
[Runner 3.4.0 notes](v3.4.0.md). Upgrade the gateway and agents before selecting
manifest-validation or HTTP pipeline steps. Keep the existing worker journal,
transport configuration and enrolled identity during an upgrade.

Coordinate the agent update with the Core chart release. Finish or cancel
running Progressive Rollouts before the upgrade or job Runner retirement.
Review retained state and pending work before removing old job Runner workloads.
