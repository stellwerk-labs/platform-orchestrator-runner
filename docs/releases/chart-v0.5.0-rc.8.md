# Kubernetes agent runner chart 0.5.0-rc.8

This chart defaults to Runner `v3.4.0-rc.8` when `image.tag` is empty.
Install with `--version 0.5.0-rc.8` after that image is qualified.
Templates, values and storage behavior are unchanged from
[0.5.0-rc.7](chart-v0.5.0-rc.7.md).

For native mode, follow the capability and execution catalogue upgrade in
[Runner 3.4.0-rc.8](v3.4.0-rc.8.md) before selecting manifest-validation or
HTTP steps. Upgrading the image alone does not update a registered catalogue.
The existing job Runner retirement and Progressive Rollout upgrade restrictions
still apply.

Use the coordinated candidate set: IAM `2.9.0-rc.4`, Control Plane
`4.2.0-rc.4`, Data Plane `4.5.0-rc.6`, Runner `3.4.0-rc.8`, Console
`1.8.0-rc.5` and octl `2.6.0-rc.3`. Use Core chart `0.13.0-rc.2` once its published image pins match this
server set; agent chart `0.5.0-rc.8` selects the matching Runner.
