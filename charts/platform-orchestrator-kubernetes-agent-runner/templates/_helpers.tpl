{{/*
Expand the name of the chart.
*/}}
{{- define "platform-orchestrator-kubernetes-agent-runner.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Create a default fully qualified app name.
We truncate at 63 chars because some Kubernetes name fields are limited to this (by the DNS naming spec).
If release name contains chart name it will be used as a full name.
*/}}
{{- define "platform-orchestrator-kubernetes-agent-runner.fullname" -}}
{{- if .Values.fullnameOverride }}
{{- .Values.fullnameOverride | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- $name := default .Chart.Name .Values.nameOverride }}
{{- if contains $name .Release.Name }}
{{- .Release.Name | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- printf "%s-%s" .Release.Name $name | trunc 63 | trimSuffix "-" }}
{{- end }}
{{- end }}
{{- end }}

{{/*
Create chart name and version as used by the chart label.
*/}}
{{- define "platform-orchestrator-kubernetes-agent-runner.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Common labels
*/}}
{{- define "platform-orchestrator-kubernetes-agent-runner.labels" -}}
helm.sh/chart: {{ include "platform-orchestrator-kubernetes-agent-runner.chart" . }}
{{ include "platform-orchestrator-kubernetes-agent-runner.selectorLabels" . }}
{{- if .Chart.AppVersion }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
{{- end }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{/*
Selector labels
*/}}
{{- define "platform-orchestrator-kubernetes-agent-runner.selectorLabels" -}}
app.kubernetes.io/name: {{ include "platform-orchestrator-kubernetes-agent-runner.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{/*
Create the name of the service account to use
*/}}
{{- define "platform-orchestrator-kubernetes-agent-runner.serviceAccountName" -}}
{{- if .Values.serviceAccount.create }}
{{- default (include "platform-orchestrator-kubernetes-agent-runner.fullname" .) .Values.serviceAccount.name }}
{{- else }}
{{- default "default" .Values.serviceAccount.name }}
{{- end }}
{{- end }}


{{/*
Allow the release namespace to be overridden for multi-namespace deployments in combined charts.
*/}}
{{- define "platform-orchestrator-kubernetes-agent-runner.namespace" -}}
{{- default .Release.Namespace .Values.namespaceOverride | trunc 63 | trimSuffix "-" -}}
{{- end -}}


{{- define "platform-orchestrator-kubernetes-agent-runner.deploymentJobNamespace" -}}
{{- default (include "platform-orchestrator-kubernetes-agent-runner.namespace" .) .Values.jobsRbac.namespace | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{- define "platform-orchestrator-kubernetes-agent-runner.protectedNatsEnv" -}}
{{- if eq .Values.airgap.nats.authType "token" }}
- name: NATS_TOKEN
  valueFrom:
    secretKeyRef:
      name: {{ required "airgap.nats.existingSecret is required for token authentication" .Values.airgap.nats.existingSecret }}
      key: {{ .Values.airgap.nats.tokenKey }}
{{- end }}
{{- if eq .Values.airgap.nats.authType "credentials" }}
- name: NATS_CREDS_FILE
  value: /etc/nats-auth/creds
{{- end }}
{{- if .Values.airgap.nats.caEnabled }}
- name: NATS_CA_FILE
  value: /etc/nats-auth/ca.crt
{{- end }}
{{- end -}}

{{- define "platform-orchestrator-kubernetes-agent-runner.diodeMounts" -}}
volumeMounts:
  - {name: diode, mountPath: /diode}
  - {name: signing-key, mountPath: /keys/sign, readOnly: true}
  - {name: verification-key, mountPath: /keys/verify, readOnly: true}
  {{- if or (eq .Values.airgap.nats.authType "credentials") .Values.airgap.nats.caEnabled }}
  - {name: nats-auth, mountPath: /etc/nats-auth, readOnly: true}
  {{- end }}
securityContext:
  {{- toYaml .Values.securityContext | nindent 2 }}
resources:
  {{- toYaml .Values.resources | nindent 2 }}
{{- end -}}

{{- define "platform-orchestrator-kubernetes-agent-runner.nativePrivateScratch" -}}
{{- $root := .root -}}
- name: private-scratch
  image: "{{ $root.Values.image.repository }}:{{ $root.Values.image.tag | default $root.Chart.AppVersion }}"
  imagePullPolicy: {{ $root.Values.image.pullPolicy }}
  command: ["/bin/sh", "-ec"]
  {{- if $root.Values.native.pricingExistingSecret }}
  args:
    - |
      mkdir -p /work/native /work/home
      chmod 0700 /work/native /work/home
      umask 077
      key=$(mktemp /run/stellwerk/native/pricing/.api-key.XXXXXX)
      trap 'rm -f -- "$key"' EXIT
      cat /run/stellwerk/native/pricing-source/api-key > "$key"
      mv -f -- "$key" /run/stellwerk/native/pricing/api-key
  {{- else }}
  args: ["mkdir -p /work/native /work/home; chmod 0700 /work/native /work/home"]
  {{- end }}
  securityContext:
    {{- toYaml $root.Values.securityContext | nindent 4 }}
  {{- if .worker }}
  resources:
    {{- toYaml $root.Values.resources | nindent 4 }}
  {{- end }}
  volumeMounts:
    - {name: work, mountPath: /work}
    {{- if $root.Values.native.pricingExistingSecret }}
    - {name: pricing-source, mountPath: /run/stellwerk/native/pricing-source, readOnly: true}
    - {name: pricing, mountPath: /run/stellwerk/native/pricing}
    {{- end }}
{{- end -}}

{{- define "platform-orchestrator-kubernetes-agent-runner.nativePricingVolumes" -}}
{{- with .Values.native.pricingExistingSecret }}
{{- $native := $.Values.native }}
{{- $init := $native.initialization }}
{{- $runtimeSecret := or (eq . $native.configExistingSecret) (eq . $native.privateFilesExistingSecret) }}
{{- $initializationSecret := and $init.enabled (or (eq . $init.configExistingSecret) (eq . $init.privateFilesExistingSecret)) }}
{{- if or $runtimeSecret $initializationSecret }}
{{- fail "native.pricingExistingSecret must differ from the Native config and private-files Secrets" }}
{{- end }}
- name: pricing-source
  secret:
    secretName: {{ . | quote }}
    defaultMode: 0440
    items:
      - {key: api-key, path: api-key}
- name: pricing
  emptyDir:
    medium: Memory
{{- end }}
{{- end -}}

{{- define "platform-orchestrator-kubernetes-agent-runner.nativePricingMount" -}}
{{- if .Values.native.pricingExistingSecret }}
- {name: pricing, mountPath: /run/stellwerk/native/pricing, readOnly: true}
{{- end }}
{{- end -}}
