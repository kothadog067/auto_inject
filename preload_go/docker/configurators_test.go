package docker

import (
	"context"
	"testing"

	"github.com/datadog/preload_go"
	"github.com/google/go-cmp/cmp"
	"github.com/opencontainers/runtime-spec/specs-go"
	"go.uber.org/zap"
)

func TestDefaultConfigurator_Config(t *testing.T) {
	logger := zap.NewNop()
	dc := DefaultConfigurator{
		Cfg: Config{
			LogLevel:      "debug",
			OutputPaths:   []string{"stderr"},
			ConfigSources: "BASIC",
		}, CR: preload_go.DefaultConfigReader{}, Logger: logger}
	cmdLine := []string{"/usr/local/bin/java.sh", "-jar", "./app.jar", "--port=80"}
	cu, err := dc.Config(context.Background(), cmdLine, nil)
	if err != nil {
		t.Error("expected no error, got", err)
	}
	expectedCu := ConfigUpdates{
		NewArgs:        cmdLine,
		AdditionalEnvs: []string{"DD_CONFIG_SOURCES=BASIC", "DD_INJECT_DEBUG=true", "DD_OUTPUT_PATHS=stderr"},
		AdditionalMounts: []specs.Mount{
			{Destination: "/etc/ld.so.preload", Type: "none", Source: "/opt/datadog/inject/ld.so.preload", Options: []string{"bind", "ro"}},
			{Destination: "/opt/datadog", Type: "none", Source: "/opt/datadog", Options: []string{"bind", "ro"}},
		},
	}
	if diff := cmp.Diff(cu, expectedCu); diff != "" {
		t.Error(diff)
	}
}
