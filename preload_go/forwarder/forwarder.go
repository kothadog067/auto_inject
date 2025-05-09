package forwarder

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/datadog/preload_go/telemetry"
	"github.com/datadog/preload_go/telemetry/series"
	"github.com/shirou/gopsutil/process"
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
	RuntimeID          string `json:"runtime_id"`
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

	injectionMeta := generateInjectionMetadata(payload.Points, &payload.Metadata)
	if err := writeInjectionMetadata(injectionMeta); err != nil {
		logger.Error("error writing injection metadata", zap.Error(err))
	}

	tc.SetInjectionMetadata(ti, injectionMeta)

	err = tc.Flush(context.Background())
	if err != nil {
		logger.Error("error sending entrypoint telemetry", zap.Error(err))
		return err
	}

	return nil
}

func writeInjectionMetadata(meta *telemetry.InjectionMetadata) error {
	// Marshal the metadata to JSON
	data, err := json.Marshal(meta)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}
	// Write the JSON data to a file
	filePath := "/tmp/injection_metadata.json"
	err = os.WriteFile(filePath, data, 0644)
	if err != nil {
		return fmt.Errorf("failed to write metadata to file: %w", err)
	}

	return nil
}

func determineInjectionResult(points []PayloadPoints) telemetry.Result {
	success := false
	skipped := false
	err := false

	for _, point := range points {
		if strings.HasPrefix(point.Name, "library_entrypoint.error") {
			err = true
		}

		if strings.HasPrefix(point.Name, "library_entrypoint.abort") {
			skipped = true
		}

		if strings.HasPrefix(point.Name, "library_entrypoint.complete") {
			success = true
		}
	}

	if success {
		return telemetry.ResultSuccess
	}
	if err {
		return telemetry.ResultFailed
	}
	if skipped {
		return telemetry.ResultSkipped
	}

	return telemetry.ResultFailed
}

func generateInjectionMetadata(ponts []PayloadPoints, meta *PayloadMetadata) *telemetry.InjectionMetadata {
	proc := &process.Process{
		Pid: meta.Pid,
	}
	cmdLine, _ := proc.Cmdline()

	// Determine the injection result based on the points
	injectResult := telemetry.Result(meta.InjectResult)
	if meta.InjectResult == "" {
		injectResult = determineInjectionResult(ponts)
	}

	runtimeID := meta.RuntimeID
	var err error
	if runtimeID == "" {
		runtimeID, err = findRuntimeID(int(meta.Pid))
		if err != nil {
			runtimeID = "unknown"
		}
	}

	return &telemetry.InjectionMetadata{
		Component:        meta.LanguageName,
		ComponentVersion: meta.LanguageVersion,
		Result:           injectResult,
		ResultReason:     meta.InjectResultReason,
		ResultClass:      telemetry.ResultClass(meta.InjectResultClass),
		RuntimeID:        runtimeID,
		CommandLine:      cmdLine,
		TimestampMillis:  time.Now().UnixMilli(),
	}
}

func findRuntimeID(pid int) (string, error) {
	fdDir := fmt.Sprintf("/proc/%d/fd", pid)

	entries, err := os.ReadDir(fdDir)
	if err != nil {
		return "", fmt.Errorf("failed to read directory %s: %w", fdDir, err)
	}

	for _, entry := range entries {
		fd := entry.Name()
		fullPath := filepath.Join(fdDir, fd)

		linkTarget, err := os.Readlink(fullPath)
		if err != nil {
			continue // Could be permission issue, skip
		}

		if strings.HasPrefix(linkTarget, "/memfd:") {
			file, err := os.Open(fullPath)
			if err != nil {
				continue
			}
			defer file.Close()

			data, err := io.ReadAll(file)
			if err != nil {
				continue
			}

			// Check if the data contains the runtime ID
			if strings.Contains(string(data), "runtime_id") {
				// Extract the runtime ID from the data
				parts := strings.Split(string(data), "\n")
				for _, part := range parts {
					if strings.HasPrefix(part, "runtime_id") {
						runtimeID := strings.TrimSpace(strings.Split(part, ":")[1])
						return runtimeID, nil
					}
				}
			}
		}
	}

	return "", fmt.Errorf("runtime ID not found in /proc/%d/fd", pid)
}
