package forwarder

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"go.uber.org/zap"

	"github.com/datadog/preload_go/telemetry"
	"github.com/datadog/preload_go/telemetry/series"
)

type LibraryEntryPointTelemetry struct {
	Metadata PayloadMetadata `json:"metadata"`
	Points   []PayloadPoints `json:"points"`
}

type PayloadMetadata struct {
	LanguageName       string `json:"language_name"`
	LanguageVersion    string `json:"language_version"`
	RuntimeName        string `json:"runtime_name"`
	RuntimeVersion     string `json:"runtime_version"`
	TracerName         string `json:"tracer_name"`
	TracerVersion      string `json:"tracer_version"`
	Pid                int32  `json:"pid"`
	InjectResult       string `json:"inject_result"`
	InjectResultReason string `json:"inject_result_reason"`
	InjectResultClass  string `json:"inject_result_class"`
}

type PayloadPoints struct {
	Name string   `json:"name"`
	Tags []string `json:"tags"`
}

func HandleEntryPointTelemetry(logger *zap.Logger, tc telemetry.Client, args []string, stdin io.Reader) (err error) {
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
		tc.Incr(telemetry.Meta{}, telemetry.Inc("library_entrypoint.injector.error", "reason:invalid_args"))
		return fmt.Errorf("invalid number of arguments: %d", len(args))
	}

	err = decoder.Decode(&payload)
	if err != nil {
		tc.Incr(telemetry.Meta{}, telemetry.Inc("library_entrypoint.injector.error", "reason:json_decode"))
		return err
	}

	withRuntimeTags := series.WithTags(
		fmt.Sprintf("runtime_name:%s", payload.Metadata.RuntimeName),
		fmt.Sprintf("runtime_version:%s", payload.Metadata.RuntimeVersion),
	)

	ti := telemetry.Meta{
		Language:        payload.Metadata.LanguageName,
		TracerVersion:   payload.Metadata.TracerVersion,
		LanguageVersion: payload.Metadata.LanguageVersion,
	}

	ss := make([]telemetry.Series, len(payload.Points))
	for i, point := range payload.Points {
		ss[i] = series.New(point.Name,
			series.WithCount(),
			series.WithTags(point.Tags...),
			withRuntimeTags)
	}

	tc.Incr(ti, ss...)

	tc.SetInjectionMetadata(
		ti,
		telemetry.NewTracerMetadata(payload.Metadata.Pid).
			WithComponent(payload.Metadata.LanguageName).
			WithComponentVersion(payload.Metadata.LanguageVersion).
			WithResult(payload.Metadata.InjectResult).
			WithResultReason(payload.Metadata.InjectResultReason).
			WithResultClass(payload.Metadata.InjectResultClass),
	)

	err = tc.Flush(context.Background())
	if err != nil {
		logger.Error("error sending entrypoint telemetry", zap.Error(err))
		return err
	}

	return nil
}
