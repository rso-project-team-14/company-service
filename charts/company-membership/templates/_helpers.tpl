{{/*
Expand the name of the chart.
*/}}
{{- define "company-membership.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Create a default fully qualified app name.
We truncate at 63 chars because some Kubernetes name fields are limited to this (by the DNS naming spec).
If release name contains chart name it will be used as a full name.
*/}}
{{- define "company-membership.fullname" -}}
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
{{- define "company-membership.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Common labels
*/}}
{{- define "company-membership.labels" -}}
helm.sh/chart: {{ include "company-membership.chart" . }}
{{ include "company-membership.selectorLabels" . }}
{{- if .Chart.AppVersion }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
{{- end }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{/*
Container image reference. The registry prefix is added only when image.registry is set.
*/}}
{{- define "company-membership.image" -}}
{{- $repository := required "image.repository must be set" .Values.image.repository }}
{{- $tag := required "image.tag must be set" .Values.image.tag }}
{{- $registry := .Values.image.registry }}
{{- if .Values.image.requireRegistry }}
{{- $registry = required "image.registry must be set" .Values.image.registry }}
{{- end }}
{{- if $registry }}
{{- printf "%s/%s:%s" $registry $repository $tag }}
{{- else }}
{{- printf "%s:%s" $repository $tag }}
{{- end }}
{{- end }}

{{/*
ConfigMap name
*/}}
{{- define "company-membership.configMapName" -}}
{{- printf "%s-config" (include "company-membership.fullname" .) }}
{{- end }}

{{/*
Selector labels
*/}}
{{- define "company-membership.selectorLabels" -}}
app.kubernetes.io/name: {{ include "company-membership.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}
