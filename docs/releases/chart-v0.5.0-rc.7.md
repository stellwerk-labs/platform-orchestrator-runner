# Kubernetes agent runner chart 0.5.0-rc.7

This Helm release candidate defaults to Runner `v3.4.0-rc.7` when
`image.tag` is empty. Install the chart with `--version 0.5.0-rc.7`.
Use the coordinated compatible backend release candidates for Native mode.

Templates and values are unchanged from `0.5.0-rc.6`; only the default image
moves to `v3.4.0-rc.7`. Native sites that use cost estimation update their
execution catalogue during the upgrade, as the
[Runner 3.4.0-rc.7 notes](v3.4.0-rc.7.md) describe. Native agents keep
`pipeline.recipe.v1` in their `capabilities`.

Once an installation retires job Runners with Data Plane 4.5.0-rc.5, the Data
Plane sends no new Deployments to the remote Job mode. Hand every Environment
over to a native agent first, wait until no job Runner Deployment may still
run, then uninstall the remote Job workloads. The Runner 3.4.0-rc.7 notes name
the step required for Progressive Rollouts before the upgrade.
