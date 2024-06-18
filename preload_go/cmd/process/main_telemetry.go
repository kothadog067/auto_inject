package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"strings"

	"go.uber.org/zap"

	"github.com/datadog/preload_go"

	"github.com/DataDog/datadog-go/v5/statsd"

	"github.com/datadog/preload_go/telemetry"
)

type LibraryEntryPointTelemetry struct {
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

// TelemetryClient is used to send telemetry data to both StatsD and APM so metrics are available for customers and
// Datadog engineers.
type TelemetryClient struct {
	sdClient    telemetry.StatClient
	sdNamespace string
	apmClient   telemetry.MetricSender
}

func NewTelemetryClient(logger *zap.Logger, cc telemetry.ClientConfig, sdNamespace string) *TelemetryClient {
	sdClient, err := statsd.New(
		"unix://"+preload_go.DogstatsDSocketPath,
		statsd.WithNamespace(sdNamespace),
		statsd.WithMaxMessagesPerPayload(1),
	)
	if err != nil {
		log.Fatalf("Error creating DogStatsD client: %v", err)
	}
	apmClient := telemetry.MetricSender{
		Client:      telemetry.NewClient(cc, logger),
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

func (tc *TelemetryClient) Incr(sdName string, apmName string, tags []string, pm PayloadMetadata) error {
	err := tc.sdClient.Incr(sdName, tags, 1)
	if err != nil {
		return err
	}

	md := telemetry.RuntimeMetadata{
		LanguageName:    pm.LanguageName,
		LanguageVersion: pm.LanguageVersion,
		RuntimeName:     pm.RuntimeName,
		RuntimeVersion:  pm.RuntimeVersion,
		TracerName:      pm.TracerName,
		TracerVersion:   pm.TracerVersion,
	}
	err = tc.apmClient.Incr(apmName, md, tags)
	if err != nil {
		// report errors about the apm telemetry with the sd client
		tc.sdClient.Incr("entrypoint.telemetry.error", []string{"error:apm_telemetry_send"}, 1)
	}
	return err
}

func HandleEntryPointTelemetry(logger *zap.Logger, tc *TelemetryClient, args []string, stdin io.Reader) error {
	var payload LibraryEntryPointTelemetry
	var decoder *json.Decoder

	// Special case for .NET which in an old version passes the json via the second argument
	if len(args) == 3 && args[1] == "library_entrypoint" {
		decoder = json.NewDecoder(strings.NewReader(args[2]))
	} else if len(args) == 2 && args[1] == "library_entrypoint" {
		decoder = json.NewDecoder(stdin)
	} else {
		logger.Error("invalid number of arguments", zap.Int("args", len(args)))
		return fmt.Errorf("invalid number of arguments: %d", len(args))
	}

	err := decoder.Decode(&payload)
	if err != nil {
		tc.Incr("entrypoint.telemetry.error", "", []string{"error:json_decode"}, payload.Metadata)
		logger.Error("error decoding entrypoint telemetry payload", zap.Error(err))
		return err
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
		err = tc.Incr(point.Name, point.Name, tags, payload.Metadata)
		if err != nil {
			logger.Error("error sending entrypoint telemetry", zap.Error(err))
			return err
		}
	}
	tc.Close()
	return nil
}
