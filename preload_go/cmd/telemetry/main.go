package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"github.com/DataDog/datadog-go/statsd"
	"log"
	"os"
)

const (
	MetricNamespace = "dd.instrumentation_telemetry_data.tracers"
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

func Incr(c *statsd.Client, name string, tags []string) {
	err := c.Incr(name, tags, 1)
	if err != nil {
		// ignore error, nothing we can do
	}
}

func main() {
	client, err := statsd.New("0.0.0.0:8125", statsd.WithNamespace(MetricNamespace))
	if err != nil {
		log.Fatalf("Error creating DogStatsD client: %v", err)
	}

	reader := bufio.NewReader(os.Stdin)
	var payload TmpPayload
	err = json.NewDecoder(reader).Decode(&payload)
	if err != nil {
		Incr(client, "entrypoint.telemetry.error", []string{"error:json_decode"})
		_ = client.Flush()
		log.Fatalf("Error closing DogStatsD client: %v", err)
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
		Incr(client, point.Name, tags)
	}

	err = client.Flush()
	if err != nil {
		log.Fatalf("Error closing DogStatsD client: %v", err)
	}
}
