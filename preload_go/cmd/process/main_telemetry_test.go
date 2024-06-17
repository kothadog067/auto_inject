package main

import (
	"bytes"
	_ "embed"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DataDog/datadog-go/v5/statsd"
	"go.uber.org/zap"

	"github.com/datadog/preload_go/telemetry"
)

//go:embed testdata/library_entrypoint_telemetry_abort.json
var TelemetryAbortInput []byte

func TestHandleEntryPointTelemetry(t *testing.T) {
	data := []struct {
		name  string
		args  []string
		stdin string
		error string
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
		})
	}
}
