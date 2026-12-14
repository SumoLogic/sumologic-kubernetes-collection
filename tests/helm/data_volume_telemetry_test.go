package helm

import (
	"testing"

	"github.com/gruntwork-io/terratest/modules/helm"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
	corev1 "k8s.io/api/core/v1"
)

// dataVolumeTelemetryConfig is the part of an otel config that sumologic.collector.dataVolumeTelemetry touches.
type dataVolumeTelemetryConfig struct {
	Receivers  map[string]map[string]interface{}
	Processors map[string]map[string]interface{}
	Exporters  map[string]map[string]interface{}
	Service    struct {
		Extensions []string
		Pipelines  map[string]struct {
			Receivers  []string
			Processors []string
			Exporters  []string
		}
		Telemetry struct {
			Metrics struct {
				Readers []map[string]map[string]interface{}
			}
		}
	}
}

// components that run the data volume telemetry pipeline
var dataVolumeTelemetryComponents = []struct {
	name         string
	templatePath string
	// values that turn on this component's file_storage extension, empty if it has none
	persistenceValuesYaml string
}{
	{
		name:                  "logs metadata",
		templatePath:          "templates/logs/otelcol/configmap.yaml",
		persistenceValuesYaml: "metadata:\n  persistence:\n    enabled: true\n",
	},
	{
		name:                  "events",
		templatePath:          "templates/events/otelcol/configmap.yaml",
		persistenceValuesYaml: "sumologic:\n  events:\n    persistence:\n      enabled: true\n",
	},
	{
		name:         "otelcol instrumentation",
		templatePath: "templates/instrumentation/otelcol-instrumentation/configmap.yaml",
	},
	{
		name:                  "traces sampler",
		templatePath:          "templates/instrumentation/traces-sampler/configmap.yaml",
		persistenceValuesYaml: "tracesSampler:\n  persistence:\n    enabled: true\n",
	},
}

const (
	dataVolumeTelemetryPipeline = "metrics/internal"
	dataVolumeTelemetryReceiver = "otlp/sumologic_internal"
	dataVolumeTelemetryExporter = "sumologic/internal_metrics"

	// the components below only render when these are enabled
	dataVolumeTelemetryBaseValues = "sumologic:\n  traces:\n    enabled: true\n  events:\n    enabled: true\n"
)

// mergeValuesYaml deep-merges yaml documents, later ones win. Concatenating them would produce duplicate keys.
func mergeValuesYaml(t *testing.T, documents ...string) string {
	merged := map[string]interface{}{}
	for _, document := range documents {
		var parsed map[string]interface{}
		require.NoError(t, yaml.Unmarshal([]byte(document), &parsed))
		deepMerge(merged, parsed)
	}
	out, err := yaml.Marshal(merged)
	require.NoError(t, err)
	return string(out)
}

func deepMerge(dst map[string]interface{}, src map[string]interface{}) {
	for key, value := range src {
		srcMap, srcIsMap := value.(map[string]interface{})
		dstMap, dstIsMap := dst[key].(map[string]interface{})
		if srcIsMap && dstIsMap {
			deepMerge(dstMap, srcMap)
		} else {
			dst[key] = value
		}
	}
}

func dataVolumeTelemetryValues(t *testing.T, enabled bool, extra ...string) string {
	enabledValue := "false"
	if enabled {
		enabledValue = "true"
	}
	documents := []string{
		dataVolumeTelemetryBaseValues,
		"sumologic:\n  collector:\n    dataVolumeTelemetry:\n      enabled: " + enabledValue + "\n",
	}
	return mergeValuesYaml(t, append(documents, extra...)...)
}

// renderDataVolumeTelemetryConfig renders a component's otel configmap and parses the config in it.
// Unlike GetOtelConfigYaml it doesn't expect the config to be under "config.yaml": the instrumentation
// components name the file after themselves.
func renderDataVolumeTelemetryConfig(t *testing.T, templatePath string, valuesYaml string) dataVolumeTelemetryConfig {
	rendered := RenderTemplateFromValuesString(t, valuesYaml, templatePath)
	var configMap corev1.ConfigMap
	helm.UnmarshalK8SYaml(t, rendered, &configMap)
	require.Len(t, configMap.Data, 1, "expected the configmap to hold a single config file")

	var otelConfig dataVolumeTelemetryConfig
	for _, content := range configMap.Data {
		require.NoError(t, yaml.Unmarshal([]byte(content), &otelConfig))
	}
	return otelConfig
}

func asMap(t *testing.T, value interface{}) map[string]interface{} {
	typed, ok := value.(map[string]interface{})
	require.True(t, ok, "expected a map, got %#v", value)
	return typed
}

func TestDataVolumeTelemetryEnabled(t *testing.T) {
	t.Parallel()
	for _, component := range dataVolumeTelemetryComponents {
		component := component
		t.Run(component.name, func(t *testing.T) {
			t.Parallel()
			otelConfig := renderDataVolumeTelemetryConfig(t, component.templatePath, dataVolumeTelemetryValues(t, true))

			// the receiver listens on the loopback interface only
			require.Contains(t, otelConfig.Receivers, dataVolumeTelemetryReceiver)
			require.Equal(t, map[string]interface{}{"grpc": map[string]interface{}{"endpoint": "127.0.0.1:24717"}},
				otelConfig.Receivers[dataVolumeTelemetryReceiver]["protocols"])

			// the pipeline only references components that are defined
			pipeline, ok := otelConfig.Service.Pipelines[dataVolumeTelemetryPipeline]
			require.True(t, ok, "pipeline %s is missing", dataVolumeTelemetryPipeline)
			require.Equal(t, []string{dataVolumeTelemetryReceiver}, pipeline.Receivers)
			require.Equal(t, []string{
				"filter/sumologic_internal",
				"transform/sumologic_internal_attrs",
				"resource/sumologic_internal_source",
			}, pipeline.Processors)
			require.Equal(t, []string{dataVolumeTelemetryExporter}, pipeline.Exporters)
			for _, processor := range pipeline.Processors {
				require.Contains(t, otelConfig.Processors, processor)
			}
			require.Contains(t, otelConfig.Exporters, dataVolumeTelemetryExporter)

			// the exporter authenticates with the sumologic extension, so that has to be loaded
			require.Contains(t, otelConfig.Service.Extensions, "sumologic")
			require.Equal(t, "otlp", otelConfig.Exporters[dataVolumeTelemetryExporter]["metric_format"])

			// the Prometheus reader is kept, and the OTLP reader is added next to it
			readers := otelConfig.Service.Telemetry.Metrics.Readers
			require.Len(t, readers, 2)
			require.Contains(t, readers[0], "pull")
			require.Contains(t, readers[1], "periodic")
			periodic := readers[1]["periodic"]
			require.Equal(t, 300000, periodic["interval"])
			otlp := asMap(t, asMap(t, periodic["exporter"])["otlp"])
			require.Equal(t, "127.0.0.1:24717", otlp["endpoint"])
			require.Equal(t, "grpc", otlp["protocol"])
		})
	}
}

func TestDataVolumeTelemetryDisabledByDefault(t *testing.T) {
	t.Parallel()
	for _, component := range dataVolumeTelemetryComponents {
		component := component
		t.Run(component.name, func(t *testing.T) {
			t.Parallel()
			// not setting the value at all has to behave like setting it to false
			for name, valuesYaml := range map[string]string{
				"unset": dataVolumeTelemetryBaseValues,
				"false": dataVolumeTelemetryValues(t, false),
			} {
				otelConfig := renderDataVolumeTelemetryConfig(t, component.templatePath, valuesYaml)
				require.NotContains(t, otelConfig.Receivers, dataVolumeTelemetryReceiver, name)
				require.NotContains(t, otelConfig.Exporters, dataVolumeTelemetryExporter, name)
				require.NotContains(t, otelConfig.Service.Pipelines, dataVolumeTelemetryPipeline, name)
				// only the Prometheus reader is left
				readers := otelConfig.Service.Telemetry.Metrics.Readers
				require.Len(t, readers, 1, name)
				require.Contains(t, readers[0], "pull", name)
			}
		})
	}
}

func TestDataVolumeTelemetryRequiresSourcelessMode(t *testing.T) {
	t.Parallel()
	for _, component := range dataVolumeTelemetryComponents {
		component := component
		t.Run(component.name, func(t *testing.T) {
			t.Parallel()
			// the exporter needs the sumologic extension, which only exists in sourceless mode
			valuesYaml := dataVolumeTelemetryValues(t, true, "sumologic:\n  sourcelessMode: false\n")
			otelConfig := renderDataVolumeTelemetryConfig(t, component.templatePath, valuesYaml)
			require.NotContains(t, otelConfig.Receivers, dataVolumeTelemetryReceiver)
			require.NotContains(t, otelConfig.Exporters, dataVolumeTelemetryExporter)
			require.NotContains(t, otelConfig.Service.Pipelines, dataVolumeTelemetryPipeline)
			require.Len(t, otelConfig.Service.Telemetry.Metrics.Readers, 1)
		})
	}
}

func TestDataVolumeTelemetryCustomValues(t *testing.T) {
	t.Parallel()
	for _, component := range dataVolumeTelemetryComponents {
		component := component
		t.Run(component.name, func(t *testing.T) {
			t.Parallel()
			valuesYaml := dataVolumeTelemetryValues(t, true, `
sumologic:
  collector:
    dataVolumeTelemetry:
      port: 31234
      intervalMillis: 60000
      sourceCategory: my/category
`)
			otelConfig := renderDataVolumeTelemetryConfig(t, component.templatePath, valuesYaml)

			// receiver and reader have to use the same port, or nothing would be received
			require.Equal(t, map[string]interface{}{"grpc": map[string]interface{}{"endpoint": "127.0.0.1:31234"}},
				otelConfig.Receivers[dataVolumeTelemetryReceiver]["protocols"])
			periodic := otelConfig.Service.Telemetry.Metrics.Readers[1]["periodic"]
			require.Equal(t, 60000, periodic["interval"])
			otlp := asMap(t, asMap(t, periodic["exporter"])["otlp"])
			require.Equal(t, "127.0.0.1:31234", otlp["endpoint"])

			attributes, ok := otelConfig.Processors["resource/sumologic_internal_source"]["attributes"].([]interface{})
			require.True(t, ok)
			require.Equal(t, "my/category", asMap(t, attributes[0])["value"])
		})
	}
}

func TestDataVolumeTelemetryFilter(t *testing.T) {
	t.Parallel()
	otelConfig := renderDataVolumeTelemetryConfig(t, dataVolumeTelemetryComponents[0].templatePath, dataVolumeTelemetryValues(t, true))
	conditions, ok := otelConfig.Processors["filter/sumologic_internal"]["metric_conditions"].([]interface{})
	require.True(t, ok)

	// the first condition drops everything that is not allowlisted, the others drop the pipeline's own series
	// the pattern is a single alternation under the otelcol_ prefix, so check the pieces, not whole metric names
	allowlist, ok := conditions[0].(string)
	require.True(t, ok)
	require.Contains(t, allowlist, "^otelcol_(")
	for _, metric := range []string{
		"receiver_accepted_(log_records|metric_points|spans)",
		"exporter_sent_(log_records|metric_points|spans)",
		"process_(cpu_seconds|memory_rss|runtime_heap_alloc_bytes)",
	} {
		require.Contains(t, allowlist, metric)
	}
	require.Contains(t, conditions, `datapoint.attributes["receiver"] == "otlp/sumologic_internal"`)
	require.Contains(t, conditions, `datapoint.attributes["exporter"] == "sumologic/internal_metrics"`)
	require.Contains(t, conditions, `scope.attributes["otelcol.pipeline.id"] == "metrics/internal"`)
}

func TestDataVolumeTelemetryQueuePersistence(t *testing.T) {
	t.Parallel()
	for _, component := range dataVolumeTelemetryComponents {
		component := component
		t.Run(component.name, func(t *testing.T) {
			t.Parallel()
			queueOf := func(otelConfig dataVolumeTelemetryConfig) map[string]interface{} {
				return asMap(t, otelConfig.Exporters[dataVolumeTelemetryExporter]["sending_queue"])
			}

			// persistence is off by default for these components, or the component has no storage at all
			defaultConfig := renderDataVolumeTelemetryConfig(t, component.templatePath, dataVolumeTelemetryValues(t, true))
			queue := queueOf(defaultConfig)
			require.Equal(t, true, queue["enabled"])
			if storage, ok := queue["storage"]; ok {
				// a storage extension that the config doesn't load would make the collector fail to start
				require.Equal(t, "file_storage", storage)
				require.Contains(t, defaultConfig.Service.Extensions, "file_storage")
			}

			if component.persistenceValuesYaml == "" {
				require.NotContains(t, queue, "storage", "this component has no file_storage extension")
				return
			}
			withPersistence := renderDataVolumeTelemetryConfig(t, component.templatePath,
				dataVolumeTelemetryValues(t, true, component.persistenceValuesYaml))
			require.Equal(t, "file_storage", queueOf(withPersistence)["storage"])
			require.Contains(t, withPersistence.Service.Extensions, "file_storage")
		})
	}
}
