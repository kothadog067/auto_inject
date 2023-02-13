package docker

import (
	"io"
	"os"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestGetConfig(t *testing.T) {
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
				AutoInject:    true,
				LogLevel:      "debug",
				Runtimes:      []string{"asdf", "zxcv"},
				OutputPaths:   []string{"qwerty"},
				ConfigSources: "BASIC",
			},
		},
		{
			name: "all_settings_yaml",
			file: `
---
library_inject: true
log_level: debug
runtimes:
- asdf
- zxcv
output_paths:
- qwerty
config_sources: BASIC
`,
			cfg: Config{
				AutoInject:    true,
				LogLevel:      "debug",
				Runtimes:      []string{"asdf", "zxcv"},
				OutputPaths:   []string{"qwerty"},
				ConfigSources: "BASIC",
			},
		},
		{
			name: "some_settings_yaml",
			file: `
---
library_inject: true
log_level: debug
config_sources: BASIC
`,
			cfg: Config{
				AutoInject:    true,
				LogLevel:      "debug",
				Runtimes:      []string{"docker-runc", "runc"},
				OutputPaths:   []string{"stderr"},
				ConfigSources: "BASIC",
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
