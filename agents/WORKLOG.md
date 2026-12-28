# Work log

## 2026-11-04: Stable Runner SDK notes

Corrected the CP shared SDK version in the stable 3.2.0 notes and distinguished
it from the unchanged DP and IAM SDK versions. Added these three agent notes.
No application, dependency, workflow, recovery-policy or vendor-policy change.

Validation for this notes-only successor uses scoped Markdown formatting,
release-contract tests, diff checks and a strict new-commit scan. Exact source,
parity and signature receipts are retained in the release coordinator's private
evidence. This does not qualify a new application artifact or publish a release.

## 2026-11-13: Infracost replacement, local qualification

Removed Pogi source, projection/vendor machinery, offline catalogue policy and notices.
Added disabled-by-default customer-key plumbing, isolated best-effort estimator process and shared manual/Drift logging; credentials cannot reach Terraform/provider children.
Real OpenTofu boundaries and real Infracost GraphQL/privacy/failure/cancellation tests passed, including a sensitive provider-region no-request regression.
The fresh application clean-code review passed with zero prescribed complexity findings.
Both actual Linux target executables pass symbol-aware vulnerability scanning; the full production notice/target/tamper pipeline passes 7 tests, including corresponding-source delivery.
Generation, 160 ordinary unit tests (1 existing optional NATS skip), vet, full pinned lint and the prescribed complexity gates pass.
The unrelated baseline lint cleanup is separately committed as 83edb33; this feature does not change the OpenTofu release-scoped security hold.
See DECISIONS.md and LEARNINGS.md for the selected architecture and artifact lessons.


## 2026-11-13: Public Runner source preparation

Removed the private installation identifier from the 3.3.0 residual-risk disposition before public source qualification. The accepted version family, exact binaries, advisory inventory and unresolved applicability remain unchanged. No workflow or application behavior changed.

## Native pipeline source export

Prepared the Native pipeline application source export. Public artifact publication and hosted qualification are separate release steps.

## 2026-11-24: Bound Native reverse transport

Bound Native reverse imports to the configured organization and runner identity before attachment, ledger or publish effects. Native control results enforce the same 8 KiB envelope limit as their consumers. Helm routes and exporter consumers use the bound identity; the documented cutover preserves queued data.
Focused real-NATS regression checks, the ordinary unit suite, vet, lint and Helm template checks passed. Independent source reviews passed. Updated image qualification and public publication remain separate steps.

## 2026-11-24: Runner chart release candidate

Prepared chart `0.5.0-rc.1` metadata, packaged README, tag notes and the conditional GitHub prerelease argument. The local release contracts, chart metadata, Helm render and package checks passed with Bash `5.3.20` and Helm `4.3.2`. The hosted producer pins Helm `4.3.0`; its publication checks remain separate. The unchanged Go native wrapper was not rerun.

## 2026-11-25: Pipeline RC documentation

Prepared customer-facing RC availability and deployment-default guidance without
runtime, schema, dependency or version changes. Focused documentation checks cover
text, links, file hashes and applicable generator templates; the full functional
suite was not rerun because the qualified application code is unchanged.
See DECISIONS.md and LEARNINGS.md for scope and documentation maintenance guidance.

### Correct regular-file test fixtures

Updated the existing protocol fixture to retain an installed regular shell or privately copy a final-component shell alias, and the catalogue secrecy fixture to use the canonical echo path. Existing protocol, digest, confinement, cancellation and private-environment assertions are retained. No production, dependency, workflow or runtime behavior changes. See DECISIONS.md and LEARNINGS.md.

### Prepare Runner and chart RC2 metadata

Prepared forward application and chart candidate notes, README references and chart version/appVersion for the reviewed portable test fixtures. Existing candidate notes, runtime, dependencies, templates and activation defaults remain unchanged.

### Correct the HA bootstrap endpoint

Prepared the existing HA PostgreSQL probe with an explicit loopback TCP host and changed only the existing cold OpenTofu setup and backend E2E outer allowances from 5 to 10 minutes. Aligned the complete PostgreSQL selector to a 15-minute aggregate in the script and standalone Make target, and both complete HA workflow steps to 20 minutes. Application code, dependencies, runtime security and individual deadline assertions are unchanged. A real initialization-barrier regression and the full existing HA target are required before source signing.

### Prepare Runner and chart RC3 metadata

Prepared forward application and chart notes, README references and chart version/appVersion for the reviewed readiness and qualification-budget corrections. Existing notes, application code, dependencies, workload templates and activation defaults remain unchanged.

### Prepare the missing Terraform unit-job prerequisite

Prepared only the existing checksum-pinned Terraform installation in the two consuming unit-job tool steps and these generic notes. Production code, dependencies, tests, limits, filters, runtime packaging and previous candidates remain unchanged. Actual Linux full-selector qualification remains required before forward candidate tagging and publication.

### Prepare matched forward candidate metadata

Prepared Runner and chart RC4 notes, README references and chart version/appVersion as a separate metadata change. Existing candidate notes, application code, dependencies, templates, security and activation defaults remain unchanged. Application and publication are still pending.

## 2026-11-26: Retry the deployment result without an outbox

Deployment Jobs on the no-outbox path (chart `simple` and `airgap` modes, DP-direct Jobs) posted their result once, so a gateway restart lost it and the deployment never finished. `Client.PostResultsRetrying` repeats transport errors and 429/502/503/504 with backoff from 1s to 15s for at most 2 minutes; other statuses stay final. The gateway publishes results under a stable message ID with a 10 minute duplicate window and DP applies each result event once, so repeats are harmless. `PostResults` stays single-shot for the outbox, which must spool at once. The integration harness also restarts and waits for the gateway after the kind node joins the compose network.

## 2026-11-26: Open chart pod metadata and placement maps

The values schema closed `podAnnotations`, `podLabels`, `nodeSelector` and `affinity` with `additionalProperties: false` and no properties, so any user entry failed `helm install` in every published chart. The three Kubernetes string maps now accept string values and `affinity` accepts any object. `scripts/chart-pod-placement_test.sh` renders both the agent Deployment and the native worker StatefulSet with all four values and rejects a non-string annotation; both chart validation jobs run it.

### Prepare Runner and chart RC5 metadata

Prepared Runner and chart RC5 notes, README references and chart version/appVersion as a separate metadata change on top of the gateway result retry, its harness wait, the clean-order fix and the chart schema fix. Earlier candidate notes, dependencies and activation defaults remain unchanged.

## 2026-11-27: Smaller Runner image for 3.4.0-rc.6

Built the Runner, OpenTofu and Infracost executables with `-w` (Runner also `-trimpath`) and dropped saved `testdata/` from the three licence collectors after proving no linked package embeds from it. Re-bootstrapped the corresponding-source hash chain (see LEARNINGS 2026-11-27) and amended both availability texts. Compressed image 175 to 106 MiB (arm64) and 187 to 114 MiB (amd64). Drafted `docs/releases/v3.4.0-rc.6.md` with the Native catalogue update step (DECISIONS 2026-11-27). Version metadata is not bumped yet.

### Prepare Runner and chart RC6 metadata

Prepared Runner and chart RC6 notes, README references and chart version/appVersion as a separate metadata change on top of the smaller image and the stripped-executable refusal in the binary scan. Earlier candidate notes, dependencies and activation defaults remain unchanged.

## 2026-11-27: Stable Infracost v0.10.51 patch, local preparation

Moved the pinned source, archive hash, build label and every receipt/validator hash to Infracost `v0.10.51`; regenerated the effective module inputs with `go get` only (x/crypto `v0.59.0`, websocket fix) and kept the 4 OpenPGP file patches unchanged.
Both linux executables build and scan with zero findings at any level; the notice pipeline passes 7 tests and the real Infracost boundary tests pass against the new binary.
See DECISIONS.md and LEARNINGS.md (2026-11-27).

## 2026-11-27: Runner 3.3.1 OpenTofu 1.13.10, local preparation

Moved the official engine pin, notice receipt, notice fixtures and state-version expectation to OpenTofu 1.13.10, verified against its signed `SHA256SUMS`.
Scoped the vendor disposition, CI release argument and release tests to `v3.3.1`, captured the 1.13.10 scanner fixtures and wrote the 3.3.1 release and residual notes.
The vendor digest now ignores the scanner's random module labels on package/symbol records; repeated live scans and repeated security/final builds are accepted deterministically.
See DECISIONS.md and LEARNINGS.md (2026-11-27).

## 2026-11-27: Chart 0.4.1 with Runner 3.3.1

Bumped the chart to `0.4.1` with `appVersion` `v3.3.1` in the same change as the Runner patch, as `v3.2.0` and `chart-v0.4.0` shared one commit; the chart was still on `v3.2.0` because 3.3.0 shipped without a chart bump.
Templates and values are unchanged since `chart-v0.4.0`; the chart README is hand-maintained (helm-docs output would drop the prose), so only its three version mentions moved.
`chart-v0.4.1` is tagged on the merge commit after the `v3.3.1` image is published.

## 2026-12-03: State guard step

`StateEmpty` on the local runner and executor, the `state_guard` command field, validation, the `state-guard` stage with the approval-gate hold, its stage deadline and gate timeout, and the stopped-rollout return in the direct apply. Tests: a unit test for the emptiness rule on real `show -json` shapes, a unit test for where the field is accepted, and Postgres integration tests with real OpenTofu for hold then approve, hold then deny without apply or second `init`, no state read when nothing was recorded, and a pass on a state with resources. Every new assertion was shown to fail with its code mutated. Docs: packaging guide section and `state.guard.v1` in the native examples. Hardening after the final review in `742341c` (missing fact refused, phase checked first, re-run while held pinned by a test, subject derivation asserted). The full `TestPostgres` suite passes on a synchronously replicated PostgreSQL, and the Data Plane's end-to-end suite passes with an image carrying this branch. See DECISIONS.md.

## Runner native chart CI (2026-12-04)

Wired the existing native chart suite into normal CI and both publishers.
Updated the packaging guide to the published rc.7 component set and image
selection. On arm64, Go `1.26.11` and Helm `4.3.0` passed the native suite, the
existing chart checks, Helm lint and actual rc.7 image rendering. Changing the
bootstrap Job spec or the native image default makes the respective check fail.
ShellCheck, workflow YAML checks and whitespace checks passed. The hosted jobs
remain unexecuted. See Decisions and Learnings for the frozen fixture contract.

## Runner native chart release compatibility (2026-12-04)

Replayed the exact publisher shell step with Go `1.26.11` and Helm `4.3.0` on
both the older `2584035` wrapper and the new `4312676` wrapper. All 4 legacy
render comparisons and the rc.7 default image check passed. The older source
still rejects a changed airgap bootstrap Job. Changing both older native
images to rc.1 passes their equality assertion but fails the publisher's
appVersion check. The release guard suite passed 15 tests, and ShellCheck,
workflow dependency assertions, and whitespace checks passed. See Decisions
and Learnings for the workflow and candidate boundary.

- Added the optional Runner local image-build wrapper entry point. Compared default and prefixed recursive `make -n test-integration` output with the same candidate version. See DECISIONS and LEARNINGS.

## 2026-12-23: Runner 3.4.2 security patch, local preparation

Moved the OpenTofu build to 1.13.13 with the restored go-getter copy, set minimum versions for the fixed Alpine packages in the final image, and prepared the Runner 3.4.2 and chart 0.5.3 notes and version references. Go toolchains, Runner modules and Infracost needed no change. See DECISIONS.md and LEARNINGS.md (2026-12-23).

## 2026-12-25: Storage init without the maintenance database

`rollout-storage-init` hands DBOS the worker's own connection pool. With a DSN, DBOS first connects to the database `postgres` to create a missing database, and CloudNativePG 1.31 refuses that to every role but the owner. Found by the release rehearsal on a new Cluster, not on an existing site, because old Clusters keep their rights. New test `TestPostgresInitializesWithoutMaintenanceDatabase` fails with the old code.
