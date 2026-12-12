# Kubernetes agent runner chart 0.5.1

The chart defaults to Runner `v3.4.1` for workers, initialization containers
and the other Runner workloads. Install with `--version 0.5.1`. Update any
explicit image override to the qualified Runner `v3.4.1` image.

Finish or cancel runs that retain a saved OpenTofu plan before upgrading.
Plans from the previous bundled build require a replan. See the
[Runner 3.4.1 notes](v3.4.1.md).
