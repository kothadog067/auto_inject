package preload_go

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"testing"

	"github.com/datadog/preload_go/telemetry"

	"github.com/google/go-cmp/cmp"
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

func Test_buildConfigReader(t *testing.T) {
	data := []struct {
		name   string
		envVar string
		cfg    InjectionConfig
		cr     ConfigReader
	}{
		{
			name:   "all_set",
			envVar: "LOCAL:/foo/bar",
			cfg: InjectionConfig{
				ConfigSources:    "BASIC",
				IgnoredProcesses: []string{},
				ServiceConfigs: []NamedConfig{
					{
						Name: ".*",
						Config: LibraryConfig{
							Version: 1,
						},
					},
				},
			},
			cr: DocumentConfigReader{
				Path: "/foo/bar",
			},
		},
		{
			name:   "all_set_env_off",
			envVar: "OFF",
			cfg: InjectionConfig{
				ConfigSources:    "BASIC",
				IgnoredProcesses: []string{},
				ServiceConfigs: []NamedConfig{
					{
						Name: ".*",
						Config: LibraryConfig{
							Version: 1,
						},
					},
				},
			},
			cr: nil,
		},
		{
			name:   "cfg_cs_set",
			envVar: "",
			cfg: InjectionConfig{
				ConfigSources: "OFF",
			},
			cr: nil,
		},
		{
			name:   "cfg_cs_service_configs_set",
			envVar: "",
			cfg: InjectionConfig{
				ConfigSources:    "LOCAL:/foo/bar",
				IgnoredProcesses: []string{},
				ServiceConfigs: []NamedConfig{
					{
						Name: ".*",
						Config: LibraryConfig{
							Version: 1,
						},
					},
				},
			},
			cr: MultiServiceConfigReader{
				ServiceConfigs: []NamedConfig{
					{
						Name: ".*",
						Config: LibraryConfig{
							Version: 1,
						},
					},
				},
				Default: DocumentConfigReader{
					Path: "/foo/bar",
				},
			},
		},
		{
			name:   "cfg_service_configs_set",
			envVar: "",
			cfg: InjectionConfig{
				ServiceConfigs: []NamedConfig{
					{
						Name: ".*",
						Config: LibraryConfig{
							Version: 1,
						},
					},
				},
			},
			cr: MultiServiceConfigReader{
				ServiceConfigs: []NamedConfig{
					{
						Name: ".*",
						Config: LibraryConfig{
							Version: 1,
						},
					},
				},
				Default: DefaultConfigReader{},
			},
		},
		{
			name:   "nothing_set",
			envVar: "",
			cfg:    InjectionConfig{},
			cr:     DefaultConfigReader{},
		},
	}
	logger := zap.NewNop()
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			cr := buildConfigReader(logger, d.cfg, d.envVar)
			if diff := cmp.Diff(cr, d.cr); diff != "" {
				t.Error(diff)
			}
		})
	}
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
			err:  nil,
		},
		{
			name: "ok libc path args",
			args: []string{"glibc:2.35", "/bin/ls", "-lah", "/tmp"},
			err:  nil,
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			err := InjectCmd(context.Background(), d.args, d.env, InjectionConfig{}, TestTelemetryClient{}, zap.NewNop())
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
