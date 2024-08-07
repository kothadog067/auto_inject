package preload_go

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

/*
func TestCLIEvaluator_ProcessNoInstallation(t *testing.T) {
	tempDir := t.TempDir()
	// create directories for the libraries
	for _, lang := range []string{"java", "python", "ruby", "nodejs", "dotnet"} {
		_ = os.MkdirAll(filepath.Join(tempDir, lang), 0755)
	}
	ic := InjectConfig{
		ImmediateTelemetry:   true,
		Platform:             preload_go.PlatformDocker,
		IgnoredArguments:     IgnoredArguments{},
		InstallerPackagePath: tempDir,
		DebRpmPackagePath:    tempDir,
	}
	cle := NewCommandLineEvaluator(zap.NewNop(), ic)
	data := []struct {
		name          string
		langName      string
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
					{Key: "JAVA_TOOL_OPTIONS", Value: "-javaagent:" + filepath.Join(tempDir, "java", "dd-java-agent.jar") + " -XX:+IgnoreUnrecognizedVMOptions -XX:OnError=\"/tmp/datadog/java/dd_crash_uploader.sh %p\" -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log -XX:OnOutOfMemoryError=\"/tmp/datadog/java/dd_oome_notifier.sh %p\""},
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
					{Key: "JAVA_TOOL_OPTIONS", Value: "-javaagent:" + filepath.Join(tempDir, "java", "dd-java-agent.jar") + " -XX:+IgnoreUnrecognizedVMOptions -XX:OnError=\"/tmp/datadog/java/dd_crash_uploader.sh %p\" -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log -XX:OnOutOfMemoryError=\"/tmp/datadog/java/dd_oome_notifier.sh %p\""},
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
			curConfigProps := d.configProps
			if curConfigProps == nil {
				curConfigProps = &ConfigProps{}
			}
			// clear each time
			cle.MS.Client = &captureClient{}
			pir, err := cle.Process(context.Background(), *curConfigProps, d.pi, LibraryConfig{})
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
			fmt.Printf("%#v\n", telemetrySent)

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
		})
	}
}
*/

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
