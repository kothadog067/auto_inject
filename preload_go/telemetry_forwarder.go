package preload_go

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"go.uber.org/zap"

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

func HandleEntryPointTelemetry(logger *zap.Logger, tc *TelemetryClient, args []string, stdin io.Reader) (err error) {
	var payload LibraryEntryPointTelemetry
	var decoder *json.Decoder

	defer func() {
		err = tc.Flush(context.Background())
		if err != nil {
			logger.Error("error sending entrypoint telemetry", zap.Error(err))
		}
	}()

	// Special case for .NET which in an old version passes the json via the second argument
	if len(args) == 3 {
		decoder = json.NewDecoder(strings.NewReader(args[2]))
	} else if len(args) == 2 {
		decoder = json.NewDecoder(stdin)
	} else {
		tc.Incr(telemetry.TelemetryInfo{}, "library_entrypoint.injector.error", 1, []string{"reason:invalid_args"})
		return fmt.Errorf("invalid number of arguments: %d", len(args))
	}

	err = decoder.Decode(&payload)
	if err != nil {
		tc.Incr(telemetry.TelemetryInfo{}, "library_entrypoint.injector.error", 1, []string{"reason:json_decode"})
		return err
	}

	if err = writeTelemetryProcessInfo(&payload); err != nil {
		logger.Debug("writing telemetry to process info", zap.Error(err))
	}

	rt := []string{
		fmt.Sprintf("runtime_name:%s", payload.Metadata.RuntimeName),
		fmt.Sprintf("runtime_version:%s", payload.Metadata.RuntimeVersion),
	}
	ti := telemetry.TelemetryInfo{
		Ti: telemetry.TracerInfo{
			Language:        payload.Metadata.LanguageName,
			TracerVersion:   payload.Metadata.TracerVersion,
			LanguageVersion: payload.Metadata.LanguageVersion,
		},
	}
	for _, point := range payload.Points {
		tags := append(rt, point.Tags...)
		tc.Incr(ti, point.Name, 1, tags)
	}
	err = tc.Flush(context.Background())
	if err != nil {
		logger.Error("error sending entrypoint telemetry", zap.Error(err))
		return err
	}
	return nil
}

func writeTelemetryProcessInfo(telemetry *LibraryEntryPointTelemetry) error {
	injectInfoFile, err := getParentInjectInfoFile(os.Getppid())
	if err != nil {
		return fmt.Errorf("finding inject info file: %w", err)
	}
	defer injectInfoFile.Close()

	err = trackGuardrailsOutput(injectInfoFile, telemetry)
	if err != nil {
		return fmt.Errorf("writing guardrail output to process info file: %w", err)
	}
	return nil
}
