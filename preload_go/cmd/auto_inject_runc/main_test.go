package main

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"go.uber.org/zap"

	"github.com/datadog/preload_go"
	"github.com/datadog/preload_go/docker"
)

func Test_buildConfigReader(t *testing.T) {
	data := []struct {
		name string
		cfg  docker.Config
		cr   preload_go.ConfigReader
	}{
		{
			name: "all_set",
			cfg: docker.Config{
				ConfigSources: "BASIC",
				ImageConfigs: []preload_go.NamedConfig{
					{
						Name: ".*",
						Config: preload_go.LibraryConfig{
							Version: 1,
						},
					},
				},
			},
			cr: docker.MultiImageConfigReader{
				ImageConfigs: []preload_go.NamedConfig{
					{
						Name: ".*",
						Config: preload_go.LibraryConfig{
							Version: 1,
						},
					},
				},
				Default: preload_go.DefaultConfigReader{},
			},
		},
		{
			name: "all_set_cs_off",
			cfg: docker.Config{
				ConfigSources: "OFF",
				ImageConfigs: []preload_go.NamedConfig{
					{
						Name: ".*",
						Config: preload_go.LibraryConfig{
							Version: 1,
						},
					},
				},
			},
			cr: docker.MultiImageConfigReader{
				ImageConfigs: []preload_go.NamedConfig{
					{
						Name: ".*",
						Config: preload_go.LibraryConfig{
							Version: 1,
						},
					},
				},
				Default: nil,
			},
		},
		{
			name: "cs_set",
			cfg: docker.Config{
				ConfigSources: "LOCAL:/foo/bar",
			},
			cr: preload_go.DocumentConfigReader{Path: "/foo/bar"},
		},
		{
			name: "cs_set_off",
			cfg: docker.Config{
				ConfigSources: "OFF",
			},
			cr: nil,
		},
		{
			name: "cs_service_configs_set",
			cfg: docker.Config{
				ConfigSources: "LOCAL:/foo/bar",
				ImageConfigs: []preload_go.NamedConfig{
					{
						Name: ".*",
						Config: preload_go.LibraryConfig{
							Version: 1,
						},
					},
				},
			},
			cr: docker.MultiImageConfigReader{
				ImageConfigs: []preload_go.NamedConfig{
					{
						Name: ".*",
						Config: preload_go.LibraryConfig{
							Version: 1,
						},
					},
				},
				Default: preload_go.DocumentConfigReader{
					Path: "/foo/bar",
				},
			},
		},
		{
			name: "cfg_service_configs_set",
			cfg: docker.Config{
				ImageConfigs: []preload_go.NamedConfig{
					{
						Name: ".*",
						Config: preload_go.LibraryConfig{
							Version: 1,
						},
					},
				},
			},
			cr: docker.MultiImageConfigReader{
				ImageConfigs: []preload_go.NamedConfig{
					{
						Name: ".*",
						Config: preload_go.LibraryConfig{
							Version: 1,
						},
					},
				},
				Default: preload_go.DefaultConfigReader{},
			},
		},
		{
			name: "nothing_set",
			cfg:  docker.Config{},
			cr:   preload_go.DefaultConfigReader{},
		},
	}
	logger := zap.NewNop()
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			cr := buildConfigReader(logger, d.cfg)
			if diff := cmp.Diff(cr, d.cr); diff != "" {
				t.Error(diff)
			}
		})
	}
}
