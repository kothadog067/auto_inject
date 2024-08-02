package preload_go

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

/*
func Test_InjectCmdAgentURL(t *testing.T) {
	data := []struct {
		name               string
		envs               map[string]string
		expectedURL        string
		expectedSocketPath string
	}{
		{
			name: "DD_TRACE_AGENT_URL provided",
			envs: map[string]string{
				"DD_TRACE_AGENT_URL": "http://1.2.3.4:1234",
			},
			expectedURL: "http://1.2.3.4:1234/telemetry/proxy/api/v2/apmtelemetry",
		},
		{
			name: "DD_TRACE_AGENT_URL is a socket",
			envs: map[string]string{
				"DD_TRACE_AGENT_URL": "unix:///path/to/socket",
			},
			expectedURL:        "http://UDS__path_to_socket/telemetry/proxy/api/v2/apmtelemetry",
			expectedSocketPath: "/path/to/socket",
		},
		{
			name: "DD_TRACE_AGENT_URL provided",
			envs: map[string]string{
				"DD_TRACE_AGENT_URL": "http://1.2.3.4:1234",
			},
			expectedURL: "http://1.2.3.4:1234/telemetry/proxy/api/v2/apmtelemetry",
		},
		{
			name: "DD_AGENT_HOST set",
			envs: map[string]string{
				"DD_AGENT_HOST": "1.2.3.4",
			},
			expectedURL: "http://1.2.3.4:8126/telemetry/proxy/api/v2/apmtelemetry",
		},
		{
			name: "DD_AGENT_HOST and DD_TRACE_AGENT_PORT set",
			envs: map[string]string{
				"DD_AGENT_HOST":       "1.2.3.4",
				"DD_TRACE_AGENT_PORT": "1234",
			},
			expectedURL: "http://1.2.3.4:1234/telemetry/proxy/api/v2/apmtelemetry",
		},
		{
			name: "defaults (no socket)",
			envs: map[string]string{
				"DD_TRACE_AGENT_URL":  "",
				"DD_AGENT_HOST":       "",
				"DD_TRACE_AGENT_PORT": "",
			},
			expectedURL: "http://localhost:8126/telemetry/proxy/api/v2/apmtelemetry",
		},
	}

	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			envs := map[string]*string{}
			for k := range d.envs {
				if val, ok := os.LookupEnv(k); ok {
					envs[k] = &val
				} else {
					envs[k] = nil
				}
			}

			t.Cleanup(func() {
				for k, v := range envs {
					if v == nil {
						os.Unsetenv(k)
					} else {
						os.Setenv(k, *v)
					}
				}
			})

			for k, v := range d.envs {
				os.Setenv(k, v)
			}

			var config *InjectionConfig
			err := InjectCmd([]string{"glibc:2.35", "python"}, nil, InjectionConfig{},
				zap.NewNop(),
				WithInjectConfigHook(func(i *InjectionConfig) { config = i }),
				WithCLEHook(func(cle *CommandLineEvaluator) { cle.MS.Client = &captureClient{} }),
			)
			if err == nil {
				t.Error("expected this to fail just setting this up for telemetry config")
			}

			if config == nil {
				t.Error("expected injection hook to run and set config")
			}

			telClientConfig := config.TelemetryClientConfig(zap.NewNop())
			if telClientConfig.URL != d.expectedURL {
				t.Errorf("expected telemetry url to be '%s' got '%s'",
					d.expectedURL,
					telClientConfig.URL)
			}

			if telClientConfig.UnixDomainSocketPath != d.expectedSocketPath {
				t.Errorf("expected socket to be '%s' got '%s'",
					d.expectedSocketPath,
					telClientConfig.UnixDomainSocketPath)
			}

		})
	}
}*/

func Test_Inject(t *testing.T) {
	debRpmTmpDir := t.TempDir()
	// create directories for the libraries
	for _, lang := range []string{"java", "python", "ruby", "nodejs", "dotnet"} {
		_ = os.MkdirAll(filepath.Join(debRpmTmpDir, lang), 0755)
		// write version file for each language
		_ = os.WriteFile(filepath.Join(debRpmTmpDir, lang, "version"), []byte("1.37.0"), 0644)
	}
	javaPkgPath := filepath.Join(debRpmTmpDir, "java")
	javaToolOpts := fmt.Sprintf("-javaagent:%s/dd-java-agent.jar -XX:+IgnoreUnrecognizedVMOptions -XX:OnError=\"/tmp/datadog/java/dd_crash_uploader.sh %%p\" -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%%p.log -XX:OnOutOfMemoryError=\"/tmp/datadog/java/dd_oome_notifier.sh %%p\"", javaPkgPath)

	data := []struct {
		name string
		ic   InjectionConfig
		pi   ProcInfo
		ir   InjectResult
		err  error
	}{
		{
			name: "java jar",
			ic:   InjectionConfig{DebRpmPackagePath: debRpmTmpDir},
			pi:   ProcInfo{FileName: "/usr/bin/java", Args: []string{"java", "-jar", "myapp.jar"}},
			ir: InjectResult{
				EnvsToUpdate: []EnvVar{
					{Key: "DD_INJECTION_ENABLED", Value: "tracer,service_name"},
					{Key: "DD_TAGS", Value: "_dd.inject:true"},
					{Key: "JAVA_TOOL_OPTIONS", Value: javaToolOpts},
					{Key: "DD_TRACE_ENABLED", Value: "true"},
					{Key: "DD_LOGS_INJECTION", Value: "true"},
					{Key: "DD_TRACE_HEALTH_METRICS_ENABLED", Value: "true"},
					{Key: "DD_SERVICE", Value: "myapp"},
				},
				LibraryInfo: LibraryInfo{
					Name:    "jvm",
					Version: "1.37.0",
				},
				ServiceInfo: ServiceInfo{
					Name: "myapp",
				},
			},
		},
		{
			name: "java ignore - version",
			ic:   InjectionConfig{DebRpmPackagePath: debRpmTmpDir},
			pi:   ProcInfo{FileName: "/usr/bin/java", Args: []string{"java", "-version"}},
			ir:   InjectResult{EnvsToUpdate: nil},
			err:  IgnoreError{Reason: IgnoreReasonBuiltin, LibraryInfo: LibraryInfo{Name: "jvm", Version: "1.37.0"}},
		},
		{
			name: "java jar DD_SERVICE",
			ic:   InjectionConfig{DebRpmPackagePath: debRpmTmpDir},
			pi: ProcInfo{
				FileName: "/usr/bin/java",
				Args:     []string{"java", "-jar", "myapp.jar"},
				Envs:     []string{"DD_SERVICE=myapp2"},
			},
			ir: InjectResult{
				EnvsToUpdate: []EnvVar{
					{Key: "DD_INJECTION_ENABLED", Value: "tracer"},
					{Key: "DD_TAGS", Value: "_dd.inject:true"},
					{Key: "JAVA_TOOL_OPTIONS", Value: javaToolOpts},
					{Key: "DD_TRACE_ENABLED", Value: "true"},
					{Key: "DD_LOGS_INJECTION", Value: "true"},
					{Key: "DD_TRACE_HEALTH_METRICS_ENABLED", Value: "true"},
				},
				LibraryInfo: LibraryInfo{"jvm", "1.37.0"},
				ServiceInfo: ServiceInfo{Name: "myapp2"},
			},
		},
		{
			name: "java jar service java arg",
			ic:   InjectionConfig{DebRpmPackagePath: debRpmTmpDir},
			pi:   ProcInfo{FileName: "/bin/java", Args: []string{"java", "-jar", "-Ddd.service=myapp2", "myapp.jar"}},
			ir: InjectResult{
				EnvsToUpdate: []EnvVar{
					{Key: "DD_INJECTION_ENABLED", Value: "tracer"},
					{Key: "DD_TAGS", Value: "_dd.inject:true"},
					{Key: "JAVA_TOOL_OPTIONS", Value: javaToolOpts},
					{Key: "DD_TRACE_ENABLED", Value: "true"},
					{Key: "DD_LOGS_INJECTION", Value: "true"},
					{Key: "DD_TRACE_HEALTH_METRICS_ENABLED", Value: "true"},
				},
				LibraryInfo: LibraryInfo{"jvm", "1.37.0"},
			},
		},
		{
			name: "java tomcat should not have env var injected - multi-service",
			ic:   InjectionConfig{DebRpmPackagePath: debRpmTmpDir},
			pi: ProcInfo{
				FileName: "/usr/bin/java",
				Args: []string{
					"java",
					"-Djava.util.logging.config.file=testdata/tomcat/conf/logging.properties",
					"-Djava.util.logging.manager=org.apache.juli.ClassLoaderLogManager",
					"-Djdk.tls.ephemeralDHKeySize=2048",
					"-Djava.protocol.handler.pkgs=org.apache.catalina.webresources",
					"-Dorg.apache.catalina.security.SecurityListener.UMASK=0027",
					"--add-opens=java.base/java.lang=ALL-UNNAMED",
					"--add-opens=java.base/java.io=ALL-UNNAMED",
					"--add-opens=java.base/java.util=ALL-UNNAMED",
					"--add-opens=java.base/java.util.concurrent=ALL-UNNAMED",
					"--add-opens=java.rmi/sun.rmi.transport=ALL-UNNAMED",
					"-classpath",
					"testdata/tomcat/bin/bootstrap.jar:testdata/tomcat/bin/tomcat-juli.jar",
					"-Dcatalina.base=testdata/tomcat",
					"-Dcatalina.home=testdata/tomcat",
					"-Djava.io.tmpdir=testdata/tomcat/temp",
					"org.apache.catalina.startup.Bootstrap",
					"start",
				}},
			ir: InjectResult{
				EnvsToUpdate: []EnvVar{
					{Key: "DD_INJECTION_ENABLED", Value: "tracer"},
					{Key: "DD_TAGS", Value: "_dd.inject:true"},
					{Key: "JAVA_TOOL_OPTIONS", Value: javaToolOpts},
					{Key: "DD_TRACE_ENABLED", Value: "true"},
					{Key: "DD_LOGS_INJECTION", Value: "true"},
					{Key: "DD_TRACE_HEALTH_METRICS_ENABLED", Value: "true"},
				},
				LibraryInfo: LibraryInfo{"jvm", "1.37.0"},
			},
		},
		{
			name: "java tomcat (app not present) should have env var injected",
			ic:   InjectionConfig{DebRpmPackagePath: debRpmTmpDir},
			pi: ProcInfo{
				FileName: "/usr/bin/java",
				Args: []string{
					"java",
					"-Djava.util.logging.config.file=testdata/tomcat/conf/logging.properties",
					"-Djava.util.logging.manager=org.apache.juli.ClassLoaderLogManager",
					"-Djdk.tls.ephemeralDHKeySize=2048",
					"-Djava.protocol.handler.pkgs=org.apache.catalina.webresources",
					"-Dorg.apache.catalina.security.SecurityListener.UMASK=0027",
					"--add-opens=java.base/java.lang=ALL-UNNAMED",
					"--add-opens=java.base/java.io=ALL-UNNAMED",
					"--add-opens=java.base/java.util=ALL-UNNAMED",
					"--add-opens=java.base/java.util.concurrent=ALL-UNNAMED",
					"--add-opens=java.rmi/sun.rmi.transport=ALL-UNNAMED",
					"-classpath",
					"testdata/tomcat/bin/bootstrap.jar:testdata/tomcat2/bin/tomcat-juli.jar",
					"-Dcatalina.base=testdata2/tomcat",
					"-Dcatalina.home=testdata2/tomcat",
					"-Djava.io.tmpdir=testdata2/tomcat/temp",
					"org.apache.catalina.startup.Bootstrap",
					"start",
				}},
			ir: InjectResult{
				EnvsToUpdate: []EnvVar{
					{Key: "DD_INJECTION_ENABLED", Value: "tracer,service_name"},
					{Key: "DD_TAGS", Value: "_dd.inject:true"},
					{Key: "JAVA_TOOL_OPTIONS", Value: javaToolOpts},
					{Key: "DD_TRACE_ENABLED", Value: "true"},
					{Key: "DD_LOGS_INJECTION", Value: "true"},
					{Key: "DD_TRACE_HEALTH_METRICS_ENABLED", Value: "true"},
					{Key: "DD_SERVICE", Value: "catalina"},
				},
				LibraryInfo: LibraryInfo{
					Name:    "jvm",
					Version: "1.37.0",
				},
				ServiceInfo: ServiceInfo{Name: "catalina"},
			},
		},
	}

	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			ir, err := Inject(zap.NewNop(), d.ic, d.pi)
			assert.Equal(t, d.err, err)
			assert.Equal(t, d.ir, ir)
		})
	}
}
