package forwarder

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"go.uber.org/zap"

	"github.com/datadog/preload_go/metadata"
	"github.com/datadog/preload_go/telemetry"
	"github.com/datadog/preload_go/telemetry/series"
)

func HandleEntryPointTelemetry(logger *zap.Logger, tc telemetry.Client, args []string, stdin io.Reader) (err error) {
	var payload LibraryEntryPointTelemetry
	var decoder *json.Decoder

	defer func() {
		err = tc.Flush(context.Background())
		if err != nil {
			logger.Error("error sending entrypoint telemetry", zap.Error(err))
		}

		os.WriteFile("/tmp/entrypoint_done.log", []byte(fmt.Sprintf("args: %v, err: %v\n", args, err)), 0644)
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

	// Enrich the payload with default values and determine the result, class, and reason. In newer tracers, this
	// will already be set, but in older tracers, we need to determine it from the metric points.
	payload.Enrich()

	withRuntimeTags := series.WithTags(
		fmt.Sprintf("runtime_name:%s", payload.Metadata.RuntimeName),
		fmt.Sprintf("runtime_version:%s", payload.Metadata.RuntimeVersion),
	)

	// Create the injection metadata with the information from the payload and the process info. Add it to the telemetry
	// client.
	im := metadata.NewForwarderMetadata(
		int32(payload.Metadata.Pid),
		payload.Metadata.TracerName,
		payload.Metadata.TracerVersion,
	)
	im.SetResult(
		payload.Metadata.Result,
		payload.Metadata.ResultClass,
		payload.Metadata.ResultReason,
	)

	ti := telemetry.Meta{
		Language:        payload.Metadata.LanguageName,
		TracerVersion:   payload.Metadata.TracerVersion,
		LanguageVersion: payload.Metadata.LanguageVersion,
		RuntimeID:       im.RuntimeID,
	}

	if payload.Metadata.Result != metadata.ResultUnknown {
		tc.AddInjectionMetadata(ti, im)
	}

	ss := make([]telemetry.Series, len(payload.Points))
	for i, point := range payload.Points {
		ss[i] = series.New(point.Name,
			series.WithCount(),
			series.WithTags(point.Tags...),
			withRuntimeTags)
	}

	tc.Incr(ti, ss...)

	err = tc.Flush(context.Background())
	if err != nil {
		logger.Error("error sending entrypoint telemetry", zap.Error(err))
		return err
	}

	return nil
}
