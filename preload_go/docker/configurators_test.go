package docker

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/exp/slices"

	"github.com/datadog/preload_go/telemetry"

	"github.com/google/go-cmp/cmp"
	"github.com/opencontainers/runtime-spec/specs-go"
	"go.uber.org/zap"

	"github.com/datadog/preload_go"
)

func TestDefaultConfigurator_Config(t *testing.T) {
	logger := zap.NewNop()
	ic := preload_go.InjectConfig{
		Logger:             logger,
		TelemetryURL:       "",
		ImmediateTelemetry: true,
		Platform:           telemetry.Docker,
		IgnoredArguments:   preload_go.IgnoredArguments{},
	}
	cle := preload_go.NewCommandLineEvaluator(ic)
	//todo put in placeholder tracer locations for testing
	dc := DefaultConfigurator{
		ConfigPropsFinder: preload_go.USMConfigPropsFinder{Logger: logger, GenerateDDService: true},
		Cfg: Config{
			LogLevel:          "debug",
			OutputPaths:       []string{"stderr"},
			ConfigSources:     "BASIC",
			GenerateDDService: true,
		}, ConfigReader: preload_go.DefaultConfigReader{}, Logger: logger, CLE: cle}
	cmdLine := []string{"/usr/local/bin/java.sh", "-jar", "./app.jar", "--port=80"}
	cu, err := dc.Config(context.Background(), cmdLine, nil, func(fileName string) (io.ReadCloser, bool) {
		return nil, false
	})
	if err != nil {
		t.Error("expected no error, got", err)
	}
	mounts := []specs.Mount{
		{Destination: "/etc/ld.so.preload", Type: "none", Source: preload_go.BinaryInstallPath + "/ld.so.preload", Options: []string{"bind", "ro"}},
	}

	if _, err := os.Stat(preload_go.DebRPMBasePath); err == nil {
		mounts = slices.Insert(mounts, 0, specs.Mount{
			Destination: preload_go.DebRPMBasePath,
			Type:        "none",
			Source:      preload_go.DebRPMBasePath,
			Options:     []string{"bind"}},
		)
	}
	envs := []string{"DD_CONFIG_SOURCES=BASIC", "DD_INJECT_SENDER_TYPE=docker", "DD_APM_INSTRUMENTATION_DEBUG=true", "DD_APM_INSTRUMENTATION_OUTPUT_PATHS=stderr", "DD_GENERATE_DD_SERVICE=true", "DD_SERVICE=java", "DD_INJECTION_ENABLED=tracer,service_name"}
	// if the dogstatsd socket is on this machine, add it to the list of mounts
	if _, err := os.Stat(preload_go.DogstatsDSocketPath); err == nil {
		mounts = slices.Insert(mounts, 1, specs.Mount{
			Destination: preload_go.DogstatsDSocketPath,
			Type:        "none",
			Source:      preload_go.DogstatsDSocketPath,
			Options:     []string{"bind"}},
		)
		envs = append([]string{"DD_DOGSTATSD_SOCKET=/opt/datadog/apm/inject/run/dsd.socket"}, envs...)
	}

	// if  apm.socket are on the machine, add them in
	apm := filepath.Join(preload_go.BinaryInstallPath, "/run/apm.socket")
	if _, err := os.Stat(apm); err == nil {
		mounts = slices.Insert(mounts, 1, specs.Mount{
			Destination: apm,
			Type:        "none",
			Source:      apm,
			Options:     []string{"bind"}},
		)
		envs = append([]string{"DD_APM_RECEIVER_SOCKET=/opt/datadog/apm/inject/run/apm.socket"}, envs...)
	}
	// if the installer path is on this machine, add it to the list of mounts
	if _, err := os.Stat(preload_go.DatadogInstallerBase); err == nil {
		mounts = slices.Insert(mounts, 1, specs.Mount{
			Destination: preload_go.DatadogInstallerBase,
			Type:        "none",
			Source:      preload_go.DatadogInstallerBase,
			Options:     []string{"bind", "ro"}},
		)
	}

	expectedCu := ConfigUpdates{
		NewArgs:          cmdLine,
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

func TestDefaultConfigurator_buildLocalDocMounts(t *testing.T) {
	logger := zap.NewNop()
	data := []struct {
		name   string
		cr     preload_go.ConfigReader
		props  preload_go.ConfigProps
		mounts []specs.Mount
	}{
		{
			name: "add_1",
			cr:   preload_go.DocumentConfigReader{Path: "/opt/ddog/{env}/{service}-{version}.yml"},
			props: preload_go.ConfigProps{
				Env: "dev",
				ServiceProps: preload_go.ServiceProps{
					DDName:    "dd-agent",
					ConfigKey: "dd-agent",
				},
				Version: "7",
			},
			mounts: []specs.Mount{
				{
					Destination: "/opt/ddog/dev/dd-agent-7.yml",
					Type:        "none",
					Source:      "/opt/ddog/dev/dd-agent-7.yml",
					Options:     []string{"bind", "ro"},
				},
			},
		},
		{
			name: "add_2",
			cr: preload_go.MultiConfigReader{
				CRs: []preload_go.ConfigReader{
					preload_go.DocumentConfigReader{Path: "/opt/ddog/{env}/{service}-{version}.yml"},
					preload_go.DocumentConfigReader{Path: "/opt/ddog/extras/{env}/{service}-{version}.yml"},
				},
			},
			props: preload_go.ConfigProps{
				Env: "dev",
				ServiceProps: preload_go.ServiceProps{
					DDName:    "dd-agent",
					ConfigKey: "dd-agent",
				},
				Version: "7",
			},
			mounts: []specs.Mount{
				{
					Destination: "/opt/ddog/dev/dd-agent-7.yml",
					Type:        "none",
					Source:      "/opt/ddog/dev/dd-agent-7.yml",
					Options:     []string{"bind", "ro"},
				},
				{
					Destination: "/opt/ddog/extras/dev/dd-agent-7.yml",
					Type:        "none",
					Source:      "/opt/ddog/extras/dev/dd-agent-7.yml",
					Options:     []string{"bind", "ro"},
				},
			},
		},
		{
			name: "add_none",
			cr:   preload_go.DefaultConfigReader{},
			props: preload_go.ConfigProps{
				Env: "dev",
				ServiceProps: preload_go.ServiceProps{
					DDName:    "dd-agent",
					ConfigKey: "dd-agent",
				},
				Version: "7",
			},
			mounts: nil,
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			dc := DefaultConfigurator{
				ConfigReader: d.cr,
				Logger:       logger,
			}
			mounts := dc.buildLocalDocMounts(d.props)
			if diff := cmp.Diff(mounts, d.mounts); diff != "" {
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
		Logger:             zap.NewNop(),
		TelemetryURL:       "",
		ImmediateTelemetry: true,
		Platform:           telemetry.Docker,
		IgnoredArguments:   preload_go.IgnoredArguments{},
		DebRpmPackagePath:  tmpDir,
	}
	dc := DefaultConfigurator{
		Cfg:               Config{},
		ConfigReader:      nil,
		Logger:            zap.NewNop(),
		CLE:               preload_go.CommandLineEvaluator{IC: ic},
		ConfigPropsFinder: nil,
	}
	props := preload_go.ConfigProps{}
	var envVars []string
	var args []string
	commonEnvs := []string{"DD_CONFIG_SOURCES=", "DD_INJECT_SENDER_TYPE=docker", "DD_APM_INSTRUMENTATION_DEBUG=false", "DD_APM_INSTRUMENTATION_OUTPUT_PATHS=", "DD_GENERATE_DD_SERVICE=false"}
	data := []struct {
		name     string
		isAlpine bool
		isLibgcc bool
		isGlibc  bool
		envs     []string
		mnts     []specs.Mount
		err      error
	}{
		{
			name:     "glibc",
			isAlpine: false,
			isLibgcc: false,
			isGlibc:  false,
			envs:     commonEnvs,
			mnts:     []specs.Mount{{Destination: "/etc/ld.so.preload", Type: "none", Source: "/opt/datadog/apm/inject/ld.so.preload", Options: []string{"bind", "ro"}}},
		},
		{
			name:     "alpine-musl",
			isAlpine: true,
			isLibgcc: true,
			isGlibc:  false,
			envs:     append([]string{"LD_PRELOAD=/opt/datadog/apm/inject/launcher.preload.so"}, commonEnvs...),
			mnts:     []specs.Mount{},
		},
		{
			name:     "alpine-musl-no-libgcc",
			isAlpine: true,
			isLibgcc: false,
			isGlibc:  false,
			envs:     []string{},
			mnts:     []specs.Mount{},
			err:      NoLibgccErr,
		},
		{
			name:     "alpine-glibc",
			isAlpine: true,
			isLibgcc: false,
			isGlibc:  true,
			envs:     append([]string{"LD_PRELOAD=/opt/datadog/apm/inject/launcher.preload.so"}, commonEnvs...),
			mnts:     []specs.Mount{},
		},
	}
	for caseIdx, d := range data {
		t.Run(d.name, func(t *testing.T) {
			// we aren't checking the contents, just the existence
			files := map[string]io.ReadCloser{}
			if d.isAlpine {
				files["/etc/alpine-release"] = io.NopCloser(strings.NewReader("exists"))
			}
			if d.isGlibc {
				files["/usr/glibc-compat/lib/libc.so"] = io.NopCloser(strings.NewReader("exists"))
			}
			if d.isLibgcc {
				files["/usr/lib/libgcc_s.so.1"] = io.NopCloser(strings.NewReader("exists"))
			}
			findFile := func(name string) (io.ReadCloser, bool) {
				rc, found := files[name]
				return rc, found
			}
			updates, err := dc.addInjectionToContainer(ic, props, args, envVars, findFile)
			fmt.Printf("%#v\n", updates.NewEnvs)
			fmt.Printf("%#v\n", updates.AdditionalMounts)
			for _, cm := range d.mnts {
				if !slices.ContainsFunc(updates.AdditionalMounts, func(mount specs.Mount) bool {
					return slices.Equal(mount.Options, cm.Options) && mount.Type == cm.Type &&
						mount.Source == cm.Source && mount.Destination == cm.Destination
				}) {
					t.Errorf("case %v: missing mount %v", caseIdx, cm)
				}
			}
			for _, ce := range d.envs {
				if !slices.Contains(updates.NewEnvs, ce) {
					t.Error("missing", ce)
				}
			}
			if !errors.Is(err, d.err) {
				t.Error("expected", d.err, "got", err)
			}
		})
	}
}
