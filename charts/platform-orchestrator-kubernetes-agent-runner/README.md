# platform-orchestrator-kubernetes-agent-runner

The agent receives durable runner commands through outbound HTTPS. It never
needs inbound connectivity or NATS credentials.

## Simple mode

Create an Ed25519 identity Secret, then install the chart:

```bash
kubectl create secret generic runner-identity \
  --from-file=private-key.pem=runner_private_key.pem

helm install runner oci://ghcr.io/stellwerk-labs/charts/platform-orchestrator-kubernetes-agent-runner \
  --version 0.5.3 \
  --set platformOrchestrator.orgId=my-org \
  --set platformOrchestrator.runnerId=my-runner \
  --set gateway.url=https://api.example.com/runner-gateway \
  --set gateway.privateKeyExistingSecret=runner-identity
```

The matching public key must be registered in the Orchestrator's
`kubernetes-agent` runner configuration.

Chart `0.5.3` defaults to Runner `v3.4.2` through
`Chart.appVersion`. An explicit `image.repository` or `image.tag` remains an
operator override. Publish this chart only after qualifying the matching
published Runner image.

## Edge mode

Use an RWX-capable storage class because the agent-created Jobs and the outbox
flusher may run on different nodes:

```yaml
gateway:
  mode: edge
  url: https://api.example.com/runner-gateway
  privateKeyExistingSecret: runner-identity
outbox:
  enabled: true
  storageClassName: rwx-storage
  size: 5Gi
```

Install with `helm install runner ... -f edge-values.yaml`. Commands are
buffered centrally; the PVC buffers results and encrypted logs while HTTPS
connectivity is unavailable. Monitor PVC capacity and flusher errors.

## Air-gapped mode

Create the protected-side Secrets, then install with an explicit values file:

```bash
kubectl create secret generic runner-identity \
  --from-file=private-key.pem=runner_private_key.pem

kubectl create secret generic protected-gateway \
  --from-file=public-key.pem=runner_public_key.pem \
  --from-literal=runner-token-salt='<central RUNNER_TOKEN_SALT>' \
  --from-literal=receipt-key="$(openssl rand -base64 32)"

kubectl create secret generic protected-nats-credentials \
  --from-literal=token="$(openssl rand -base64 32)"
```

```yaml
platformOrchestrator:
  orgId: my-org
  runnerId: my-runner
gateway:
  mode: airgap
  privateKeyExistingSecret: runner-identity
protected-nats:
  enabled: true
  container:
    env:
      NATS_AUTH_TOKEN:
        valueFrom:
          secretKeyRef:
            name: protected-nats-credentials
            key: token
airgap:
  gatewaySecret: protected-gateway
  nats:
    existingSecret: protected-nats-credentials
```

The chart deploys a protected-side HTTPS gateway and broker. The central
`RUNNER_TOKEN_SALT` is sensitive authentication material and must cross the
boundary through an approved secret-transfer procedure. Configure the diode
relay resources separately for both directions. This mode is not qualified
with a physical diode by the chart test suite.

The bundled broker reuses its existing JetStream claim during the upgrade to
NATS 2.15.4. Configuration changes roll its Pod. The bootstrap Job uses the
Runner image to provision and update streams and buckets in place. If you had
overridden `protectedNatsBootstrap.image` or are retaining values with
`--reuse-values`, set it to the new Runner image or clear it for the default.
Operators who configured `protected-nats.container.image` explicitly must
update the image and digest together. Mirror the matching Runner image and the
new NATS digest when installing offline.

Native diode relays require `executionMode: native`, `platformOrchestrator.orgId`
and canonical nonzero `airgap.runnerUuid`. The existing Native branch derives the
`0-<UUID>` command/event routes and binds the central reverse importer to that
organization/UUID and the provisioned site verification key. Both Native exporter
durable names include that organization/UUID; remote durable names are unchanged. A supplied
`diode.commandSubject` must equal the derived route. Remote mode retains its trusted
legacy contract. See [Native diode ingress](../../docs/native-diode-ingress.md) for
required launch settings, central-only broker access, the existing-exporter
controlled cutover and the qualification limit.

## Native cost estimation

Set `native.pricingExistingSecret` to a dedicated Secret in the Native workload
namespace. Have the site operator provision its `api-key` item from the private
credential store and keep the credential in that Secret.

```bash
kubectl -n "$RUNNER_NAMESPACE" create secret generic runner-pricing \
  --from-file=api-key="$PRIVATE_PRICING_KEY_FILE"
```

```yaml
native:
  pricingExistingSecret: runner-pricing
```

In the runtime configuration and the separate storage initialization configuration
when used, set `cost.api_key_file` to the mounted path.

```json
{
  "cost": {
    "api_key_file": "/run/stellwerk/native/pricing/api-key"
  }
}
```

The existing non-root init container copies the selected item into a memory
volume as a regular owner-only file. The Runner mounts that volume read-only.
Keep the `pricing-source` and `pricing` volume names and their mount paths
reserved when supplying custom volumes.
Each Pod takes its own snapshot at initialization. Recreate workers through the
normal fenced `OnDelete` procedure when rotating the key.

For a separate `rollout-catalogue` export or `rollout-catalogue-update` Job,
reuse the worker Pod's pricing init container and mounts, or provision the same
regular owner-only file at the configured path under the same Runner UID. Use
the same Runner image and site configuration as the cohort. Keep any schema
owner credential in its existing separate operator custody. Follow the
[catalogue maintenance procedure](../../docs/native-rollout-catalogue-updates.md)
when enabling cost estimation on an existing Native cohort.

## Requirements

| Repository | Name | Version |
|------------|------|---------|
| https://nats-io.github.io/k8s/helm/charts/ | protected-nats(nats) | 2.15.4 |

## Values

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| affinity | object | `{}` |  |
| airgap.gatewaySecret | string | `""` |  |
| airgap.nats.authType | string | `"token"` |  |
| airgap.nats.caEnabled | bool | `false` |  |
| airgap.nats.caKey | string | `"ca.crt"` |  |
| airgap.nats.credentialsKey | string | `"creds"` |  |
| airgap.nats.existingSecret | string | `""` |  |
| airgap.nats.tokenKey | string | `"token"` |  |
| airgap.nats.url | string | `""` |  |
| airgap.publicKeyKey | string | `"public-key.pem"` |  |
| airgap.receiptKeyKey | string | `"receipt-key"` |  |
| airgap.runnerTokenSaltKey | string | `"runner-token-salt"` |  |
| airgap.runnerUuid | string | `""` |  |
| commonAnnotations | object | `{}` |  |
| commonLabels | object | `{}` |  |
| diode.commandSubject | string | `""` |  |
| diode.enabled | bool | `false` |  |
| diode.existingClaim | string | `""` |  |
| diode.role | string | `"protected"` |  |
| diode.signingKey | string | `"signing-key.pem"` |  |
| diode.signingKeyExistingSecret | string | `""` |  |
| diode.verificationKey | string | `"verification-key.pem"` |  |
| diode.verificationKeyExistingSecret | string | `""` |  |
| executionMode | string | `"remote"` |  |
| fullnameOverride | string | `""` |  |
| gateway.caExistingSecret | string | `""` |  |
| gateway.caKey | string | `"ca.crt"` |  |
| gateway.clientCertificateExistingSecret | string | `""` |  |
| gateway.clientCertificateKey | string | `"tls.crt"` |  |
| gateway.clientKeyKey | string | `"tls.key"` |  |
| gateway.jobCaExistingSecret | string | `""` |  |
| gateway.mode | string | `"simple"` |  |
| gateway.privateKeyExistingSecret | string | `""` |  |
| gateway.privateKeyKey | string | `"private-key.pem"` |  |
| gateway.url | string | `""` |  |
| image.pullPolicy | string | `"IfNotPresent"` |  |
| image.repository | string | `"ghcr.io/stellwerk-labs/platform-orchestrator-runner"` |  |
| image.tag | string | `""` | Overrides the image tag whose default is the chart appVersion. |
| imagePullSecrets | list | `[]` |  |
| jobsRbac.create | bool | `true` |  |
| jobsRbac.namespace | string | `""` |  |
| jobsRbac.serviceAccountName | string | `"kubernetes-runner-job"` |  |
| nameOverride | string | `""` |  |
| namespaceOverride | string | `""` |  |
| native.configExistingSecret | string | `""` |  |
| native.configKey | string | `"rollout.json"` |  |
| native.initialization.configExistingSecret | string | `""` |  |
| native.initialization.enabled | bool | `false` |  |
| native.initialization.privateFilesExistingSecret | string | `""` |  |
| native.pricingExistingSecret | string | `""` | Dedicated Secret whose api-key item is copied for Native cost estimation. |
| native.privateFilesExistingSecret | string | `""` |  |
| native.replicas | int | `2` |  |
| native.resources | object | `{"limits":{"memory":"1Gi"}}` | Overrides `resources` for native workers, which run OpenTofu in their own Pod. Large providers need more memory. |
| native.terminationGracePeriodSeconds | int | `86520` |  |
| nodeSelector | object | `{}` |  |
| outbox.accessModes[0] | string | `"ReadWriteMany"` |  |
| outbox.enabled | bool | `false` |  |
| outbox.size | string | `"1Gi"` |  |
| outbox.storageClassName | string | `""` |  |
| platformOrchestrator.extraEnvVars | list | `[]` |  |
| platformOrchestrator.logLevel | string | `"info"` |  |
| platformOrchestrator.orgId | string | `""` |  |
| platformOrchestrator.runnerId | string | `""` |  |
| podAnnotations | object | `{}` |  |
| podLabels | object | `{}` |  |
| podSecurityContext.fsGroup | int | `1000` |  |
| podSecurityContext.fsGroupChangePolicy | string | `"Always"` |  |
| podSecurityContext.runAsGroup | int | `1000` |  |
| podSecurityContext.runAsNonRoot | bool | `true` |  |
| podSecurityContext.runAsUser | int | `1000` |  |
| protected-nats.config.jetstream.enabled | bool | `true` |  |
| protected-nats.config.jetstream.fileStore.enabled | bool | `true` |  |
| protected-nats.config.jetstream.fileStore.pvc.enabled | bool | `true` |  |
| protected-nats.config.jetstream.fileStore.pvc.size | string | `"2Gi"` |  |
| protected-nats.config.merge.authorization.token | string | `"<< $NATS_AUTH_TOKEN >>"` |  |
| protected-nats.container.env.NATS_AUTH_TOKEN.valueFrom.secretKeyRef.key | string | `"token"` |  |
| protected-nats.container.env.NATS_AUTH_TOKEN.valueFrom.secretKeyRef.name | string | `""` |  |
| protected-nats.container.image.digest | string | `"sha256:0991889c3f87631b510ecdf0cd0a93cc119bd4107c07f992419a1bd9349c6f7f"` |  |
| protected-nats.container.image.repository | string | `"nats"` |  |
| protected-nats.container.image.tag | string | `"2.15.4-scratch"` |  |
| protected-nats.container.resources.limits.cpu | string | `"250m"` |  |
| protected-nats.container.resources.limits.memory | string | `"256Mi"` |  |
| protected-nats.container.resources.requests.cpu | string | `"25m"` |  |
| protected-nats.container.resources.requests.memory | string | `"64Mi"` |  |
| protected-nats.enabled | bool | `false` |  |
| protected-nats.natsBox.enabled | bool | `false` |  |
| protected-nats.podTemplate.configChecksumAnnotation | bool | `true` |  |
| protected-nats.reloader.enabled | bool | `false` |  |
| protectedNatsBootstrap.image | string | `""` | Runner image with the protected-nats-bootstrap command. Defaults to image.repository with the chart appVersion. |
| rbac.create | bool | `true` |  |
| replicaCount | int | `1` |  |
| resources.limits.cpu | string | `"0.250"` |  |
| resources.limits.memory | string | `"256Mi"` |  |
| resources.requests.cpu | string | `"0.025"` |  |
| resources.requests.memory | string | `"128Mi"` |  |
| securityContext.allowPrivilegeEscalation | bool | `false` |  |
| securityContext.capabilities.drop[0] | string | `"ALL"` |  |
| securityContext.readOnlyRootFilesystem | bool | `true` |  |
| securityContext.runAsNonRoot | bool | `true` |  |
| securityContext.runAsUser | int | `1000` |  |
| securityContext.seccompProfile.type | string | `"RuntimeDefault"` |  |
| serviceAccount.annotations | object | `{}` |  |
| serviceAccount.create | bool | `true` |  |
| serviceAccount.name | string | `""` |  |
| tolerations | list | `[]` |  |
| volumeMounts | list | `[]` |  |
| volumes | list | `[]` |  |
