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
	"slices"
	"testing"

	"github.com/DataDog/datadog-go/v5/statsd"

	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/datadog/preload_go/telemetry"

	"github.com/google/go-cmp/cmp"
	"go.uber.org/zap"
)

func TestCLIEvaluator_ProcessNoInstallation(t *testing.T) {
	cle := NewCommandLineEvaluator(zap.NewNop(), "", telemetry.Docker, IgnoredArguments{})
	tempDir := t.TempDir()
	var cr ConfigReader = DefaultConfigReader{}
	data := []struct {
		name          string
		langName      string
		target        string
		cr            ConfigReader
		pi            ProcessInfo
		configProps   *ConfigProps
		pir           ProcessInfoResult
		errMsg        string
		telemetryInfo *telemetry.Request
		countInfo     *statsData
	}{
		{
			name:     "java",
			langName: "java",
			target:   "",
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-jar", "foo.jar"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "java",
					Args:     []string{"java", "-jar", "foo.jar"},
					Envs: []string{
						"JAVA_TOOL_OPTIONS=-javaagent:/opt/datadog/apm/library/java/dd-java-agent.jar -XX:OnError=/tmp/datadog/java/dd_crash_uploader.sh -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log",
						"DD_TRACE_AGENT_URL=unix://" + UnixDomainSocketPath,
						"DD_TRACE_ENABLED=true", "DD_LOGS_INJECTION=true",
						"DD_TRACE_HEALTH_METRICS_ENABLED=true",
						"DD_TAGS=_dd.injection.mode:docker",
						"DD_INJECTION_ENABLED=tracer",
					},
				},
				Found: true,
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
						},
					},
				},
				Debug: false},
			countInfo: &statsData{Name: "datadog.apm.docker_lib_injection.success", Value: 1, Tags: []string{"language:jvm", "version:UNKNOWN"}, Rate: 1},
		},
		{
			name:     "java_ignore",
			langName: "java",
			target:   "",
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-javaagent:/opt/datadog/apm/library/java/dd-java-agent.jar", "-jar", "foo.jar"},
			},
			pir:           ProcessInfoResult{},
			errMsg:        "skipping due to ignore rules for language java",
			telemetryInfo: nil,
			countInfo:     nil,
		},
		{
			name:     "java_already_injection_enabled",
			langName: "java",
			target:   "",
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-jar", "foo.jar"},
				Envs:     []string{"DD_SERVICE=foo", "DD_INJECTION_ENABLED=tracer,service_name"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "java",
					Args:     []string{"java", "-jar", "foo.jar"},
					Envs: []string{
						"JAVA_TOOL_OPTIONS=-javaagent:/opt/datadog/apm/library/java/dd-java-agent.jar -XX:OnError=/tmp/datadog/java/dd_crash_uploader.sh -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log",
						"DD_TRACE_AGENT_URL=unix://" + UnixDomainSocketPath,
						"DD_TRACE_ENABLED=true", "DD_LOGS_INJECTION=true",
						"DD_TRACE_HEALTH_METRICS_ENABLED=true",
						"DD_TAGS=_dd.injection.mode:docker",
						"DD_INJECTION_ENABLED=service_name,tracer",
						"DD_SERVICE=foo",
					},
				},
				Found: true,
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
						},
					},
				},
				Debug: false},
			countInfo: &statsData{Name: "datadog.apm.docker_lib_injection.success", Value: 1, Tags: []string{"language:jvm", "version:UNKNOWN"}, Rate: 1},
		},
		{
			name:     "java_tomcat",
			langName: "java",
			target:   "",
			configProps: &ConfigProps{
				ServiceNameGenerated: true,
				Service:              "catalina",
			},
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"/usr/bin/java", "-Djava.util.logging.config.file=/home/jon_bodner_datadoghq_com/launcher_sample_apps/apache-tomcat-9.0.63/conf/logging.properties", "-Djava.util.logging.manager=org.apache.juli.ClassLoaderLogManager", "-Djdk.tls.ephemeralDHKeySize=2048", "-Djava.protocol.handler.pkgs=org.apache.catalina.webresources", "-Dorg.apache.catalina.security.SecurityListener.UMASK=0027", "-Dignore.endorsed.dirs=", "-classpath", "/home/jon_bodner_datadoghq_com/launcher_sample_apps/apache-tomcat-9.0.63/bin/bootstrap.jar:/home/jon_bodner_datadoghq_com/launcher_sample_apps/apache-tomcat-9.0.63/bin/tomcat-juli.jar", "-Dcatalina.base=/home/jon_bodner_datadoghq_com/launcher_sample_apps/apache-tomcat-9.0.63", "-Dcatalina.home=/home/jon_bodner_datadoghq_com/launcher_sample_apps/apache-tomcat-9.0.63", "-Djava.io.tmpdir=/home/jon_bodner_datadoghq_com/launcher_sample_apps/apache-tomcat-9.0.63/temp", "org.apache.catalina.startup.Bootstrap", "start"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "java",
					Args:     []string{"/usr/bin/java", "-Djava.util.logging.config.file=/home/jon_bodner_datadoghq_com/launcher_sample_apps/apache-tomcat-9.0.63/conf/logging.properties", "-Djava.util.logging.manager=org.apache.juli.ClassLoaderLogManager", "-Djdk.tls.ephemeralDHKeySize=2048", "-Djava.protocol.handler.pkgs=org.apache.catalina.webresources", "-Dorg.apache.catalina.security.SecurityListener.UMASK=0027", "-Dignore.endorsed.dirs=", "-classpath", "/home/jon_bodner_datadoghq_com/launcher_sample_apps/apache-tomcat-9.0.63/bin/bootstrap.jar:/home/jon_bodner_datadoghq_com/launcher_sample_apps/apache-tomcat-9.0.63/bin/tomcat-juli.jar", "-Dcatalina.base=/home/jon_bodner_datadoghq_com/launcher_sample_apps/apache-tomcat-9.0.63", "-Dcatalina.home=/home/jon_bodner_datadoghq_com/launcher_sample_apps/apache-tomcat-9.0.63", "-Djava.io.tmpdir=/home/jon_bodner_datadoghq_com/launcher_sample_apps/apache-tomcat-9.0.63/temp", "org.apache.catalina.startup.Bootstrap", "start"},
					Envs: []string{
						"JAVA_TOOL_OPTIONS=-javaagent:/opt/datadog/apm/library/java/dd-java-agent.jar -XX:OnError=/tmp/datadog/java/dd_crash_uploader.sh -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log",
						"DD_TRACE_AGENT_URL=unix://" + UnixDomainSocketPath,
						"DD_TRACE_ENABLED=true", "DD_LOGS_INJECTION=true",
						"DD_TRACE_HEALTH_METRICS_ENABLED=true",
						"DD_TAGS=_dd.injection.mode:docker",
						"DD_INJECTION_ENABLED=tracer",
					},
				},
				Found: true,
			},
			errMsg: "",
			telemetryInfo: &telemetry.Request{
				APIVersion:  "v1",
				RequestType: "generate-metrics",
				SeqID:       1,
				Application: telemetry.Application{ServiceName: "catalina", Env: "", ServiceVersion: "", TracerVersion: "UNKNOWN", LanguageName: "jvm", LanguageVersion: "UNKNOWN"},
				Payload: &telemetry.Metrics{
					Namespace:   "tracers",
					LibLanguage: "jvm",
					LibVersion:  "UNKNOWN",
					Series: []telemetry.Series{
						{
							Metric: "docker_lib_injection.success",
							Type:   "count",
							Common: true,
						},
					},
				},
				Debug: false},
			countInfo: &statsData{Name: "datadog.apm.docker_lib_injection.success", Value: 1, Tags: []string{"language:jvm", "version:UNKNOWN"}, Rate: 1},
		},
		{
			name:     "java_with_dd_tags",
			langName: "java",
			target:   "",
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
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "java",
					Args:     []string{"java", "-jar", "foo.jar"},
					Envs: []string{
						"JAVA_TOOL_OPTIONS=-javaagent:/opt/datadog/apm/library/java/dd-java-agent.jar -XX:OnError=/tmp/datadog/java/dd_crash_uploader.sh -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log",
						"DD_TRACE_AGENT_URL=unix://" + UnixDomainSocketPath,
						"DD_TRACE_ENABLED=true", "DD_LOGS_INJECTION=true",
						"DD_TRACE_HEALTH_METRICS_ENABLED=true",
						"DD_TAGS=a:b,_dd.injection.mode:docker",
						"DD_INJECTION_ENABLED=tracer",
					},
				},
				Found: true,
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
						},
					},
				},
				Debug: false},
			countInfo: &statsData{Name: "datadog.apm.docker_lib_injection.success", Value: 1, Tags: []string{"language:jvm", "version:UNKNOWN"}, Rate: 1},
		},
		{
			name:     "java_bad",
			langName: "java",
			target:   "no_such_file",
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-jar", "foo.jar"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{},
				Found:       false,
			},
			errMsg: "java: no language support found",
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
							Metric: "docker_lib_injection.failure",
							Type:   "count",
							Common: true,
						},
					},
				},
				Debug: false},
			countInfo: &statsData{Name: "datadog.apm.docker_lib_injection.failure", Value: 1, Tags: []string{"language:jvm", "version:UNKNOWN"}, Rate: 1},
		},
		{
			name:     "node_bad",
			langName: "node",
			target:   "no_such_file",
			pi: ProcessInfo{
				FileName: "node",
				Args:     []string{"node", "index.js"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{},
				Found:       false,
			},
			errMsg:    "node: no language support found",
			countInfo: &statsData{Name: "datadog.apm.docker_lib_injection.failure", Value: 1, Tags: []string{"language:nodejs", "version:UNKNOWN"}, Rate: 1},
			telemetryInfo: &telemetry.Request{
				APIVersion:  "v1",
				RequestType: "generate-metrics",
				SeqID:       1,
				Application: telemetry.Application{ServiceName: "UNKNOWN", Env: "", ServiceVersion: "", TracerVersion: "UNKNOWN", LanguageName: "nodejs", LanguageVersion: "UNKNOWN"},
				Payload: &telemetry.Metrics{
					Namespace:   "tracers",
					LibLanguage: "nodejs",
					LibVersion:  "UNKNOWN",
					Series: []telemetry.Series{
						{
							Metric: "docker_lib_injection.failure",
							Type:   "count",
							Common: true,
						},
					},
				},
				Debug: false},
		},
		{
			name:     "nodemon_bad",
			langName: "nodemon",
			target:   "no_such_file",
			pi: ProcessInfo{
				FileName: "node",
				Args:     []string{"nodemon", "index.js"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{},
				Found:       false,
			},
			errMsg:    "nodemon: no language support found",
			countInfo: &statsData{Name: "datadog.apm.docker_lib_injection.failure", Value: 1, Tags: []string{"language:nodejs", "version:UNKNOWN"}, Rate: 1},
			telemetryInfo: &telemetry.Request{
				APIVersion:  "v1",
				RequestType: "generate-metrics",
				SeqID:       1,
				Application: telemetry.Application{ServiceName: "UNKNOWN", Env: "", ServiceVersion: "", TracerVersion: "UNKNOWN", LanguageName: "nodejs", LanguageVersion: "UNKNOWN"},
				Payload: &telemetry.Metrics{
					Namespace:   "tracers",
					LibLanguage: "nodejs",
					LibVersion:  "UNKNOWN",
					Series: []telemetry.Series{
						{
							Metric: "docker_lib_injection.failure",
							Type:   "count",
							Common: true,
						},
					},
				},
				Debug: false},
		},
		{
			name:     "dotnet_bad",
			langName: "dotnet",
			target:   "no_such_file",
			pi: ProcessInfo{
				FileName: "node",
				Args:     []string{"dotnet", "foo"},
				FindFile: findFile,
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{},
				Found:       false,
			},
			errMsg:    "dotnet: no language support found",
			countInfo: &statsData{Name: "datadog.apm.docker_lib_injection.failure", Value: 1, Tags: []string{"language:dotnet", "version:UNKNOWN"}, Rate: 1},
			telemetryInfo: &telemetry.Request{
				APIVersion:  "v1",
				RequestType: "generate-metrics",
				SeqID:       1,
				Application: telemetry.Application{ServiceName: "UNKNOWN", Env: "", ServiceVersion: "", TracerVersion: "UNKNOWN", LanguageName: "dotnet", LanguageVersion: "UNKNOWN"},
				Payload: &telemetry.Metrics{
					Namespace:   "tracers",
					LibLanguage: "dotnet",
					LibVersion:  "UNKNOWN",
					Series: []telemetry.Series{
						{
							Metric: "docker_lib_injection.failure",
							Type:   "count",
							Common: true,
						},
					},
				},
				Debug: false},
		},
		{
			name:     "python_bad",
			langName: "python",
			target:   "no_such_file",
			pi: ProcessInfo{
				FileName: "python",
				Args:     []string{"python", "foo.py"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{},
				Found:       false,
			},
			errMsg:    "python: no language support found",
			countInfo: &statsData{Name: "datadog.apm.docker_lib_injection.failure", Value: 1, Tags: []string{"language:python", "version:UNKNOWN"}, Rate: 1},
			telemetryInfo: &telemetry.Request{
				APIVersion:  "v1",
				RequestType: "generate-metrics",
				SeqID:       1,
				Application: telemetry.Application{ServiceName: "UNKNOWN", Env: "", ServiceVersion: "", TracerVersion: "UNKNOWN", LanguageName: "python", LanguageVersion: "UNKNOWN"},
				Payload: &telemetry.Metrics{
					Namespace:   "tracers",
					LibLanguage: "python",
					LibVersion:  "UNKNOWN",
					Series: []telemetry.Series{
						{
							Metric: "docker_lib_injection.failure",
							Type:   "count",
							Common: true,
						},
					},
				},
				Debug: false},
		},
		{
			name:     "python3_bad",
			langName: "python3",
			target:   "no_such_file",
			pi: ProcessInfo{
				FileName: "python3",
				Args:     []string{"python3", "foo.py"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{},
				Found:       false,
			},
			errMsg:    "python3: no language support found",
			countInfo: &statsData{Name: "datadog.apm.docker_lib_injection.failure", Value: 1, Tags: []string{"language:python", "version:UNKNOWN"}, Rate: 1},
			telemetryInfo: &telemetry.Request{
				APIVersion:  "v1",
				RequestType: "generate-metrics",
				SeqID:       1,
				Application: telemetry.Application{ServiceName: "UNKNOWN", Env: "", ServiceVersion: "", TracerVersion: "UNKNOWN", LanguageName: "python", LanguageVersion: "UNKNOWN"},
				Payload: &telemetry.Metrics{
					Namespace:   "tracers",
					LibLanguage: "python",
					LibVersion:  "UNKNOWN",
					Series: []telemetry.Series{
						{
							Metric: "docker_lib_injection.failure",
							Type:   "count",
							Common: true,
						},
					},
				},
				Debug: false},
		},
		{
			name:     "BuildPackJava",
			langName: "buildpackjava",
			target:   "",
			pi: ProcessInfo{
				FileName: "/cnb/process/web",
				Args:     []string{"/cnb/process/web"},
			},
			configProps: &ConfigProps{
				Env:     "dev",
				Service: "test-image",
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
					Envs: []string{
						fmt.Sprintf("JAVA_TOOL_OPTIONS=-javaagent:%s/java/dd-java-agent.jar -XX:OnError=/tmp/datadog/java/dd_crash_uploader.sh -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%%p.log", LibrariesInstallBase),
						"DD_TRACE_AGENT_URL=unix://" + UnixDomainSocketPath,
						"DD_TRACE_ENABLED=true", "DD_LOGS_INJECTION=true",
						"DD_TRACE_HEALTH_METRICS_ENABLED=true",
						"DD_TAGS=_dd.injection.mode:docker",
						"DD_SERVICE=test-image",
						"DD_ENV=dev",
						"DD_VERSION=0.1",
						"DD_INJECTION_ENABLED=tracer",
					},
				},
				Found: true,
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
						},
					},
				},
				Debug: false},
			countInfo: &statsData{Name: "datadog.apm.docker_lib_injection.success", Value: 1, Tags: []string{"language:jvm", "version:UNKNOWN"}, Rate: 1},
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			if d.target != "" {
				cle.InstallationLocations[d.langName] = d.target
			} else {
				cle.InstallationLocations[d.langName] = tempDir
			}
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

type EmptyConfigReader struct{}

func (ecr EmptyConfigReader) GetConfig(_ context.Context, _ ConfigProps) (Config, error) {
	return Config{}, nil
}

func TestCommandLineEvaluator_buildOutEnvp(t *testing.T) {
	pathToCut := fmt.Sprintf("%s/%s", BinaryInstallPath, "musl-launcher.preload.so")
	data := []struct {
		name         string
		cfg          ConfigReader
		existingEnvp []string
		outEnvp      []string
	}{
		{
			name:         "empty_config",
			cfg:          EmptyConfigReader{},
			existingEnvp: []string{"DD_TRACE_SAMPLE_RATE=0.5"},
			outEnvp: []string{"DD_TRACE_SAMPLE_RATE=0.5", "DD_TAGS=_dd.injection.mode:host",
				"DD_TRACE_AGENT_URL=unix:///opt/datadog/apm/inject/run/apm.socket",
				"JAVA_TOOL_OPTIONS=-javaagent:/opt/datadog/apm/library/java/dd-java-agent.jar -XX:OnError=/tmp/datadog/java/dd_crash_uploader.sh -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log",
			},
		},
		{
			name:         "default_config",
			cfg:          DefaultConfigReader{},
			existingEnvp: []string{"DD_TRACE_SAMPLE_RATE=0.5", "FOO=BAR", "MONO_VALUE"},
			outEnvp: []string{
				"DD_TRACE_SAMPLE_RATE=0.5",
				"DD_TRACE_ENABLED=true",
				"DD_LOGS_INJECTION=true",
				"DD_TRACE_HEALTH_METRICS_ENABLED=true",
				"DD_TAGS=_dd.injection.mode:host",
				"FOO=BAR",
				"MONO_VALUE=",
				"DD_TRACE_AGENT_URL=unix:///opt/datadog/apm/inject/run/apm.socket",
				"JAVA_TOOL_OPTIONS=-javaagent:/opt/datadog/apm/library/java/dd-java-agent.jar -XX:OnError=/tmp/datadog/java/dd_crash_uploader.sh -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log",
			},
		},
		{
			name:         "default_config_ld_preload_musl",
			cfg:          DefaultConfigReader{},
			existingEnvp: []string{"DD_TRACE_SAMPLE_RATE=0.5", "FOO=BAR", "MONO_VALUE", "LD_PRELOAD=" + pathToCut},
			outEnvp: []string{
				"LD_PRELOAD=",
				"DD_TRACE_SAMPLE_RATE=0.5",
				"DD_TRACE_ENABLED=true",
				"DD_LOGS_INJECTION=true",
				"DD_TRACE_HEALTH_METRICS_ENABLED=true",
				"DD_TAGS=_dd.injection.mode:host",
				"FOO=BAR",
				"MONO_VALUE=",
				"DD_TRACE_AGENT_URL=unix:///opt/datadog/apm/inject/run/apm.socket",
				"JAVA_TOOL_OPTIONS=-javaagent:/opt/datadog/apm/library/java/dd-java-agent.jar -XX:OnError=/tmp/datadog/java/dd_crash_uploader.sh -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log",
			},
		},
		{
			name:         "default_config_ld_preload_not_musl",
			cfg:          DefaultConfigReader{},
			existingEnvp: []string{"DD_TRACE_SAMPLE_RATE=0.5", "FOO=BAR", "MONO_VALUE", "LD_PRELOAD=path/to/lib.so"},
			outEnvp: []string{
				"LD_PRELOAD=path/to/lib.so",
				"DD_TRACE_SAMPLE_RATE=0.5",
				"DD_TRACE_ENABLED=true",
				"DD_LOGS_INJECTION=true",
				"DD_TRACE_HEALTH_METRICS_ENABLED=true",
				"DD_TAGS=_dd.injection.mode:host",
				"FOO=BAR",
				"MONO_VALUE=",
				"DD_TRACE_AGENT_URL=unix:///opt/datadog/apm/inject/run/apm.socket",
				"JAVA_TOOL_OPTIONS=-javaagent:/opt/datadog/apm/library/java/dd-java-agent.jar -XX:OnError=/tmp/datadog/java/dd_crash_uploader.sh -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log",
			},
		},
		{
			name:         "default_config_ld_preload_musl_plus",
			cfg:          DefaultConfigReader{},
			existingEnvp: []string{"DD_TRACE_SAMPLE_RATE=0.5", "FOO=BAR", "MONO_VALUE", "LD_PRELOAD=path/to/lib.so:" + pathToCut},
			outEnvp: []string{
				"LD_PRELOAD=path/to/lib.so",
				"DD_TRACE_SAMPLE_RATE=0.5",
				"DD_TRACE_ENABLED=true",
				"DD_LOGS_INJECTION=true",
				"DD_TRACE_HEALTH_METRICS_ENABLED=true",
				"DD_TAGS=_dd.injection.mode:host",
				"FOO=BAR",
				"MONO_VALUE=",
				"DD_TRACE_AGENT_URL=unix:///opt/datadog/apm/inject/run/apm.socket",
				"JAVA_TOOL_OPTIONS=-javaagent:/opt/datadog/apm/library/java/dd-java-agent.jar -XX:OnError=/tmp/datadog/java/dd_crash_uploader.sh -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log",
			},
		},
		{
			name:         "default_config_existing_java_tool_options",
			cfg:          DefaultConfigReader{},
			existingEnvp: []string{"DD_TRACE_SAMPLE_RATE=0.5", "FOO=BAR", "MONO_VALUE", "JAVA_TOOL_OPTIONS=-Xasddf"},
			outEnvp: []string{
				"DD_TRACE_SAMPLE_RATE=0.5",
				"DD_TRACE_ENABLED=true",
				"DD_LOGS_INJECTION=true",
				"DD_TRACE_HEALTH_METRICS_ENABLED=true",
				"DD_TAGS=_dd.injection.mode:host",
				"FOO=BAR",
				"MONO_VALUE=",
				"DD_TRACE_AGENT_URL=unix:///opt/datadog/apm/inject/run/apm.socket",
				"JAVA_TOOL_OPTIONS=-javaagent:/opt/datadog/apm/library/java/dd-java-agent.jar -XX:OnError=/tmp/datadog/java/dd_crash_uploader.sh -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log -Xasddf",
			},
		},
		{
			name: "default_config_existing_java_tool_options_long",
			cfg:  DefaultConfigReader{},
			existingEnvp: []string{"DD_TRACE_SAMPLE_RATE=0.5", "FOO=BAR", "MONO_VALUE",
				// this needs to be at least 965 characters long
				"JAVA_TOOL_OPTIONS=" + buildString(966),
			},
			outEnvp: []string{
				"DD_TRACE_SAMPLE_RATE=0.5",
				"DD_TRACE_ENABLED=true",
				"DD_LOGS_INJECTION=true",
				"DD_TRACE_HEALTH_METRICS_ENABLED=true",
				"DD_TAGS=_dd.injection.mode:host",
				"FOO=BAR",
				"MONO_VALUE=",
				"DD_TRACE_AGENT_URL=unix:///opt/datadog/apm/inject/run/apm.socket",
				// this needs to be at least 965 characters long
				"JAVA_TOOL_OPTIONS=" + buildString(966),
			},
		},
		{
			name:         "file_config",
			cfg:          DocumentConfigReader{Path: "testdata/dd_config.yaml"},
			existingEnvp: []string{"DD_TRACE_SAMPLE_RATE=0.5", "FOO2=BAR2", "MONO_VALUE"},
			outEnvp: []string{
				"DD_SERVICE_MAPPING=mysql:super_db, postgres:my_pg",
				"DD_TRACE_SAMPLE_RATE=0.5",
				"DD_TRACE_ENABLED=true",
				"DD_TRACE_HEALTH_METRICS_ENABLED=true",
				"DD_TAGS=a=b,foo,_dd.injection.mode:host",
				"DD_TRACE_AGENT_TIMEOUT=1",
				"DD_TRACE_PARTIAL_FLUSH_MIN_SPANS=1",
				"FOO=BAR",
				"FOO2=BAR2",
				"MONO_VALUE=",
				"DD_TRACE_AGENT_URL=unix:///opt/datadog/apm/inject/run/apm.socket",
				"JAVA_TOOL_OPTIONS=-javaagent:/opt/datadog/apm/library/java/dd-java-agent.jar -XX:OnError=/tmp/datadog/java/dd_crash_uploader.sh -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log",
			},
		},
		{
			name:         "file_config_override",
			cfg:          DocumentConfigReader{Path: "testdata/dd_config2.yaml"},
			existingEnvp: []string{"DD_TRACE_SAMPLE_RATE=0.5"},
			outEnvp: []string{
				"DD_SERVICE_MAPPING=mysql:super_db, postgres:my_pg",
				"DD_TRACE_SAMPLE_RATE=0.70",
				"DD_TRACE_ENABLED=true",
				"DD_TRACE_HEALTH_METRICS_ENABLED=true",
				"DD_TAGS=a=b,foo,_dd.injection.mode:host",
				"DD_TRACE_AGENT_TIMEOUT=1",
				"DD_TRACE_PARTIAL_FLUSH_MIN_SPANS=1",
				"FOO=BAR",
				"DD_TRACE_AGENT_URL=unix:///opt/datadog/apm/inject/run/apm.socket",
				"JAVA_TOOL_OPTIONS=-javaagent:/opt/datadog/apm/library/java/dd-java-agent.jar -XX:OnError=/tmp/datadog/java/dd_crash_uploader.sh -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log",
			},
		},
	}
	cle := CommandLineEvaluator{Platform: telemetry.Direct, Logger: zap.NewNop()}
	lp := Java{}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			cfg, err := d.cfg.GetConfig(context.Background(), ConfigProps{})
			if err != nil {
				t.Fatal(err)
			}
			_, lsEnv := lp.LanguageSupport()
			_, additionalEnvs := lp.Configuration(cfg)
			additionalEnvs = append(additionalEnvs, lsEnv...)
			outEnvp := cle.buildOutEnvp(d.existingEnvp, additionalEnvs, cfg.OverrideEnvVars)
			less := func(a, b string) bool { return a < b }
			if diff := cmp.Diff(outEnvp, d.outEnvp, cmpopts.SortSlices(less)); diff != "" {
				t.Error(diff)
			}
		})
	}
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
		Logger:                zap.NewNop(),
		Languages:             nil,
		InstallationLocations: nil,
		MS:                    ms,
		Platform:              telemetry.Direct,
		Alternatives:          nil,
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
					Language:        "java",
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
					Language:        "java",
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

func buildString(strlen int) string {
	b := make([]byte, strlen)
	for i := 0; i < strlen; i++ {
		b[i] = byte('A')
	}
	return string(b)
}

func Test_removeMuslPreloadLib(t *testing.T) {
	pathToCut := fmt.Sprintf("%s/%s", BinaryInstallPath, "musl-launcher.preload.so")
	data := []struct {
		name  string
		value string
		out   string
	}{
		{
			name:  "works",
			value: pathToCut,
			out:   "",
		},
		{
			name:  "not_there",
			value: "my/path/to/lib.so:another/path/lib.so space/separate/lib.so",
			out:   "my/path/to/lib.so another/path/lib.so space/separate/lib.so",
		},
		{
			name:  "middle",
			value: "my/path/to/lib.so:another/path/lib.so " + pathToCut + " space/separate/lib.so",
			out:   "my/path/to/lib.so another/path/lib.so space/separate/lib.so",
		},
		{
			name:  "end",
			value: "my/path/to/lib.so:another/path/lib.so space/separate/lib.so " + pathToCut,
			out:   "my/path/to/lib.so another/path/lib.so space/separate/lib.so",
		},
		{
			name:  "start",
			value: pathToCut + ":my/path/to/lib.so:another/path/lib.so space/separate/lib.so",
			out:   "my/path/to/lib.so another/path/lib.so space/separate/lib.so",
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			out := removeMuslPreloadLib(d.value)
			if diff := cmp.Diff(d.out, out); diff != "" {
				t.Error(diff)
			}
		})
	}
}
