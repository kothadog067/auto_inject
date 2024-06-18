package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/DataDog/datadog-go/v5/statsd"
	"go.uber.org/zap"

	"github.com/datadog/preload_go/telemetry"
)

//go:embed testdata/library_entrypoint_telemetry_abort.json
var TelemetryAbortInput []byte

func TestHandleEntryPointTelemetry(t *testing.T) {
	data := []struct {
		name            string
		args            []string
		stdin           string
		error           string
		expectedRequest telemetry.Request
	}{
		{
			name:  "No args",
			error: "invalid number of arguments: 0",
		},
		{
			name:  "Too many args",
			args:  []string{"/bin/...", "library_entrypoint", "json", "too many"},
			error: "invalid number of arguments: 4",
		},
		{
			name:  "Input via stdin",
			args:  []string{"/bin/...", "library_entrypoint"},
			stdin: string(TelemetryAbortInput),
			expectedRequest: telemetry.Request{
				Application: telemetry.Application{
					TracerVersion:   "2.8.3",
					LanguageName:    "python",
					LanguageVersion: "3.12.1",
				},
				Payload: map[string]interface{}{
					"lib_language": "python",
					"lib_version":  "2.8.3",
					"namespace":    "tracers",
					"series": []interface{}{
						map[string]interface{}{
							"common": true,
							"metric": "library_entrypoint.abort.integration",
							"points": []interface{}{
								[]interface{}{
									1.718726662e+09,
									1,
								},
							},
							"tags": []interface{}{
								"language:python",
								"version:3.12.1",
								"runtime:cpython",
								"runtime_version:3.12.1",
								"tracer:",
								"tracer_version:2.8.3",
								"language_name:python",
								"language_version:3.12.1",
								"runtime_name:cpython",
								"runtime_version:3.12.1",
								"tracer_name:",
								"tracer_version:2.8.3",
								"integration_name:flask",
								"integration_version:0.28.1",
							},
							"type": "count"},
					},
				},
			},
		},
		{
			name:  "Input via args",
			args:  []string{"/bin/...", "library_entrypoint", string(TelemetryAbortInput)},
			stdin: "",
			expectedRequest: telemetry.Request{
				Application: telemetry.Application{
					TracerVersion:   "2.8.3",
					LanguageName:    "python",
					LanguageVersion: "3.12.1",
				},
				Payload: map[string]interface{}{
					"lib_language": "python",
					"lib_version":  "2.8.3",
					"namespace":    "tracers",
					"series": []interface{}{
						map[string]interface{}{
							"common": true,
							"metric": "library_entrypoint.abort.integration",
							"points": []interface{}{
								[]interface{}{
									1.718726662e+09,
									1,
								},
							},
							"tags": []interface{}{
								"language:python",
								"version:3.12.1",
								"runtime:cpython",
								"runtime_version:3.12.1",
								"tracer:",
								"tracer_version:2.8.3",
								"language_name:python",
								"language_version:3.12.1",
								"runtime_name:cpython",
								"runtime_version:3.12.1",
								"tracer_name:",
								"tracer_version:2.8.3",
								"integration_name:flask",
								"integration_version:0.28.1",
							},
							"type": "count"},
					},
				},
			},
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			var content []byte
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				defer r.Body.Close()
				var err error
				content, err = io.ReadAll(r.Body)
				if err != nil {
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				if bytes.Index(content, []byte("xyzzy")) != -1 {
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				w.WriteHeader(http.StatusOK)
			}))
			defer server.Close()
			stdin := strings.NewReader(d.stdin)
			tc := NewTelemetryClient(zap.NewNop(), telemetry.ClientConfig{
				URL:                  server.URL,
				UnixDomainSocketPath: "/var/run/datadog/apm.sock",
			}, "test")
			tc.sdClient = &statsd.NoOpClient{}
			c := telemetry.NewClient(telemetry.ClientConfig{
				URL: server.URL,
			}, zap.NewNop())
			c.Client = server.Client()
			tc.apmClient = telemetry.MetricSender{
				Client:      c,
				StatsClient: tc.sdClient,
			}
			err := HandleEntryPointTelemetry(zap.NewNop(), tc, d.args, stdin)
			if err != nil {
				if err.Error() != d.error {
					t.Errorf("Expected error %s, got %s", d.error, err.Error())
				}
				return
			}

			var out telemetry.Request
			err = json.Unmarshal(content, &out)
			if err != nil {
				t.Fatal(err)
			}

			if diff := cmp.Diff(out, d.expectedRequest,
				cmp.FilterPath(func(path cmp.Path) bool {
					for _, field := range []string{"TracerTime", "APIVersion", "Hostname", "RuntimeID", "Host", "SeqID", "RequestType"} {
						if path.String() == field {
							return true
						}
					}
					return false
				}, cmp.Ignore()),
				cmp.FilterPath(func(path cmp.Path) bool {
					return path.GoString() == `{telemetry.Request}.Payload.(map[string]any)["series"].([]any)[0].(map[string]any)["points"].([]any)[0]`
				}, cmp.Ignore(),
				)); diff != "" {
				t.Error(diff)
			}
		})
	}
}
