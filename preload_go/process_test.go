package preload_go

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/DataDog/datadog-go/v5/statsd"

	"github.com/datadog/preload_go/telemetry"

	"github.com/google/go-cmp/cmp"
	"go.uber.org/zap"
)

func TestCLIEvaluator_ProcessNoInstallation(t *testing.T) {
	cle := NewCommandLineEvaluator(CommandLineEvaluatorOptions{
		Logger: zap.NewNop(),
		Telemetry: InitTelemetryOptions(
			zap.NewNop(),
			DefaultTelemetryPlatform(telemetry.Docker),
			UseImmediateTelemetry(),
		),
		StatsD: InitStatsDOptions(),
	})

	tempDir := t.TempDir()
	// create directories for the libraries
	for _, lang := range []string{"java", "python", "ruby", "nodejs", "dotnet"} {
		_ = os.MkdirAll(filepath.Join(tempDir, lang), 0755)
	}
	prevInstallPath := DebRPMLibraryPath
	DebRPMLibraryPath = tempDir
	defer func() {
		DebRPMLibraryPath = prevInstallPath
	}()
	var cr ConfigReader = DefaultConfigReader{}
	data := []struct {
		name          string
		langName      string
		cr            ConfigReader
		pi            ProcessInfo
		configProps   *ConfigProps
		pir           ProcessInfoResult
		errMsg        string
		telemetryInfo *telemetry.Request
		countInfo     *statsData
	}{
		{
			name:     "java_with_dd_tags",
			langName: "java",
			cr: TestConfigReader{
				func(props ConfigProps) (Config, error) {
					cfg, _ := DefaultConfigReader{}.GetConfig(context.Background(), ConfigProps{})
					cfg.TracingTags = append(cfg.TracingTags, "a:b")
					return cfg, nil
				},
			},
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-jar", "foo.jar"},
				Envs:     []string{"DD_TAGS=d:e"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "java",
					Args:     []string{"java", "-jar", "foo.jar"},
				},
				Found: true,
				EnvsToUpdate: []EnvVar{
					{Key: "JAVA_TOOL_OPTIONS", Value: "-javaagent:" + filepath.Join(tempDir, "java", "dd-java-agent.jar") + " -XX:OnError=/tmp/datadog/java/dd_crash_uploader.sh -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log"},
					{Key: "DD_TRACE_ENABLED", Value: "true"},
					{Key: "DD_LOGS_INJECTION", Value: "true"},
					{Key: "DD_TRACE_HEALTH_METRICS_ENABLED", Value: "true"},
					{Key: "DD_TAGS", Value: "d:e,a:b,_dd.injection.mode:docker"},
					{Key: "DD_INJECTION_ENABLED", Value: "tracer"},
				},
			},
			errMsg: "",
			telemetryInfo: &telemetry.Request{
				APIVersion:  "v1",
				RequestType: "generate-metrics",
				SeqID:       1,
				Application: telemetry.Application{ServiceName: "UNKNOWN", Env: "", ServiceVersion: "", TracerVersion: "UNKNOWN", LanguageName: "jvm", LanguageVersion: "UNKNOWN"},
				Payload: &telemetry.Metrics{
					Namespace:   "tracers",
					LibLanguage: "jvm",
					LibVersion:  "UNKNOWN",
					Series: []telemetry.Series{
						{
							Metric: "docker_lib_injection.success",
							Type:   "count",
							Common: true,
							Tags:   []string{"injector_version:unknown"},
						},
					},
				},
				Debug: false},
			countInfo: &statsData{Name: "datadog.apm.docker_lib_injection.success", Value: 1, Tags: []string{"language:jvm", "version:UNKNOWN"}, Rate: 1},
		},
		{
			name:     "BuildPackJava",
			langName: "buildpackjava",
			pi: ProcessInfo{
				FileName: "/cnb/process/web",
				Args:     []string{"/cnb/process/web"},
			},
			configProps: &ConfigProps{
				Env: "dev",
				ServiceProps: ServiceProps{
					DDName:    "test-image",
					ConfigKey: "test-image",
				},
				Version: "0.1",
				ContainerProps: ContainerProps{
					Labels: map[string]string{
						"io.buildpacks.build.metadata": `{"buildpacks":[{"id":"paketo-buildpacks/ca-certificates","version":"3.6.0","homepage":"https://github.com/paketo-buildpacks/ca-certificates"},{"id":"paketo-buildpacks/bellsoft-liberica","version":"9.11.0","homepage":"https://github.com/paketo-buildpacks/bellsoft-liberica"},{"id":"paketo-buildpacks/syft","version":"1.26.0","homepage":"https://github.com/paketo-buildpacks/syft"},{"id":"paketo-buildpacks/executable-jar","version":"6.6.2","homepage":"https://github.com/paketo-buildpacks/executable-jar"},{"id":"paketo-buildpacks/dist-zip","version":"5.5.2","homepage":"https://github.com/paketo-buildpacks/dist-zip"},{"id":"paketo-buildpacks/spring-boot","version":"5.23.0","homepage":"https://github.com/paketo-buildpacks/spring-boot"}],"launcher":{"version":"0.16.0","source":{"git":{"repository":"github.com/buildpacks/lifecycle","commit":"1398dfa3"}}},"processes":[{"type":"executable-jar","command":"java","args":["org.springframework.boot.loader.JarLauncher"],"direct":true,"buildpackID":"paketo-buildpacks/executable-jar"},{"type":"task","command":"java","args":["org.springframework.boot.loader.JarLauncher"],"direct":true,"buildpackID":"paketo-buildpacks/executable-jar"},{"type":"web","command":"java","args":["org.springframework.boot.loader.JarLauncher"],"direct":true,"buildpackID":"paketo-buildpacks/executable-jar"}],"buildpack-default-process-type":"web"}`,
					},
				},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "/cnb/process/web",
					Args:     []string{"/cnb/process/web"},
				},
				Found: true,
				EnvsToUpdate: []EnvVar{
					{Key: "JAVA_TOOL_OPTIONS", Value: "-javaagent:" + filepath.Join(tempDir, "java", "dd-java-agent.jar") + " -XX:OnError=/tmp/datadog/java/dd_crash_uploader.sh -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log"},
					{Key: "DD_TRACE_ENABLED", Value: "true"},
					{Key: "DD_LOGS_INJECTION", Value: "true"},
					{Key: "DD_TRACE_HEALTH_METRICS_ENABLED", Value: "true"},
					{Key: "DD_TAGS", Value: "_dd.injection.mode:docker"},
					{Key: "DD_SERVICE", Value: "test-image"},
					{Key: "DD_ENV", Value: "dev"},
					{Key: "DD_VERSION", Value: "0.1"},
					{Key: "DD_INJECTION_ENABLED", Value: "tracer"},
				},
			},
			errMsg: "",
			telemetryInfo: &telemetry.Request{
				APIVersion:  "v1",
				RequestType: "generate-metrics",
				SeqID:       1,
				Application: telemetry.Application{ServiceName: "test-image", Env: "dev", ServiceVersion: "0.1", TracerVersion: "UNKNOWN", LanguageName: "jvm", LanguageVersion: "UNKNOWN"},
				Payload: &telemetry.Metrics{
					Namespace:   "tracers",
					LibLanguage: "jvm",
					LibVersion:  "UNKNOWN",
					Series: []telemetry.Series{
						{
							Metric: "docker_lib_injection.success",
							Type:   "count",
							Common: true,
							Tags:   []string{"injector_version:unknown"},
						},
					},
				},
				Debug: false},
			countInfo: &statsData{Name: "datadog.apm.docker_lib_injection.success", Value: 1, Tags: []string{"language:jvm", "version:UNKNOWN"}, Rate: 1},
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			curCr := cr
			if d.cr != nil {
				curCr = d.cr
			}
			curConfigProps := d.configProps
			if curConfigProps == nil {
				curConfigProps = &ConfigProps{}
			}
			// clear each time
			cle.MS.Client = &captureClient{}
			cle.MS.StatsClient = &captureStatsClient{}
			pir, err := cle.Process(context.Background(), *curConfigProps, d.pi, curCr)
			var errMsg string
			if err != nil {
				errMsg = err.Error()
			}
			if diff := cmp.Diff(pir, d.pir, cmp.Comparer(pirComparator)); diff != "" {
				t.Error(diff)
			}
			if diff := cmp.Diff(errMsg, d.errMsg); diff != "" {
				t.Error(diff)
			}
			// check the telemetry
			telemetrySent := cle.MS.Client.(*captureClient).sent
			statsSent := cle.MS.StatsClient.(*captureStatsClient).sent
			fmt.Printf("%#v\n", telemetrySent)
			fmt.Printf("%#v\n", statsSent)

			if d.telemetryInfo != nil && len(telemetrySent) > 0 {
				if diff := cmp.Diff(telemetrySent[0], *d.telemetryInfo, cmp.Comparer(telemetryRequestComparator)); diff != "" {
					t.Error(diff)
				}
			} else {
				if d.telemetryInfo == nil && len(telemetrySent) > 0 {
					t.Errorf("unexpected telemetry sent: %#v", telemetrySent)
				}
				if d.telemetryInfo != nil && len(telemetrySent) == 0 {
					t.Errorf("expected telemetry not sent: %#v", d.telemetryInfo)
				}
			}

			if d.countInfo != nil && len(statsSent) > 0 {
				if diff := cmp.Diff(statsSent[0], *d.countInfo); diff != "" {
					t.Error(diff)
				}
			} else {
				if d.countInfo == nil && len(statsSent) > 0 {
					t.Errorf("unexpected stats sent: %#v", statsSent)
				}
				if d.countInfo != nil && len(statsSent) == 0 {
					t.Errorf("expected stats not sent: %#v", d.countInfo)
				}
			}
		})
	}
}

func telemetryRequestComparator(a, b telemetry.Request) bool {
	return a.APIVersion == b.APIVersion &&
		a.RequestType == b.RequestType &&
		a.SeqID == b.SeqID &&
		a.Application == b.Application &&
		a.Debug == b.Debug &&
		a.Payload.(*telemetry.Metrics).Namespace == b.Payload.(*telemetry.Metrics).Namespace &&
		a.Payload.(*telemetry.Metrics).LibVersion == b.Payload.(*telemetry.Metrics).LibVersion &&
		a.Payload.(*telemetry.Metrics).LibLanguage == b.Payload.(*telemetry.Metrics).LibLanguage &&
		a.Payload.(*telemetry.Metrics).Series[0].Metric == b.Payload.(*telemetry.Metrics).Series[0].Metric &&
		a.Payload.(*telemetry.Metrics).Series[0].Type == b.Payload.(*telemetry.Metrics).Series[0].Type &&
		a.Payload.(*telemetry.Metrics).Series[0].Common == b.Payload.(*telemetry.Metrics).Series[0].Common &&
		slices.Equal(a.Payload.(*telemetry.Metrics).Series[0].Tags, b.Payload.(*telemetry.Metrics).Series[0].Tags)
}

type captureClient struct {
	sent []telemetry.Request
}

func (c *captureClient) Submit(ctx context.Context, r *telemetry.Request) error {
	c.sent = append(c.sent, *r)
	return nil
}

type statsData struct {
	Name  string
	Value int64
	Tags  []string
	Rate  float64
}

type captureStatsClient struct {
	sent []statsData
}

func (c *captureStatsClient) Count(name string, value int64, tags []string, rate float64) error {
	c.sent = append(c.sent, statsData{name, value, tags, rate})
	return nil
}

func (c *captureStatsClient) Close() error {
	return nil
}

func TestCle_telementrySender(t *testing.T) {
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
	c := telemetry.NewClient(telemetry.ClientConfig{
		URL: server.URL,
	}, zap.NewNop())
	c.Client = server.Client()

	ms := telemetry.MetricSender{
		Client: c,
	}
	ms.StatsClient = &statsd.NoOpClient{}
	cle := CommandLineEvaluator{
		Logger:   zap.NewNop(),
		MS:       ms,
		Platform: telemetry.Direct,
	}
	data := []struct {
		name            string
		info            telemetryInfo
		expectedRequest telemetry.Request
		expectedNil     bool
	}{
		{
			name: "success",
			info: telemetryInfo{
				err: nil,
				si: telemetry.ServiceInfo{
					Service: "my_service",
					Env:     "prod",
					Version: "1.0",
				},
				ti: telemetry.TracerInfo{
					Language:        "jvm",
					TracerVersion:   "",
					LanguageVersion: "",
				},
			},
			expectedRequest: telemetry.Request{
				APIVersion:  "v1",
				RequestType: "generate-metrics",
				SeqID:       1,
				Application: telemetry.Application{
					ServiceName:     "my_service",
					Env:             "prod",
					ServiceVersion:  "1.0",
					TracerVersion:   "UNKNOWN",
					LanguageName:    "jvm",
					LanguageVersion: "UNKNOWN",
				},
				Payload: map[string]any{
					"lib_language": "jvm",
					"lib_version":  "UNKNOWN",
					"namespace":    "tracers",
					"series": []any{
						map[string]any{
							"common": true,
							"metric": "host_lib_injection.success",
							"points": []interface{}{
								[]interface{}{
									1.67155063e+09,
									1,
								},
							},
							"tags": nil,
							"type": "count",
						},
					},
				},
				Debug: false,
			},
		},
		{
			name: "failure",
			info: telemetryInfo{
				err: errors.New("error"),
				si: telemetry.ServiceInfo{
					Service: "my_service",
					Env:     "prod",
					Version: "1.0",
				},
				ti: telemetry.TracerInfo{
					Language:        "jvm",
					TracerVersion:   "",
					LanguageVersion: "",
				},
			},
			expectedRequest: telemetry.Request{
				APIVersion:  "v1",
				RequestType: "generate-metrics",
				SeqID:       1,
				Application: telemetry.Application{
					ServiceName:     "my_service",
					Env:             "prod",
					ServiceVersion:  "1.0",
					TracerVersion:   "UNKNOWN",
					LanguageName:    "jvm",
					LanguageVersion: "UNKNOWN",
				},
				Payload: map[string]any{
					"lib_language": "jvm",
					"lib_version":  "UNKNOWN",
					"namespace":    "tracers",
					"series": []any{
						map[string]any{
							"common": true,
							"metric": "host_lib_injection.failure",
							"points": []interface{}{
								[]interface{}{
									1.67155063e+09,
									1,
								},
							},
							"tags": nil,
							"type": "count",
						},
					},
				},
				Debug: false,
			},
		},
		{
			name: "dont_send",
			info: telemetryInfo{
				err: nil,
				si: telemetry.ServiceInfo{
					Service: "my_service",
					Env:     "prod",
					Version: "1.0",
				},
				ti: telemetry.TracerInfo{
					Language:        "",
					TracerVersion:   "",
					LanguageVersion: "",
				},
			},
			expectedNil: true,
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			content = nil
			cle.telemetrySender(context.Background(), d.info)
			if d.expectedNil {
				if len(content) != 0 {
					t.Fatal("shouldn't have sent to server")
				}
				return
			}
			var out telemetry.Request
			err := json.Unmarshal(content, &out)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(out, d.expectedRequest,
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
		})
	}
}

func Test_updateEnvs(t *testing.T) {
	data := []struct {
		name       string
		oldEnvs    []string
		newEnvs    []string
		resultEnvs []string
	}{
		{
			name:       "empty",
			oldEnvs:    []string{},
			newEnvs:    []string{},
			resultEnvs: []string{},
		},
		{
			name:       "add",
			oldEnvs:    []string{},
			newEnvs:    []string{"PYTHONPATH=1234"},
			resultEnvs: []string{"PYTHONPATH=1234"},
		},
		{
			name:       "replace single var",
			oldEnvs:    []string{"FOO=BAR"},
			newEnvs:    []string{"FOO=BAZ"},
			resultEnvs: []string{"FOO=BAZ"},
		},
		{
			name:       "replace two with same",
			oldEnvs:    []string{"FOO=BAR", "ABC=123"},
			newEnvs:    []string{"FOO=BAR", "ABC=456"},
			resultEnvs: []string{"FOO=BAR", "ABC=456"},
		},
		{
			name:       "replace duplicate",
			oldEnvs:    []string{"FOO=BAR", "ABC=123", "FOO=BAR", "FOO=BAR"},
			newEnvs:    []string{"FOO=BAZ"},
			resultEnvs: []string{"FOO=BAZ", "ABC=123", "FOO=BAZ", "FOO=BAZ"},
		},
		{
			name:       "replace and new",
			oldEnvs:    []string{"FOO=BAR", "FOO=BAR"},
			newEnvs:    []string{"FOO=BAZ", "ABC=123"},
			resultEnvs: []string{"FOO=BAZ", "FOO=BAZ", "ABC=123"},
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			result := UpdateEnvs(d.oldEnvs, d.newEnvs)
			if diff := cmp.Diff(result, d.resultEnvs); diff != "" {
				t.Error(diff)
			}
		})
	}
}
