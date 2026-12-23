# Kubernetes agent runner chart 0.5.3

The chart defaults to Runner `v3.4.2` for workers, initialization containers
and the other Runner workloads. Install with `--version 0.5.3`. Update any
explicit image override to the qualified Runner `v3.4.2` image. Templates and
values are unchanged.

Finish or cancel runs that retain a saved OpenTofu plan before upgrading.
Plans from the previous bundled build require a replan. Native agents need an
execution catalogue update. See the [Runner 3.4.2 notes](v3.4.2.md).
