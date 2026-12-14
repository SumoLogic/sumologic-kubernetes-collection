{{/*
Collector internal telemetry.

The collectors push a small allowlist of their own otelcol_* metrics over OTLP to a loopback receiver in the same pod.
A dedicated metrics/internal pipeline sends them with the sumologic exporter, authenticated by the sumologic extension.
The Prometheus reader on port 8888 is not changed.

The helpers below emit fragments that are included in the receivers, processors, exporters, service.pipelines and
service.telemetry.metrics.readers sections of a component config. They are rendered only when the
`sumologic.collector.dataVolumeTelemetry.enabled` value is true and `sumologic.sourcelessMode` is true.
*/}}

{{/*
Returns "true" when collector internal telemetry is enabled.
It needs the sumologic extension for authentication, so it only works in sourceless mode.

Example usage:
{{- if eq (include "sumologic.dataVolumeTelemetry.enabled" .) "true" }}
*/}}
{{- define "sumologic.dataVolumeTelemetry.enabled" -}}
{{- if and .Values.sumologic.collector.dataVolumeTelemetry.enabled .Values.sumologic.sourcelessMode -}}
true
{{- else -}}
false
{{- end -}}
{{- end -}}

{{/*
Receiver fragment.

Example usage:
{{ include "sumologic.dataVolumeTelemetry.receivers" . | indent 2 }}
*/}}
{{- define "sumologic.dataVolumeTelemetry.receivers" -}}
otlp/sumologic_internal:
  protocols:
    grpc:
      endpoint: 127.0.0.1:{{ .Values.sumologic.collector.dataVolumeTelemetry.port }}
{{- end -}}

{{/*
Processors fragment.

Example usage:
{{ include "sumologic.dataVolumeTelemetry.processors" . | indent 2 }}
*/}}
{{- define "sumologic.dataVolumeTelemetry.processors" -}}
filter/sumologic_internal:
  error_mode: ignore
  metric_conditions:
    # drop everything except the required metrics
    - 'not IsMatch(metric.name, "^otelcol_(receiver_accepted_(log_records|metric_points|spans)|exporter_sent_(log_records|metric_points|spans)|process_(cpu_seconds|memory_rss|runtime_heap_alloc_bytes))$")'
    # drop series about this monitoring pipeline itself (default: datapoint attributes)
    - 'datapoint.attributes["receiver"] == "otlp/sumologic_internal"'
    - 'datapoint.attributes["exporter"] == "sumologic/internal_metrics"'
    # same, when telemetry.newPipelineTelemetry is enabled (scope attributes)
    - 'scope.attributes["otelcol.component.id"] == "otlp/sumologic_internal"'
    - 'scope.attributes["otelcol.component.id"] == "sumologic/internal_metrics"'
    - 'scope.attributes["otelcol.pipeline.id"] == "metrics/internal"'
transform/sumologic_internal_attrs:
  error_mode: ignore
  metric_statements:
    - context: datapoint
      statements:
        - keep_keys(attributes, ["receiver", "exporter", "processor", "otel.component.id", "otelcol.component.id", "otel.pipeline.id", "otelcol.pipeline.id"])
    - context: resource
      statements:
        # the collector SDK stamps service.name, service.version and service.instance.id on its own metrics
        - delete_matching_keys(attributes, "^service\\..*")
    - context: scope
      statements:
        - delete_matching_keys(attributes, ".*")
resource/sumologic_internal_source:
  attributes:
    - key: _sourceCategory
      value: {{ .Values.sumologic.collector.dataVolumeTelemetry.sourceCategory | quote }}
      action: upsert
{{- end -}}

{{/*
Exporter fragment.
The sending queue is persisted only when the component has the file_storage extension, so the caller says so.

Example usage:
{{ include "sumologic.dataVolumeTelemetry.exporters" (dict "Values" .Values "Chart" .Chart "fileStorage" true) | indent 2 }}
*/}}
{{- define "sumologic.dataVolumeTelemetry.exporters" -}}
sumologic/internal_metrics:
  client: {{ include "sumologic.sumo_client" . }}
  metric_format: otlp
  retry_on_failure:
    max_elapsed_time: 0
  sending_queue:
    enabled: true
{{- if .fileStorage }}
    storage: file_storage
{{- end }}
{{- end -}}

{{/*
Pipeline fragment.

Example usage:
{{ include "sumologic.dataVolumeTelemetry.pipelines" . | indent 4 }}
*/}}
{{- define "sumologic.dataVolumeTelemetry.pipelines" -}}
metrics/internal:
  receivers: [otlp/sumologic_internal]
  processors: [filter/sumologic_internal, transform/sumologic_internal_attrs, resource/sumologic_internal_source]
  exporters: [sumologic/internal_metrics]
{{- end -}}

{{/*
Reader fragment, added next to the Prometheus reader in service.telemetry.metrics.readers.

Example usage:
{{ include "sumologic.dataVolumeTelemetry.readers" . | indent 8 }}
*/}}
{{- define "sumologic.dataVolumeTelemetry.readers" -}}
- periodic:
    interval: {{ .Values.sumologic.collector.dataVolumeTelemetry.intervalMillis }}
    exporter:
      otlp:
        protocol: grpc
        endpoint: 127.0.0.1:{{ .Values.sumologic.collector.dataVolumeTelemetry.port }}
        insecure: true
{{- end -}}
