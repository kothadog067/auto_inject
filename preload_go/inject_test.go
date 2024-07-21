package preload_go

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"testing"

	"github.com/datadog/preload_go/telemetry"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

type TestTelemetryClient struct {
}

func (tc TestTelemetryClient) Incr(telemetry.TelemetryInfo, string, float64, []string) {
}

func (tc TestTelemetryClient) Flush(context.Context) error {
	return nil
}

func Test_InjectCmd(t *testing.T) {
	data := []struct {
		name     string
		args     []string
		env      []string
		expected []string
		err      error
	}{
		{
			name: "wrong zero args",
			args: []string{},
			err:  fmt.Errorf("invalid number of args, at least 2 args (libc, filename) are required; got 0"),
		},
		{
			name: "wrong one arg",
			args: []string{"/bin/ls"},
			err:  fmt.Errorf("invalid number of args, at least 2 args (libc, filename) are required; got 1"),
		},
		{
			name: "ok libc path",
			args: []string{"glibc:2.35", "/bin/ls"},
			err:  IgnoreError{Reason: IgnoreReasonBuiltinProc},
		},
		{
			name: "ok libc path args",
			args: []string{"glibc:2.35", "/bin/ls", "-lah", "/tmp"},
			err:  IgnoreError{Reason: IgnoreReasonBuiltinProc},
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			err := InjectCmd(d.args, d.env, InjectorConfig{}, TestTelemetryClient{}, zap.NewNop())
			assert.Equal(t, d.err, err)
		})
	}

}

func Test_writeFile(t *testing.T) {
	data := []struct {
		name        string
		outEnvp     []EnvVar
		expectedOut string
	}{
		{
			name:        "all_fields",
			outEnvp:     []EnvVar{{Key: "x", Value: "y"}, {Key: "r", Value: "w"}},
			expectedOut: "\x81\xa4envs\x92\x82\xa1k\xc4\x01x\xa1v\xc4\x01y\x82\xa1k\xc4\x01r\xa1v\xc4\x01w",
		},
		{
			name:        "no_env",
			outEnvp:     nil,
			expectedOut: "\x81\xa4envs\x90",
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			r, w, _ := os.Pipe()
			writeProcessOutput(w, d.outEnvp)
			w.Close()

			var buf bytes.Buffer
			io.Copy(&buf, r)
			actual := buf.String()

			assert.Equal(t, d.expectedOut, actual)
		})
	}
}

func Test_Inject(t *testing.T) {
	data := []struct {
		name string
		ic   InjectorConfig
		pi   ProcInfo
		ir   InjectResult
		err  error
	}{
		{
			name: "java jar",
			ic:   InjectorConfig{DebRpmPackagePath: DebRPMLibraryPath},
			pi:   ProcInfo{Args: []string{"java", "-jar", "myapp.jar"}},
			ir: InjectResult{
				EnvsToUpdate: []EnvVar{
					{Key: "DD_TRACE_ENABLED", Value: "true"},
					{Key: "DD_LOGS_INJECTION", Value: "true"},
					{Key: "DD_TRACE_HEALTH_METRICS_ENABLED", Value: "true"},
					{Key: "DD_TAGS", Value: "_dd.inject:true"},
					{Key: "DD_SERVICE", Value: "myapp"},
					{Key: "DD_INJECTION_ENABLED", Value: "tracer,service_name"},
					{Key: "JAVA_TOOL_OPTIONS", Value: "-javaagent:/opt/datadog/apm/library/java/dd-java-agent.jar -XX:OnError=/tmp/datadog/java/dd_crash_uploader.sh -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log"},
				},
				LibraryInfo: LibraryInfo{
					Name:    "jvm",
					Version: "1.37.0\n",
				},
				ServiceInfo: ServiceInfo{
					Name: "myapp",
				},
			},
		},
		{
			name: "java jar DD_SERVICE",
			ic: InjectorConfig{
				DebRpmPackagePath: DebRPMLibraryPath,
			},
			pi: ProcInfo{
				Args: []string{"java", "-jar", "myapp.jar"},
				Envs: []string{"DD_SERVICE=myapp2"},
			},
			ir: InjectResult{
				EnvsToUpdate: []EnvVar{
					{Key: "DD_TRACE_ENABLED", Value: "true"},
					{Key: "DD_LOGS_INJECTION", Value: "true"},
					{Key: "DD_TRACE_HEALTH_METRICS_ENABLED", Value: "true"},
					{Key: "DD_TAGS", Value: "_dd.inject:true"},
					{Key: "DD_INJECTION_ENABLED", Value: "tracer,service_name"},
					{Key: "JAVA_TOOL_OPTIONS", Value: "-javaagent:/opt/datadog/apm/library/java/dd-java-agent.jar -XX:OnError=/tmp/datadog/java/dd_crash_uploader.sh -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log"},
				},
				LibraryInfo: LibraryInfo{
					Name:    "jvm",
					Version: "1.37.0\n",
				},
				ServiceInfo: ServiceInfo{
					Name: "myapp2",
				},
			},
		},
		{
			name: "java jar service java arg",
			ic:   InjectorConfig{DebRpmPackagePath: DebRPMLibraryPath},
			pi:   ProcInfo{Args: []string{"java", "-jar", "-Ddd.service=myapp2", "myapp.jar"}},
			ir: InjectResult{
				EnvsToUpdate: []EnvVar{
					{Key: "DD_TRACE_ENABLED", Value: "true"},
					{Key: "DD_LOGS_INJECTION", Value: "true"},
					{Key: "DD_TRACE_HEALTH_METRICS_ENABLED", Value: "true"},
					{Key: "DD_TAGS", Value: "_dd.inject:true"},
					{Key: "DD_INJECTION_ENABLED", Value: "tracer"},
					{Key: "JAVA_TOOL_OPTIONS", Value: "-javaagent:/opt/datadog/apm/library/java/dd-java-agent.jar -XX:OnError=/tmp/datadog/java/dd_crash_uploader.sh -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log"},
				},
				LibraryInfo: LibraryInfo{
					Name:    "jvm",
					Version: "1.37.0\n",
				},
			},
		},
		{
			name: "java tomcat should not have env var injected - multi-service",
			ic:   InjectorConfig{DebRpmPackagePath: DebRPMLibraryPath},
			pi: ProcInfo{Args: []string{
				"/usr/bin/java",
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
					{Key: "DD_TRACE_ENABLED", Value: "true"},
					{Key: "DD_LOGS_INJECTION", Value: "true"},
					{Key: "DD_TRACE_HEALTH_METRICS_ENABLED", Value: "true"},
					{Key: "DD_TAGS", Value: "_dd.inject:true"},
					{Key: "DD_INJECTION_ENABLED", Value: "tracer"},
					{Key: "JAVA_TOOL_OPTIONS", Value: "-javaagent:/opt/datadog/apm/library/java/dd-java-agent.jar -XX:OnError=/tmp/datadog/java/dd_crash_uploader.sh -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log"},
				},
				LibraryInfo: LibraryInfo{
					Name:    "jvm",
					Version: "1.37.0\n",
				},
			},
		},
		{
			name: "java tomcat (app not present) should have env var injected",
			ic:   InjectorConfig{DebRpmPackagePath: DebRPMLibraryPath},
			pi: ProcInfo{Args: []string{
				"/usr/bin/java",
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
					{Key: "DD_TRACE_ENABLED", Value: "true"},
					{Key: "DD_LOGS_INJECTION", Value: "true"},
					{Key: "DD_TRACE_HEALTH_METRICS_ENABLED", Value: "true"},
					{Key: "DD_TAGS", Value: "_dd.inject:true"},
					{Key: "DD_SERVICE", Value: "catalina"},
					{Key: "DD_INJECTION_ENABLED", Value: "tracer,service_name"},
					{Key: "JAVA_TOOL_OPTIONS", Value: "-javaagent:/opt/datadog/apm/library/java/dd-java-agent.jar -XX:OnError=/tmp/datadog/java/dd_crash_uploader.sh -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log"},
				},
				LibraryInfo: LibraryInfo{
					Name:    "jvm",
					Version: "1.37.0\n",
				},
				ServiceInfo: ServiceInfo{Name: "catalina"},
			},
		},
	}

	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			ir, err := Inject(d.ic, d.pi)
			assert.Equal(t, d.err, err)
			assert.Equal(t, d.ir, ir)
		})
	}
}
