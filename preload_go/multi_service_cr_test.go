package preload_go

import (
	"context"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/datadog/preload_go/pointer"
)

func TestMultiServiceConfigReader_GetConfig(t *testing.T) {
	config1 := Config{
		RuntimeMetrics: pointer.Make(true),
	}
	config2 := Config{
		RuntimeMetrics: pointer.Make(false),
	}
	config3 := Config{}
	reader := DefaultConfigReader{}
	defaultConfig, _ := reader.GetConfig(context.Background(), ConfigProps{})
	micr := MultiServiceConfigReader{
		ServiceConfigs: []NamedConfig{
			{
				Name:   `/usr/bin/java -jar myprocess.jar cmd1 cmd2`,
				Config: config1,
			},
			{
				Name:   `.*-jar myprocess.jar.*`,
				Config: config2,
			},
			{
				Name:   "java",
				Config: config3,
			},
		},
		Default: reader,
	}
	data := []struct {
		name   string
		path   string
		args   []string
		config Config
	}{
		{
			name:   "full",
			path:   "/usr/bin/java",
			args:   []string{"java", "-jar", "myprocess.jar", "cmd1", "cmd2"},
			config: config1,
		},
		{
			name:   "jar_name",
			path:   "/usr/bin/java.sh",
			args:   []string{"java.sh", "-jar", "myprocess.jar", "cmd1", "cmd2"},
			config: config2,
		},
		{
			name:   "java",
			path:   "/usr/bin/java",
			args:   []string{"java", "-jar", "otherprocess.jar", "cmd1", "cmd2"},
			config: config3,
		},
		{
			name:   "full_other_service",
			path:   "/usr/bin/python",
			args:   []string{"python", "myprocess.py", "cmd1", "cmd2"},
			config: defaultConfig,
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			cfg, _ := micr.GetConfig(context.Background(), ConfigProps{
				Env:          "",
				ServiceProps: ServiceProps{},
				Version:      "",
				ProcessProps: ProcessProps{
					Path: d.path,
					Args: d.args,
				},
			})
			if diff := cmp.Diff(d.config, cfg); diff != "" {
				t.Error(diff)
			}
		})
	}
}
