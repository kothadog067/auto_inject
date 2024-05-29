package telemetry

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"runtime"
	"testing"

	"github.com/datadog/preload_go/pointer"

	"go.uber.org/zap"

	"github.com/DataDog/datadog-go/v5/statsd"

	"github.com/google/go-cmp/cmp"
)

func TestMetricSender_Success(t *testing.T) {
	var headers []map[string][]string
	var content [][]byte
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		headers = append(headers, r.Header)
		defer r.Body.Close()
		var err error
		newContent, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		content = append(content, newContent)
		if bytes.Index(newContent, []byte("xyzzy")) != -1 {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	tempDir := t.TempDir()
	installJSONLocation := path.Join(tempDir, "install.json")
	os.WriteFile(installJSONLocation, []byte(`{"install_id":"af0d6ae2-f3a5-4e00-a203-9389ff13eea4","install_type":"linux_single_step_hst","install_time":1716240637}`), 0600)
	c := NewClient(ClientConfig{
		URL: server.URL,
	}, zap.NewNop())
	c.Client = server.Client()
	ms := MetricSender{
		Client:              c,
		InstallJSONLocation: installJSONLocation,
		seqID:               0,
	}
	ms.StatsClient = &statsd.NoOpClient{}
	data := []struct {
		name                string
		f                   func(ctx context.Context, platform Platform, si ServiceInfo, ti TracerInfo) error
		seqID               int64
		si                  ServiceInfo
		ti                  TracerInfo
		p                   Platform
		expectedApplication Application
		expectedPayload     []any
		errMsg              string
	}{
		{
			name:  "direct_success",
			f:     ms.Success,
			seqID: 1,
			si: ServiceInfo{
				Service: "my_service",
				Env:     "prod",
				Version: "1.0",
			},
			ti: TracerInfo{
				Language:        "java",
				TracerVersion:   "1.15",
				LanguageVersion: "17",
			},
			p: Direct,
			expectedApplication: Application{
				ServiceName:     "my_service",
				Env:             "prod",
				ServiceVersion:  "1.0",
				TracerVersion:   "1.15",
				LanguageName:    "jvm",
				LanguageVersion: "17",
			},
			expectedPayload: []any{
				map[string]any{
					"lib_language": "jvm",
					"lib_version":  "1.15",
					"namespace":    "tracers",
					"series": []any{
						map[string]any{
							"common": true,
							"metric": "host_lib_injection.success",
							"points": []any{
								[]any{
									1.67155063e+09,
									1,
								},
							},
							"tags": nil,
							"type": "count"},
					},
				},
				InstallationPayload{
					EventName: "service.library_injection.successful",
					Tags: InstallationTags{
						ServiceName:   "my_service",
						Env:           pointer.Make("prod"),
						LibLanguage:   pointer.Make("jvm"),
						LibVersion:    pointer.Make("1.15"),
						InstallTime:   1716240637,
						InstallType:   "linux_single_step_hst",
						InstallID:     "af0d6ae2-f3a5-4e00-a203-9389ff13eea4",
						Architecture:  "host",
						InjectionTime: 12345,
						AgentHostname: "Doesn't matter",
						AgentVersion:  nil,
					},
				},
			},
		},
		{
			name:  "docker_success",
			f:     ms.Success,
			seqID: 2,
			si: ServiceInfo{
				Service: "my_service2",
				Env:     "dev",
				Version: "2.0",
			},
			ti: TracerInfo{
				Language:        "node",
				TracerVersion:   "1.10",
				LanguageVersion: "18",
			},
			p: Docker,
			expectedApplication: Application{
				ServiceName:     "my_service2",
				Env:             "dev",
				ServiceVersion:  "2.0",
				TracerVersion:   "1.10",
				LanguageName:    "nodejs",
				LanguageVersion: "18",
			},
			expectedPayload: []any{
				map[string]any{
					"lib_language": "nodejs",
					"lib_version":  "1.10",
					"namespace":    "tracers",
					"series": []any{
						map[string]any{
							"common": true,
							"metric": "docker_lib_injection.success",
							"points": []any{
								[]any{
									1.67155063e+09,
									1,
								},
							},
							"tags": nil,
							"type": "count"},
					},
				},
				InstallationPayload{
					EventName: "service.library_injection.successful",
					Tags: InstallationTags{
						ServiceName:   "my_service2",
						Env:           pointer.Make("dev"),
						LibLanguage:   pointer.Make("nodejs"),
						LibVersion:    pointer.Make("1.10"),
						InstallTime:   1716240637,
						InstallType:   "linux_single_step_hst",
						InstallID:     "af0d6ae2-f3a5-4e00-a203-9389ff13eea4",
						Architecture:  "docker",
						InjectionTime: 12345,
						AgentHostname: "Doesn't matter",
						AgentVersion:  nil,
					},
				},
			},
		},
		{
			name:  "direct_failure",
			f:     ms.Failure,
			seqID: 3,
			si: ServiceInfo{
				Service: "my_service",
				Env:     "prod",
				Version: "1.0",
			},
			ti: TracerInfo{
				Language:        "java",
				TracerVersion:   "1.15",
				LanguageVersion: "17",
			},
			p: Direct,
			expectedApplication: Application{
				ServiceName:     "my_service",
				Env:             "prod",
				ServiceVersion:  "1.0",
				TracerVersion:   "1.15",
				LanguageName:    "jvm",
				LanguageVersion: "17",
			},
			expectedPayload: []any{
				map[string]any{
					"lib_language": "jvm",
					"lib_version":  "1.15",
					"namespace":    "tracers",
					"series": []any{
						map[string]any{
							"common": true,
							"metric": "host_lib_injection.failure",
							"points": []any{
								[]any{
									1.67155063e+09,
									1,
								},
							},
							"tags": nil,
							"type": "count"},
					},
				},
				InstallationPayload{
					EventName: "service.library_injection.failed",
					Tags: InstallationTags{
						ServiceName:   "my_service",
						Env:           pointer.Make("prod"),
						LibLanguage:   pointer.Make("jvm"),
						LibVersion:    pointer.Make("1.15"),
						InstallTime:   1716240637,
						InstallType:   "linux_single_step_hst",
						InstallID:     "af0d6ae2-f3a5-4e00-a203-9389ff13eea4",
						Architecture:  "host",
						InjectionTime: 12345,
						AgentHostname: "Doesn't matter",
						AgentVersion:  nil,
					},
				},
			},
		},
		{
			name:  "docker_failure",
			f:     ms.Failure,
			seqID: 4,
			si: ServiceInfo{
				Service: "my_service2",
				Env:     "dev",
				Version: "2.0",
			},
			ti: TracerInfo{
				Language:        "node",
				TracerVersion:   "1.10",
				LanguageVersion: "18",
			},
			p: Docker,
			expectedApplication: Application{
				ServiceName:     "my_service2",
				Env:             "dev",
				ServiceVersion:  "2.0",
				TracerVersion:   "1.10",
				LanguageName:    "nodejs",
				LanguageVersion: "18",
			},
			expectedPayload: []any{
				map[string]any{
					"lib_language": "nodejs",
					"lib_version":  "1.10",
					"namespace":    "tracers",
					"series": []any{
						map[string]any{
							"common": true,
							"metric": "docker_lib_injection.failure",
							"points": []any{
								[]any{
									1.67155063e+09,
									1,
								},
							},
							"tags": nil,
							"type": "count"},
					},
				},
				InstallationPayload{
					EventName: "service.library_injection.failed",
					Tags: InstallationTags{
						ServiceName:   "my_service2",
						Env:           pointer.Make("dev"),
						LibLanguage:   pointer.Make("nodejs"),
						LibVersion:    pointer.Make("1.10"),
						InstallTime:   1716240637,
						InstallType:   "linux_single_step_hst",
						InstallID:     "af0d6ae2-f3a5-4e00-a203-9389ff13eea4",
						Architecture:  "docker",
						InjectionTime: 12345,
						AgentHostname: "Doesn't matter",
						AgentVersion:  nil,
					},
				},
			},
		},
		{
			name:  "server_error",
			f:     ms.Failure,
			seqID: 5,
			si: ServiceInfo{
				Service: "my_service2",
				Env:     "dev",
				Version: "2.0",
			},
			ti: TracerInfo{
				Language:        "node",
				TracerVersion:   "1.10",
				LanguageVersion: "18",
			},
			p:      Platform("xyzzy"),
			errMsg: `bad HTTP response status 400`,
		},
	}
	expectedHeaders := []map[string]string{
		{
			"Content-Type":              "application/json",
			"Dd-Telemetry-Api-Version":  "v1",
			"Dd-Telemetry-Request-Type": "generate-metrics",
		},
		{
			"Content-Type":              "application/json",
			"Dd-Telemetry-Api-Version":  "v1",
			"Dd-Telemetry-Request-Type": "apm-onboarding-event",
		},
	}
	expectedRequest := Request{
		APIVersion:  "v1",
		RequestType: "generate-metrics",
		TracerTime:  1671550630,
		RuntimeID:   "f057f421-b31a-41c2-9089-43f8b18bfa5b",
		Host: Host{
			ContainerID:   "",
			Hostname:      "COMP-R7KPQVHGGQ",
			OS:            "darwin",
			OSVersion:     "13.1",
			Architecture:  runtime.GOARCH,
			KernelName:    "",
			KernelRelease: "",
			KernelVersion: "",
		},
	}
	expectedRequestTelemetry := InstallationTelemetry{
		RequestType: "apm-onboarding-event",
		APIVersion:  "v2",
	}

	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			content = nil
			headers = nil
			err := d.f(context.Background(), d.p, d.si, d.ti)
			if err != nil {
				if err.Error() != d.errMsg {
					t.Fatal(err)
				}
				return
			}

			// check that headers have expected values
			for i, individualExpectedHeaders := range expectedHeaders {
				for k, v := range individualExpectedHeaders {
					val, ok := headers[i][k]
					if !ok {
						t.Error("missing header", k)
						continue
					}
					if len(val) != 1 {
						t.Error("duplicate values for header", k, val)
					}
					if v != val[0] {
						t.Error("unexpected value for header", k, "expected", v, "got", val[0])
					}
				}
			}

			expectedRequest.SeqID = d.seqID
			expectedRequest.Application = d.expectedApplication
			{
				expectedRequest.Payload = (d.expectedPayload[0]).(map[string]any)

				var out Request
				err = json.Unmarshal(content[0], &out)
				if err != nil {
					t.Fatal(err)
				}
				if diff := cmp.Diff(out, expectedRequest,
					cmp.FilterPath(func(path cmp.Path) bool {
						return path.String() == "TracerTime"
					}, cmp.Ignore()),
					cmp.FilterPath(func(path cmp.Path) bool {
						return path.String() == "RuntimeID"
					}, cmp.Ignore()),
					cmp.FilterPath(func(path cmp.Path) bool {
						return path.String() == "Host"
					}, cmp.Ignore()),
					cmp.FilterPath(func(path cmp.Path) bool {
						return path.GoString() == `{telemetry.Request}.Payload.(map[string]any)["series"].([]any)[0].(map[string]any)["points"].([]any)[0]`
					}, cmp.Ignore(),
					)); diff != "" {
					t.Error(diff)
				}
			}

			{
				expectedRequestTelemetry.Payload = (d.expectedPayload[1]).(InstallationPayload)

				var out InstallationTelemetry
				err = json.Unmarshal(content[1], &out)
				if err != nil {
					t.Fatal(err)
				}
				if diff := cmp.Diff(out, expectedRequestTelemetry,
					cmp.FilterPath(func(path cmp.Path) bool {
						return path.GoString() == `{telemetry.InstallationTelemetry}.Payload.Tags.InjectionTime`
					}, cmp.Ignore()),
					cmp.FilterPath(func(path cmp.Path) bool {
						return path.GoString() == `{telemetry.InstallationTelemetry}.Payload.Tags.AgentHostname`
					}, cmp.Ignore()),
				); diff != "" {
					t.Error(diff)
				}
			}
		})
	}
}
