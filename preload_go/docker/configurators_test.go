//go:build linux

package docker

import (
	"testing"

	"github.com/datadog/preload_go/config"

	"github.com/opencontainers/runtime-spec/specs-go"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"

	"github.com/datadog/preload_go/common"
)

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
			assert.Equal(t, d.out, out)
		})
	}
}

func TestDefaultConfigurator_addInjectionToContainer(t *testing.T) {
	tmpDir := t.TempDir()
	common.DatadogInstallerBase = tmpDir
	dc := DefaultConfigurator{
		Cfg:    config.InjectionConfig{},
		Logger: zap.NewNop(),
	}
	commonEnvs := []string{"DD_INJECT_SENDER_TYPE=docker", "DD_APM_INSTRUMENTATION_DEBUG=false", "DD_APM_INSTRUMENTATION_OUTPUT_PATHS="}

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
			updates, err := dc.addInjectionToContainer(d.inEnvs)
			assert.NoError(t, err)
			assert.ElementsMatch(t, d.expectedEnvs, updates.NewEnvs)
			assert.ElementsMatch(t, expectedMounts, updates.AdditionalMounts)
		})
	}
}
