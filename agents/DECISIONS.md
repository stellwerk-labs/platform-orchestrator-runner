# Decisions

## 2026-11-04: Stable SDK compatibility notes

List the published CP and DP shared SDK versions separately: CP shared/v3
3.2.0 and DP shared/v3 3.1.0. Keep Runner application code, dependencies,
workflows, recovery limits and the release-scoped OpenTofu residual disclosure
unchanged. Preserve the immutable RC4 source and artifacts.

A normal stable PR creates a new main identity. Bind the stable tag, producer
and original consumer to that actual reviewed identity after landing; do not
substitute the RC source SHA or infer future artifact identities.

## 2026-11-13: Customer-owned Infracost pricing

Replace the embedded Pogi implementation completely with an optional standalone classic Infracost build.
Installation Admin supplies the customer pricing API key; enablement defaults to false, and no missing/failed estimate may block manual or Drift execution.
The child environment is constructed explicitly and the pricing key is stripped from Terraform/provider environments.
The local parser keeps plan data private and rejects sensitive provider-region variable inputs before any pricing request.

Pin upstream `v0.10.49`, source `40ad0ac9f247d883884cd0f60057367b4af3df08`, and identify our executable as `v0.10.49+stellwerk.1`.
The stock release links deprecated OpenPGP code; the selected private-cache build upgrades 8 existing Go x modules and makes 6 import substitutions plus 4 nil-config compatibility additions in 4 existing dependency files.
Authenticate module archives before those exact hash-guarded edits; preserve original module identities for actual binary scanning.
Current v2 changes hosted authentication and performs dashboard/telemetry calls, so it does not satisfy the pricing-key-only and pricing-only network contract.
Patch maintenance is an explicit build obligation, not an unmodified-vendor claim.

## Native pipeline source export

Prepare Native pipeline application changes as a source export with all product code, tests, documentation and release controls retained.

## 2026-11-24: Runner chart release candidate

Chart `0.5.0-rc.1` selects Runner `v3.4.0-rc.1` through `appVersion`. Tag-triggered GitHub releases derive `--prerelease` from the final chart version and keep `--latest=false`.

## 2026-11-25: Pipeline RC documentation

Mark Deployment Pipelines as an RC feature, separate from the current stable release.
Preserve direct Apply as the built-in default; publishing a recipe alone changes no default.
This documentation correction changes no runtime, schema, dependency or RC version
and does not invalidate the existing functional qualification.

### Use actual regular executables in protocol fixtures

Keep approved-tool validation strict about regular files and frozen digests. Retain an already regular installed shell; copy only a final-component shell symlink into the existing owned test directory under basename sh. This preserves real shell behavior, including multicall dispatch, without unnecessarily relocating system executables. Resolve the catalogue-only echo fixture before hashing it. Production execution and confinement policies remain unchanged.

### Align forward Runner and chart candidate metadata

A correction after a reserved application candidate receives a forward version. Keep the chart candidate and its default image version aligned with the corrected Runner. Preserve previous notes and tags.

### Check final PostgreSQL TCP readiness in the HA fixture

The HA bootstrap must wait for the final TCP server rather than the temporary Unix-only initialization server. Keep the existing bounded probe and cleanup, adding only its loopback host. Allow the existing cold OpenTofu setup and backend E2E outer steps 10 minutes each without changing the Native job cap, actual Go-test deadline or checkout. The complete PostgreSQL selector has a 15-minute aggregate in both existing callers, with 20 minutes for the complete HA workflow step. Production behavior and each internal deadline assertion remain unchanged.

### Preserve candidate source while forwarding qualification fixes

A selected release-fixture correction after a reserved candidate receives a forward application candidate. Keep the chart candidate and its default image version aligned, preserving previous source, notes and tags.

### Supply every real IaC tool to its consuming test job

The ordinary and release unit jobs run the same dual-tool PostgreSQL tests. Install the already checksum-pinned Terraform version beside the shipped OpenTofu and Infracost binaries in their existing private tool directory. Preserve real execution, assertions, source/runtime inputs and all existing release controls.

### Prepare matched forward candidate metadata

Reserve the forward application candidate only after selected source qualification succeeds. Keep the chart version and default Runner image aligned, preserving previous candidate notes and tags.

## 2026-11-26: Bounded deployment result retry without an outbox

Jobs without a gateway outbox retry their result for at most 2 minutes, from 1 to 15 seconds apart, on transport errors and 429/502/503/504. The gateway publishes the result under a stable message ID inside a 10 minute duplicate window and Data Plane applies a result event once, so a repeat after a lost response is harmless. A 403 stays final: a real denial must not be repeated, and the gateway should instead answer 503 when it cannot reach the Data Plane authority. The outbox keeps a single attempt because it must spool at once and its flusher already retries every 5 seconds.

## 2026-11-27: Drop DWARF and saved testdata from the Runner image

Build the Runner, OpenTofu and Infracost executables with `-w` (the Runner also with `-trimpath`) and never `-s`: binary govulncheck needs the symbol table for symbol-level results. The licence collectors delete `testdata/` directories from saved dependency source after `go-licenses save`; `go list -deps -f '{{.EmbedFiles}}'` showed no linked or embedded file under `testdata/` in the Runner, OpenTofu or Infracost graphs, so MPL-2.0 corresponding source stays complete. Upstream OpenTofu source in its archive keeps its `testdata/`. Jay accepted, on the RC line, that the new OpenTofu and Infracost bytes change the Native catalogue digest: Native sites upgrading from rc.5 run `rollout-catalogue-update`, which the rc.6 notes state. Infracost stays in the single Runner image; UPX, base image changes and removing git/openssh are out of scope.

## 2026-11-27: Stable Infracost v0.10.51 security patch

The v3.3.0 Infracost build links GO-2026-6974 (otel `v1.45.0`) and GO-2026-6278 (gorilla/websocket `v1.5.3`).
The release owner chose the newest upstream release `v0.10.51` (source `aa7176706bc8fed866c8280213ca44cea70954f9`, packaged as `v0.10.51+stellwerk.1`) over back-porting module bumps onto `v0.10.49`, and kept the private patch mechanism so the websocket fix still applies.
Upstream `v0.10.51` already carries otel `v1.47.0`; the effective module set adds only `golang.org/x/crypto` `v0.59.0` (6 companion x modules) and websocket `v1.5.4-0.20240701034025-d67f41855da4`.
The 4 patched dependency versions are unchanged upstream, so every before/after hash in `PATCHES.json` stays byte-identical.
Upstream replaced `go.mozilla.org/gopgagent` with `github.com/getsops/gopgagent` (ships a LICENSE) and dropped `github.com/jmespath/go-jmespath`, so both inline-licence declarations and their go-licenses ignores were removed; the fail-closed inline-licence check remains.
Remaining unfixable advisories are accepted only once they are enumerated exactly; the Infracost executable currently has none.

## 2026-11-27: Runner 3.3.1 OpenTofu 1.13.10 disposition

Official OpenTofu 1.13.2 gained GO-2026-6974 and GO-2026-6975 after the 3.3.0 review, so its exact inventory no longer matched.
The release owner chose the newest official patch release, 1.13.10, and accepted its remaining 14 advisories for `v3.3.1` and its RCs until upstream fixes them.
Against 1.13.2 the scanner SBOM changes only the main module and stdlib (Go `1.27.4`, which resolves GO-2026-6859); all 244 dependencies are unchanged.
The disposition stays exact-version scoped: `v3.3.0` and `v3.3.2` are refused, and the official signed artifacts stay mandatory instead of a vendor rebuild.
govulncheck's `findModule` labels a package with the first module from a Go map whose path prefixes it, so GO-2026-6974 records under nested otel modules got random labels and the full-finding digest was not reproducible.
The release owner approved hashing package and symbol records without module, version and fixed version while module-level records keep all three; this keeps every advisory bound to its module and fix and makes the gate deterministic across runs and architectures. The gate change gets a fresh review.

## 2026-12-01: Runner 3.3.1 merged into the 3.4.0 RC line, OpenTofu stays the remediation build

The RC line lacked the 3.3.1 security commit, so it could not merge into `main` cleanly; the merge brings it in.
OpenTofu stays the RC's own build `1.13.9-stellwerk.remediation.20261123.1`: its inputs already carry the fixes for the 14 advisories that 3.3.1 only accepts with the official 1.13.10 (`scripts/opentofu-inputs/go.mod`), and the official 1.13.10 adds 3 upstream bug fixes and no security fix beyond the Go toolchain the RC build already uses.
Moving the RC to the official 1.13.10 would reintroduce those advisories and need a new acceptance for 3.4.0, because the 3.3.1 disposition is exact-version scoped; rebasing the own build on 1.13.10 is not mechanical and was left for a later change.
Infracost follows `main` to `v0.10.51+stellwerk.1` instead of keeping back-ported module bumps on `v0.10.49`; this changes the Native catalogue digest of sites with cost estimation, so the next RC notes need the catalogue update step (`docs/native-rollout-catalogue-updates.md`).
Decided while merging and reported to the release owner the same day; his confirmation is pending.
Not run locally: the full image build and `artifact-integration` (in-Docker source builds over 5 minutes); hosted CI has to prove them.

## 2026-12-03: State guard step in the Native engine

The Data Plane may send `state_guard` (`step_id`, `recorded_resources`) on a direct apply or destroy; the local engine and reviewed, saved-plan and plan strategies refuse it. After preparation, a stage `state-guard` records the step: passed without touching the backend when nothing was recorded, otherwise after `init` plus `show -json` in a scratch directory with the request's own bundle and backend. An empty state (no resources, no root outputs) puts the rollout into the existing approval gate with a subject over the command digest, so approval, denial, cancellation and expiry behave as for reviewed pipelines. Kept separate from `Execute` on purpose: checking between `init` and the apply claim would save one `init` but move a hold into the function whose error mapping decides `apply_outcome_unknown`. The stage records its result once (a re-run after a restart must not reset an approval), exists only in commands that carry the field (in-flight rollouts replay unchanged), and the direct apply returns at once for a stopped rollout. The engine does not check its own capability list for the guard: `state.guard.v1` is the registration's statement for the Data Plane, kept in the site configuration so the exported catalogue carries it. After the final review: a `state_guard` without `recorded_resources` is refused instead of reading as "nothing recorded" (`*bool`), the stage checks the phase before touching the backend, and `step_id` stays on the wire although the builtin always names it `state-guard`: recipes may name the step, and adding a field later would meet strict decoding on agents in the field.

## Native chart verification in CI (2026-12-04)

Normal CI, the Runner image release gate and standalone chart publication run
one native chart suite against their own candidate checkout. Compare legacy
renders against the pre-native parent `d583b84c8a47d6778729178ec6ef6578506d1bc3`.
Align only `version` and `appVersion` in a temporary chart so the comparison
includes complete resource names, labels and specs. Confirm the native worker
image uses the candidate `appVersion` separately.

## Native chart checks for dispatch candidates (2026-12-04)

The publisher owns the frozen chart baseline because a dispatch selects the
candidate's source independently of the workflow revision. Stage the fixed
pre-native source with its own NATS lock, use Helm packaging to align release
metadata, and give the candidate's existing wrapper the extracted chart. Check
the rendered native worker and init images against the candidate appVersion.

- Runner integration tests can supply `RUNNER_IMAGE_BUILD_PREFIX` for the one local `buildx build --load` recipe. The release rehearsal owns retries, deadlines and logs. Hosted CI and ordinary Make keep their existing Docker invocations.

## 2026-12-23: OpenTofu 1.13.13 keeps the upstream go-getter copy

OpenTofu 1.13.12 and later build go-getter `v1.8.10` from a copy in `go-vendor/go-getter`, through a `replace` directive. The copy has its own `go.mod`, so the Go module archive that `noticecheck prepare-opentofu` authenticates does not contain it, and the build fails. The copy holds 56 files of the go-getter release, unchanged except for `go.mod`, which is emptied of requirements. The rest of the release is tests, a command and documentation. We restore the whole release.
The preparation step now downloads the go-getter release from the Go module proxy, checks it against the checksum database and the build receipt, and places it at the path OpenTofu expects, with the upstream `go.mod` of the copy from `scripts/opentofu-inputs/go-vendor/go-getter/`.
The alternative was to drop the `replace` and require go-getter `v1.8.10` directly. It needs no script change, but it raises about 30 more modules, including the AWS and Google storage clients that the S3 and GCS state backends use. Upstream avoided that in a patch release for the same reason, and no test here covers those backends.
Consequence: scanners see go-getter as a local directory without a version, so later go-getter advisories do not show up in an image scan. Check go-getter by hand when OpenTofu moves. Go back to the plain module archive once upstream drops `go-vendor`.
None of the dependency fixes from Runner 3.4.1 could be dropped: applied to the 1.13.13 manifest, the fixed versions that `govulncheck` asks for resolve to exactly the module set of 3.4.1.

## 2026-12-23: Minimum versions for fixed Alpine packages

The final image names minimum versions for BusyBox, OpenSSL and zlib in its existing `apk add`. No Alpine base image tag carries the fixes yet. A plain `apk upgrade` would take whatever a mirror offers and could silently ship the old packages. Exact versions would break the build as soon as Alpine replaces a package revision, because its repository keeps only the newest one. `alpine-release` and `apk-tools` stay at the base image versions, since no finding needs them.

## 2026-12-23: Memory limit of the agent chart

Native workers get `1Gi` through `native.resources`. On an amd64 cluster, native workers with `256Mi` were `OOMKilled` with Runner 3.4.1 and 3.4.2, with one run at a time and a module without a provider. With `1Gi` the peak was 413 Mi. A worker keeps about 290 Mi afterwards and did not grow over 8 more runs.
The shared `resources` stay unchanged, because the other agents do not run OpenTofu and their rendered output is frozen by a test. The request stays at `128Mi`, so no Pod needs a larger node. Large providers were not measured.
