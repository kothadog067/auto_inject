package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/DataDog/datadog-go/statsd"
	"go.uber.org/zap"

	"github.com/datadog/preload_go/telemetry"
)

const (
	MetricNamespace    = "datadog.apm.inject"
	APMMetricNamespace = "dd.instrumentation_telemetry_data.tracers"
)

type TmpPayload struct {
	Metadata PayloadMetadata `json:"metadata"`
	Points   []PayloadPoints `json:"points"`
}

type PayloadMetadata struct {
	LanguageName    string `json:"language_name"`
	LanguageVersion string `json:"language_version"`
	RuntimeName     string `json:"runtime_name"`
	RuntimeVersion  string `json:"runtime_version"`
	TracerName      string `json:"tracer_name"`
	TracerVersion   string `json:"tracer_version"`
	Pid             int    `json:"pid"`
}

type PayloadPoints struct {
	Name string   `json:"name"`
	Tags []string `json:"tags"`
}

type TelemetryClient struct {
	sdClient     *statsd.Client
	sdNamespace  string
	apmClient    *telemetry.Client
	apmNamespace string
}

func NewTelemetryClient(cc telemetry.ClientConfig, sdNamespace string) *TelemetryClient {
	sdClient, err := statsd.New(
		// "unix://"+cc.UnixDomainSocketPath,
		"0.0.0.0:8125",
		statsd.WithNamespace(sdNamespace),
		statsd.WithMaxMessagesPerPayload(1),
	)
	if err != nil {
		log.Fatalf("Error creating DogStatsD client: %v", err)
	}
	apmClient := telemetry.NewClient(cc, zap.NewNop())
	return &TelemetryClient{
		sdClient:  sdClient,
		apmClient: apmClient,
	}
}

func (tc *TelemetryClient) Close() {
	err := tc.sdClient.Close()
	if err != nil {
		log.Fatalf("Error closing DogStatsD client: %v", err)
	}
}

func (tc *TelemetryClient) Incr(sdName, apmName string, tags []string) {
	err := tc.sdClient.Incr(sdName, tags, 1)
	if err != nil {
		// ignore error, nothing we can do
	}

	// TODO: Implement APM telemetry
	tc.apmClient.Incr
}

func main() {
	tc := NewTelemetryClient(telemetry.ClientConfig{
		UnixDomainSocketPath: "/var/run/datadog/apm.sock",
	}, MetricNamespace)

	reader := bufio.NewReader(os.Stdin)
	var payload TmpPayload
	err := json.NewDecoder(reader).Decode(&payload)
	if err != nil {
		tc.Incr("entrypoint.telemetry.error", "", []string{"error:json_decode"})
	}

	commonTags := []string{
		fmt.Sprintf("language_name:%s", payload.Metadata.LanguageName),
		fmt.Sprintf("language_version:%s", payload.Metadata.LanguageVersion),
		fmt.Sprintf("runtime_name:%s", payload.Metadata.RuntimeName),
		fmt.Sprintf("runtime_version:%s", payload.Metadata.RuntimeVersion),
		fmt.Sprintf("tracer_name:%s", payload.Metadata.TracerName),
		fmt.Sprintf("tracer_version:%s", payload.Metadata.TracerVersion),
	}
	for _, point := range payload.Points {
		tags := append(commonTags, point.Tags...)
		tc.Incr(point.Name, "", tags)
	}
	tc.Close()
}
