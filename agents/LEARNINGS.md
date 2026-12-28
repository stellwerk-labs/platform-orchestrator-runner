# Learnings

## 2026-11-04: Component SDK and release identities

Shared SDK modules have independent versions. A combined CP/DP version statement
can become stale when only one adds an API. Verify each published module against
the actual application dependency closure.

A squash or merge changes source identity even when application bytes match the
candidate. Preserve the original candidate proof and explicitly bind the new
stable producer and consumer to the actual source, tree and tag.

## 2026-11-13: Infracost artifact qualification

Stripped Go executables can make govulncheck fall back to module-wide findings; retain symbols and distinguish actual symbol findings from unused-module advisories.
With trimpath, Go build metadata can omit ldflags, so validate exact debug/buildinfo settings and dependency identities, then test actual CLI version output separately.
Go overlays cannot replace files beneath GOMODCACHE; a dedicated authenticated private cache permits explicit dependency patches without changing shared sources or losing module identity.
Sensitive Terraform provider-region variables are outside planned resource masks; check configuration declarations and references before invoking the pricing client.
Some dependencies carry their complete copyright/licence notice inline rather than in a standalone LICENSE file; preserve the exact pinned header and full terms.

## Native pipeline source export

Keep the released application source and its public SDK contracts aligned; preserve existing compatibility exports.

## 2026-11-24: Runner chart release candidate

Run the actual workflow Bash when checking release arguments. A local `gh` argument recorder captures stable, RC and beta command lines without contacting GitHub.

## 2026-11-25: Pipeline RC documentation

Put availability guidance at feature entry points and keep operational limits explicit.
Customer guidance must avoid internal experiment history and private environment details.
For generated documentation, preserve notices in the source templates while retaining
dynamic schemas, examples and imports.

### Distribution aliases are not approved executable fixtures

Standard shell and echo paths can be final-component symlinks. A fixture which hashes their targets but supplies the aliases contradicts the regular-file execution contract. Retain already regular installed executables. When a final-component alias requires a copy, real shell bytes under their shell basename preserve behavior without a mock or an operating-system branch.

### Treat the chart default image as release metadata

A forward Runner candidate also needs an explicitly aligned chart appVersion, candidate version and installation examples. This changes version selection rather than Native activation or workload behavior.

### Match readiness to the endpoint the next operation needs

An official PostgreSQL image can briefly accept Unix-socket probes while initialization is still running. A TCP readiness probe distinguishes that temporary server from the final service without a fixed delay, retry expansion or database policy change. A growing integration suite also needs an aggregate allowance that includes all cases and deliberate deadline observations, while retaining their individual bounds.

### Align complete-suite qualification with candidate metadata

Qualify the full existing selector before reserving the forward candidate. Update the chart version, image default and installation examples together. Documentation edits alone do not change product qualification.

### Job-local tool setup does not cross workflow job boundaries

A tool installed in a separate backend job is absent from the unit job that runs the full PostgreSQL selector. Make that prerequisite explicit in each existing consuming job, using the same authenticated archive rather than skipping cases or substituting another executable.

### Prepare matched forward candidate metadata

Release metadata is separate from qualification setup. Advance installation examples and paired chart/image versions together while retaining the customer-facing behavior and recovery guidance.

## 2026-11-27: Corresponding-source hash chain

No tool writes the corresponding-source receipts. After changing a collector, `build-opentofu.sh` or either `*-corresponding-source.txt`, run `collect-licenses.sh` once (it fails at the final `noticecheck` but leaves both tarballs), check that amd64 and arm64 hash the same, update `correspondingSourceSHA256` in both `SOURCE.json` receipts, then the receipt hashes in `noticecheck/{opentofu,infracost}.go` and `validate-notices.sh`, plus the Infracost tarball hash there. Reproduce the published hashes from the unchanged base first to prove the host matches CI. The notice scripts need `go` 1.26.11 as the entry toolchain, as in CI: a manually installed Go 1.27.4 first on `PATH` makes `GOTOOLCHAIN=go1.27.4 go env GOROOT` point outside the module cache and `prepare-opentofu.sh` fails with `OpenTofu toolchain authentication differs`.

## 2026-11-27: Moving the Infracost pin

Infracost pins live in three layers: source/version strings, the receipt hashes (`PATCHES.json`, `infracost-source.json`) and a third copy of those receipt and corresponding-source hashes in `scripts/validate-notices.sh`; grep for the derived hashes, not only the version.
The corresponding-source archive hash depends only on the patched dependency tree, so compute it before fixing the receipt hash that embeds it.
`collect-licenses.sh` sorts with the caller's locale; run the notice tests under `C.UTF-8` like CI, an `en_US.UTF-8` shell fails the module-closure comparison.
The OpenTofu vendor gate pins an exact finding inventory; new database advisories against an unchanged official binary reject it without any source change.
govulncheck `v1.9.0` and `v1.10.0` binary mode label each package with the first module from a Go map whose path prefixes it (`internal/vulncheck/packages.go` `findModule`); any advisory on packages under nested modules, here GO-2026-6974 in otel, gets random labels and an unstable full-finding digest while advisories, counts and package/symbol tuples stay fixed.

## 2026-12-03: Postgres tests need a synchronous standby

The `TestPostgres` suite refuses a primary without `synchronous_standby_names`; a plain container fails at `InitializePostgres` with `storage_unavailable`. Source `scripts/prepare-ha-postgres.sh` after starting a primary as `scripts/test-rollout-ha-integration.sh` does. Its standby bootstrap assumes the image's `PGDATA` exists; the postgres 18 image moved it to a directory that does not, so use a 17 image (or the pinned digest) locally.

## Native chart baseline metadata (2026-12-04)

The protected NATS bootstrap Job name hashes the chart version, NATS config
and image. Align the chart version before rendering. Dropping whole fields or
normalizing resource names after rendering weakens the bootstrap comparison.
The frozen chart and rc.7 both lock the NATS chart at `2.14.0`.

## Dispatch workflow and candidate source (2026-12-04)

A newer publisher can check out a candidate with an older test wrapper. The
publisher can satisfy that wrapper's baseline contract without changing the
checkout or relaxing the original legacy resource comparison.

- Runner's recursive `prepare-integration-tests` Make forwards a caller-supplied build prefix to the image recipe. Image tagging, Compose preparation and test execution each have their own untouched commands.

## 2026-12-23: Moving the OpenTofu pin

Compare the `replace` directives of the new upstream `go.mod` first. A replacement by a directory with its own `go.mod` is missing from the Go module archive.
To check which dependency fixes are still needed, build the untouched upstream tag, run the pinned `govulncheck` on that binary, raise only the modules it names and compare the result with `scripts/opentofu-inputs/go.mod`.
The receipt hashes depend on each other. First finish the manifests, `build-opentofu.sh`, `opentofu-corresponding-source.txt` and `BUILD.json`, and set `opentofuBuildHash`, or the preparation step refuses. Then set `opentofuSourceHash` for the current `opentofu-source.json`, or the collector stops before it writes the archive. Last, put the reported archive hash into `correspondingSourceSHA256` and update `opentofuSourceHash` again. `validate-notices.sh` holds the same two receipt hashes.
An unchanged Infracost pin builds to the same bytes as the published image, on both architectures.
