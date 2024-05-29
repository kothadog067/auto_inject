package docker

import (
	"io"
	"os"
	"testing"

	"github.com/datadog/preload_go"

	"github.com/docker/docker/client"

	"github.com/google/go-cmp/cmp"
)

func TestGetConfig(t *testing.T) {
	dockerHost := client.DefaultDockerHost
	if envHost, ok := os.LookupEnv("DOCKER_HOST"); ok {
		dockerHost = envHost
	}

	data := []struct {
		name string
		file string
		cfg  Config
	}{
		{
			name: "default",
			file: "",
			cfg:  GetDefaultConfig(),
		},
		{
			name: "all_settings_json",
			file: `
{
	"library_inject": true,
	"log_level": "debug",
	"runtimes": ["asdf", "zxcv"],
	"output_paths": ["qwerty"],
	"config_sources": "BASIC"
}
`,
			cfg: Config{
				LogLevel:          "debug",
				Runtimes:          []string{"asdf", "zxcv"},
				OutputPaths:       []string{"qwerty"},
				ConfigSources:     "BASIC",
				Host:              dockerHost,
				GenerateDDService: true,
			},
		},
		{
			name: "all_settings_yaml",
			file: `
---
log_level: debug
runtimes:
- asdf
- zxcv
output_paths:
- qwerty
config_sources: BASIC
`,
			cfg: Config{
				LogLevel:          "debug",
				Runtimes:          []string{"asdf", "zxcv"},
				OutputPaths:       []string{"qwerty"},
				ConfigSources:     "BASIC",
				Host:              dockerHost,
				GenerateDDService: true,
			},
		},
		{
			name: "some_settings_yaml",
			file: `
---
log_level: debug
config_sources: BASIC
`,
			cfg: Config{
				LogLevel:          "debug",
				Runtimes:          []string{"docker-runc", "runc"},
				OutputPaths:       []string{"stderr"},
				ConfigSources:     "BASIC",
				Host:              dockerHost,
				GenerateDDService: true,
			},
		},
		{
			name: "full_host",
			file: `
---
log_level: debug
config_sources: BASIC
docker_socket: unix:///foo/bar/docker.socket
`,
			cfg: Config{
				LogLevel:          "debug",
				Runtimes:          []string{"docker-runc", "runc"},
				OutputPaths:       []string{"stderr"},
				ConfigSources:     "BASIC",
				Host:              "unix:///foo/bar/docker.socket",
				GenerateDDService: true,
			},
		},
		{
			name: "host_no_unix",
			file: `
---
log_level: debug
config_sources: BASIC
docker_socket: /foo/bar/docker.socket
`,
			cfg: Config{
				LogLevel:          "debug",
				Runtimes:          []string{"docker-runc", "runc"},
				OutputPaths:       []string{"stderr"},
				ConfigSources:     "BASIC",
				Host:              "unix:///foo/bar/docker.socket",
				GenerateDDService: true,
			},
		},
		{
			name: "extra_configs",
			file: `
---
log_level: debug
config_sources: BASIC
image_configs:
- name: github.com/datadog/image:tag
  config:
    version: 1
    tracing_enabled: true
    log_injection_enabled: true
    health_metrics_enabled: true
    runtime_metrics_enabled: true
    tracing_sampling_rate: 1
    tracing_rate_limit: 100
- name: image:tag
  config:
    version: 1
    tracing_enabled: true
    log_injection_enabled: true
    health_metrics_enabled: true
    runtime_metrics_enabled: false
    tracing_sampling_rate: 1
    tracing_rate_limit: 100
`,
			cfg: Config{
				LogLevel:          "debug",
				Runtimes:          []string{"docker-runc", "runc"},
				OutputPaths:       []string{"stderr"},
				ConfigSources:     "BASIC",
				GenerateDDService: true,
				Host:              dockerHost,
				ImageConfigs: []preload_go.NamedConfig{
					{
						Name: "github.com/datadog/image:tag",
						Config: preload_go.Config{
							Version:             1,
							Tracing:             makePointer(true),
							LogInjection:        makePointer(true),
							HealthMetrics:       makePointer(true),
							RuntimeMetrics:      makePointer(true),
							TracingSamplingRate: makePointer(1.0),
							TracingRateLimit:    makePointer(100),
						},
					},
					{
						Name: "image:tag",
						Config: preload_go.Config{
							Version:             1,
							Tracing:             makePointer(true),
							LogInjection:        makePointer(true),
							HealthMetrics:       makePointer(true),
							RuntimeMetrics:      makePointer(false),
							TracingSamplingRate: makePointer(1.0),
							TracingRateLimit:    makePointer(100),
						},
					},
				},
			},
		},
	}

	dir := t.TempDir()
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			var name string
			if d.file != "" {
				f, err := os.CreateTemp(dir, "docker_config_*.yaml")
				if err != nil {
					t.Fatal(err)
				}
				_, err = io.WriteString(f, d.file)
				if err != nil {
					t.Fatal(err)
				}
				name = f.Name()
				err = f.Close()
			}
			cfg := GetConfig(name)
			if diff := cmp.Diff(cfg, d.cfg); diff != "" {
				t.Error(diff)
			}
		})
	}
}

// makePointer returns a pointer to the provided value. This implementation is deprecated
// and should be replaced with pointer.Make(). It remains in the current code to reduce the
// noise in the PR but will be removed in a subsequent PR.
func makePointer[T any](v T) *T {
	return &v
}
