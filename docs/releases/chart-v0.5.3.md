# Kubernetes agent runner chart 0.5.3

The chart defaults to Runner `v3.4.2` for workers, initialization containers
and the other Runner workloads. Install with `--version 0.5.3`. Update any
explicit image override to the qualified Runner `v3.4.2` image.

Native workers now have a memory limit of `1Gi` instead of `256Mi`. They run
OpenTofu in their own Pod, and with the old limit Kubernetes stopped them during
ordinary Deployments (`OOMKilled`). The Deployments continued after the restart,
but minutes later. The new value `native.resources` sets this limit and overrides
`resources`. If you have already raised `resources.limits.memory` for native
workers, set `native.resources.limits.memory` instead, at least as high as your
memory request. Raise it further if your modules use large providers. With
`--reuse-values`, Helm keeps the old limit, so set the new value yourself.

The optional protected broker uses NATS 2.15.4 and retains its JetStream volume.
Its bootstrap runs from the matching Runner image. Clear a retained
`protectedNatsBootstrap.image` override or point it at that Runner image
before upgrading. Mirror the pinned broker digest and new Runner image for
offline sites. The default installation no longer runs a standalone NATS
toolbox or reloader. A configuration change rolls the broker Pod. Take a
JetStream backup before upgrading. For clustered overrides, use NATS 2.14.7 or
later before moving to 2.15.4 and follow the
[NATS 2.15 upgrade guide](https://docs.nats.io/release-notes/upgrade-to-2.15).

Finish or cancel runs that retain a saved OpenTofu plan before upgrading.
Plans from the previous bundled build require a replan. Native agents need an
execution catalogue update. See the [Runner 3.4.2 notes](https://github.com/stellwerk-labs/platform-orchestrator-runner/blob/v3.4.2/docs/releases/v3.4.2.md).
