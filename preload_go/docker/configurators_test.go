package docker

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/opencontainers/runtime-spec/specs-go"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"

	"github.com/datadog/preload_go"
)

func TestDefaultConfigurator_Config(t *testing.T) {
	logger := zap.NewNop()
	ic := preload_go.InjectConfig{
		IgnoredArguments:     preload_go.IgnoredArguments{},
		InstallerPackagePath: preload_go.DatadogInstallerBase,
		DebRpmPackagePath:    preload_go.DebRPMBasePath,
		ImmediateTelemetry:   true,
		Platform:             preload_go.PlatformDocker,
	}
	cle := preload_go.NewCommandLineEvaluator(logger, ic)
	//todo put in placeholder tracer locations for testing
	dc := DefaultConfigurator{
		ConfigPropsFinder: preload_go.USMConfigPropsFinder{Logger: logger, GenerateDDService: true},
		Cfg: preload_go.InjectionConfig{
			LogLevel:          "debug",
			OutputPaths:       []string{"stderr"},
			GenerateDDService: true,
		}, Logger: logger, CLE: cle}
	cmdLine := []string{"/usr/local/bin/java.sh", "-jar", "./app.jar", "--port=80"}
	cu, err := dc.Config(context.Background(), cmdLine, nil, func(fileName string) (io.ReadCloser, bool) {
		return nil, false
	})
	if err != nil {
		t.Error("expected no error, got", err)
	}

	envs := []string{"LD_PRELOAD=/opt/datadog/apm/inject/launcher.preload.so", "DD_INJECT_SENDER_TYPE=docker", "DD_APM_INSTRUMENTATION_DEBUG=true", "DD_APM_INSTRUMENTATION_OUTPUT_PATHS=stderr", "DD_GENERATE_DD_SERVICE=true", "DD_SERVICE=java", "DD_INJECTION_ENABLED=tracer,service_name"}

	var mounts []specs.Mount

	if _, err := os.Stat(preload_go.DebRPMBasePath); err == nil {
		mounts = append(mounts, specs.Mount{
			Destination: preload_go.DebRPMBasePath,
			Type:        "none",
			Source:      preload_go.DebRPMBasePath,
			Options:     []string{"bind", "ro"}},
		)
	}

	// if the installer path is on this machine, add it to the list of mounts
	if _, err := os.Stat(preload_go.DatadogInstallerBase); err == nil {
		mounts = append(mounts, specs.Mount{
			Destination: preload_go.DatadogInstallerBase,
			Type:        "none",
			Source:      preload_go.DatadogInstallerBase,
			Options:     []string{"bind", "ro"}},
		)
	}

	// if  apm.socket are on the machine, add them in
	apm := filepath.Join(preload_go.BinaryInstallPath, "/run/apm.socket")
	if _, err := os.Stat(apm); err == nil {
		mounts = append(mounts, specs.Mount{
			Destination: "/var/run/datadog/apm.socket",
			Type:        "none",
			Source:      apm,
			Options:     []string{"bind"}},
		)
	}

	apm2 := "/var/run/datadog/apm.socket"
	if _, err := os.Stat(apm2); err == nil {
		mounts = append(mounts, specs.Mount{
			Destination: "/var/run/datadog/apm.socket",
			Type:        "none",
			Source:      apm2,
			Options:     []string{"bind"}},
		)
	}

	// if the dogstatsd socket is on this machine, add it to the list of mounts
	if _, err := os.Stat(preload_go.DogstatsDSocketPath); err == nil {
		mounts = append(mounts, specs.Mount{
			Destination: "/var/run/datadog/dsd.socket",
			Type:        "none",
			Source:      preload_go.DogstatsDSocketPath,
			Options:     []string{"bind"}},
		)
	}

	mounts = append(mounts,
		specs.Mount{Destination: "/etc/ld.so.preload", Type: "none", Source: preload_go.BinaryInstallPath + "/ld.so.preload", Options: []string{"bind", "ro"}},
	)

	expectedCu := ConfigUpdates{
		NewEnvs:          envs,
		AdditionalMounts: mounts,
	}

	if diff := cmp.Diff(cu, expectedCu); diff != "" {
		t.Error(diff)
	}
}

func Test_maybeAddVars(t *testing.T) {
	data := []struct {
		name    string
		props   preload_go.ConfigProps
		envVars []string
		out     []string
	}{
		{
			name: "add_all",
			props: preload_go.ConfigProps{
				Env: "dev",
				ServiceProps: preload_go.ServiceProps{
					DDName:    "dd-agent",
					ConfigKey: "dd-agent",
				},
				Version: "7",
			},
			envVars: []string{"FOO=BAR"},
			out: []string{
				"DD_ENV=dev",
				"DD_SERVICE=dd-agent",
				"DD_VERSION=7",
			},
		},
		{
			name: "add_none",
			props: preload_go.ConfigProps{
				Env: "dev",
				ServiceProps: preload_go.ServiceProps{
					DDName:    "dd-agent",
					ConfigKey: "dd-agent",
				},
				Version: "7",
			},
			envVars: []string{
				"FOO=BAR",
				"DD_ENV=prod",
				"DD_SERVICE=my_service",
				"DD_VERSION=1.0",
			},
			out: nil,
		},
		{
			name:    "add_none_none_set",
			props:   preload_go.ConfigProps{},
			envVars: []string{"FOO=BAR"},
			out:     nil,
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			out := maybeAddVars(d.props, d.envVars)
			if diff := cmp.Diff(out, d.out); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func Test_maybeAddOtherProductVars(t *testing.T) {
	data := []struct {
		name       string
		envVarText string
		envVars    []string
		out        []string
	}{
		{
			name: "add_all",
			envVarText: `DD_APPSEC_ENABLED=true
DD_IAST_ENABLED=true
DD_APPSEC_SCA_ENABLED=true`,
			envVars: []string{"FOO=BAR"},
			out: []string{
				"DD_APPSEC_ENABLED=true",
				"DD_IAST_ENABLED=true",
				"DD_APPSEC_SCA_ENABLED=true",
			},
		},
		{
			name: "dont_overwrite_predefined",
			envVarText: `DD_APPSEC_ENABLED=true
DD_IAST_ENABLED=true
DD_APPSEC_SCA_ENABLED=true`,
			envVars: []string{"DD_APPSEC_ENABLED=false"},
			out: []string{
				"DD_IAST_ENABLED=true",
				"DD_APPSEC_SCA_ENABLED=true",
			},
		},
		{
			name:       "only_asm_enabled",
			envVarText: "DD_APPSEC_ENABLED=true",
			envVars:    []string{},
			out: []string{
				"DD_APPSEC_ENABLED=true",
			},
		},
		{
			name:       "non_product_vars_not_added",
			envVarText: "foo=bar",
			envVars:    []string{},
			out:        nil,
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			out := maybeAddOtherProductVars(d.envVarText, d.envVars)
			if diff := cmp.Diff(out, d.out); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestDefaultConfigurator_addInjectionToContainer(t *testing.T) {
	tmpDir := t.TempDir()
	// create directories for the libraries
	for _, lang := range []string{"java", "python", "ruby", "nodejs", "dotnet"} {
		_ = os.MkdirAll(filepath.Join(tmpDir, lang), 0755)
	}
	ic := preload_go.InjectConfig{
		ImmediateTelemetry: true,
		Platform:           preload_go.PlatformDocker,
		IgnoredArguments:   preload_go.IgnoredArguments{},
		DebRpmPackagePath:  tmpDir,
	}
	dc := DefaultConfigurator{
		Cfg:               preload_go.InjectionConfig{},
		Logger:            zap.NewNop(),
		CLE:               preload_go.CommandLineEvaluator{IC: ic},
		ConfigPropsFinder: nil,
	}
	props := preload_go.ConfigProps{}
	commonEnvs := []string{"DD_INJECT_SENDER_TYPE=docker", "DD_APM_INSTRUMENTATION_DEBUG=false", "DD_APM_INSTRUMENTATION_OUTPUT_PATHS=", "DD_GENERATE_DD_SERVICE=false"}

	expectedMounts := []specs.Mount{
		{Destination: "/etc/ld.so.preload", Type: "none", Source: "/opt/datadog/apm/inject/ld.so.preload", Options: []string{"bind", "ro"}},
		{Destination: tmpDir, Type: "none", Source: tmpDir, Options: []string{"bind", "ro"}},
	}

	data := []struct {
		name         string
		inEnvs       []string
		expectedEnvs []string
		err          error
	}{
		{
			name:         "no_ld_preload",
			expectedEnvs: append([]string{"LD_PRELOAD=/opt/datadog/apm/inject/launcher.preload.so"}, commonEnvs...),
		},
		{
			name:         "with_ld_preload",
			inEnvs:       []string{"AA=22", "BB=33", "LD_PRELOAD=/usr/lib/libc.so"},
			expectedEnvs: append([]string{"LD_PRELOAD=/usr/lib/libc.so:/opt/datadog/apm/inject/launcher.preload.so"}, commonEnvs...),
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			updates, err := dc.addInjectionToContainer(ic, props, d.inEnvs)
			assert.NoError(t, err)
			assert.ElementsMatch(t, d.expectedEnvs, updates.NewEnvs)
			assert.ElementsMatch(t, expectedMounts, updates.AdditionalMounts)
		})
	}
}
