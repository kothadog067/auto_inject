package docker

import (
	"context"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/datadog/preload_go"
	"github.com/datadog/preload_go/pointer"
)

func TestMultiImageConfigReader_GetConfig(t *testing.T) {
	config1 := preload_go.Config{
		RuntimeMetrics: pointer.Make(true),
	}
	config2 := preload_go.Config{
		RuntimeMetrics: pointer.Make(false),
	}
	config3 := preload_go.Config{}
	reader := preload_go.DefaultConfigReader{}
	defaultConfig, _ := reader.GetConfig(context.Background(), preload_go.ConfigProps{})
	micr := MultiImageConfigReader{
		ImageConfigs: []preload_go.NamedConfig{
			{
				Name:   "docker.io/datadog/my-service:3.0",
				Config: config1,
			},
			{
				Name:   "my-service:3.0",
				Config: config2,
			},
			{
				Name:   "my-service",
				Config: config3,
			},
		},
		Default: reader,
	}
	data := []struct {
		name      string
		imageName string
		config    preload_go.Config
	}{
		{
			name:      "full",
			imageName: "docker.io/datadog/my-service:3.0",
			config:    config1,
		},
		{
			name:      "full_wrong_version",
			imageName: "docker.io/datadog/my-service:4.0",
			config:    config3,
		},
		{
			name:      "full_wrong_site",
			imageName: "github.com/datadog/my-service:3.0",
			config:    config2,
		},
		{
			name:      "full_other_service",
			imageName: "github.com/datadog/your-service:3.0",
			config:    defaultConfig,
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			_, _, shortName, tag, _ := SplitImageName(d.imageName)
			cfg, _ := micr.GetConfig(context.Background(), preload_go.ConfigProps{
				Env:          "",
				ServiceProps: preload_go.ServiceProps{},
				Version:      "",
				ContainerProps: preload_go.ContainerProps{
					Labels:    nil,
					Name:      d.imageName,
					ShortName: shortName,
					Tag:       tag,
				},
			})
			if diff := cmp.Diff(d.config, cfg); diff != "" {
				t.Error(diff)
			}
		})
	}
}
