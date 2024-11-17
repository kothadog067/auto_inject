package preload_go

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"

	"github.com/datadog/preload_go/libraryrequirements"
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

			var config *InjectConfig
			err := InjectCmd([]string{"glibc:2.35", "python"}, nil, InjectionConfig{},
				zap.NewNop(),
				WithInjectConfigHook(func(i *InjectConfig) { config = i }),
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

func Test_InjectCmd(t *testing.T) {
	data := []struct {
		name            string
		process         Process
		expected        []string
		cmdlineLanguage CmdlineLanguage
		err             error
	}{
		{
			name:    "empty command",
			process: Process{},
			err:     fmt.Errorf("invalid empty cmd"),
		},

		{
			name: "ok path",
			process: Process{
				cmd:  "/bin/ls",
				libc: libraryrequirements.LibC("musl:"),
			},
			err: nil,
		},
		{
			name: "ok path args",
			process: Process{
				cmd:  "/bin/ls",
				args: []string{"ls", "-lah", "/tmp"},
				libc: libraryrequirements.LibC("musl:"),
			},
<<<<<<< HEAD
			cmdlineLanguage: CmdlineLanguage{Language: ""},
=======
			cmdlineLanguage: CmdlineLanguage{Language: "", Version: Version{}},
>>>>>>> 39a97c7 (INPLAT-213: Modify the injector to detect node.js version correctly)
			err:             nil,
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			outputWritten := &atomic.Bool{}
			err := InjectCmd(d.process, InjectionConfig{}, zap.NewNop(), outputWritten, d.cmdlineLanguage)
			assert.Equal(t, d.err, err)
			if d.err == nil {
				assert.True(t, outputWritten.Load())
			}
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
			expectedOut: "\x00\x00\x00\x00\x00\x00\x00\x02\x00\x00\x00\x00\x00\x00\x00\x02x\x00\x00\x00\x00\x00\x00\x00\x00\x02y\x00\x00\x00\x00\x00\x00\x00\x00\x02r\x00\x00\x00\x00\x00\x00\x00\x00\x02w\x00",
		},
		{
			name:        "no_env",
			outEnvp:     nil,
			expectedOut: "\x00\x00\x00\x00\x00\x00\x00\x00",
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			r, w, _ := os.Pipe()
			_ = writeProcessOutput(w, d.outEnvp, &atomic.Bool{})
			w.Close()

			var buf bytes.Buffer
			_, _ = io.Copy(&buf, r)
			actual := buf.String()

			assert.Equal(t, d.expectedOut, actual)
		})
	}
}

func TestParseNullSeparatedBytes(t *testing.T) {
	type testCase struct {
		input    []byte
		expected []string
	}
	testCases := []testCase{
		{[]byte("a\x00b\x00c\x00"), []string{"a", "b", "c"}},
		{[]byte("\000"), []string{""}},
		{[]byte(""), []string{}},
	}
	for _, test := range testCases {
		assert.Equal(t, test.expected, parseNullSeparatedBytes(test.input))
	}

}
