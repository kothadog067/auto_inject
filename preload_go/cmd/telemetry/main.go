package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"github.com/datadog/preload_go"
	"go.uber.org/zap"
	"log"
	"os"
	"strings"

	"github.com/DataDog/datadog-go/statsd"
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
	apmClient    *telemetry.MetricSender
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
	// apmClient := telemetry.NewClient(cc, zap.NewNop())
	apmClient := &telemetry.MetricSender{
		Client:      telemetry.NewClient(cc, zap.NewNop()),
		StatsClient: nil,
	}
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

func (tc *TelemetryClient) Incr(sdName string, apmName string, tags []string, pm PayloadMetadata) {
	err := tc.sdClient.Incr(sdName, tags, 1)
	if err != nil {
		// ignore error, nothing we can do
		fmt.Println(err)
	}

	md := telemetry.Metadata{
		LanguageName:    pm.LanguageName,
		LanguageVersion: pm.LanguageVersion,
		RuntimeName:     pm.RuntimeName,
		RuntimeVersion:  pm.RuntimeVersion,
		TracerName:      pm.TracerName,
		TracerVersion:   pm.TracerVersion,
	}
	err = tc.apmClient.Incr(apmName, md, tags)
	if err != nil {
		fmt.Println(err)
	}
}

func main() {
	tc := NewTelemetryClient(
		telemetry.ClientConfig{
			URL:                  "http://localhost/telemetry/proxy/api/v2/apmtelemetry",
			UnixDomainSocketPath: preload_go.ResolveAPMSocketPath(),
		},
		MetricNamespace)

	var payload TmpPayload
	var decoder *json.Decoder
	// Special case for .NET
	if len(os.Args) == 3 && os.Args[1] == "library_entrypoint" {
		decoder = json.NewDecoder(strings.NewReader(os.Args[2]))
	} else {
		decoder = json.NewDecoder(bufio.NewReader(os.Stdin))
	}
	err := decoder.Decode(&payload)
	if err != nil {
		tc.Incr("entrypoint.telemetry.error", "", []string{"error:json_decode"}, payload.Metadata)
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
		tc.Incr(point.Name, point.Name, tags, payload.Metadata)
	}
	tc.Close()
}
