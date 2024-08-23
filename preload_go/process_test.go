package preload_go

import (
	"testing"

	"go.uber.org/zap"

	"github.com/google/go-cmp/cmp"
)

func Test_updateEnvs(t *testing.T) {
	data := []struct {
		name       string
		oldEnvs    []string
		newEnvs    []string
		resultEnvs []string
	}{
		{
			name:       "empty",
			oldEnvs:    []string{},
			newEnvs:    []string{},
			resultEnvs: []string{},
		},
		{
			name:       "add",
			oldEnvs:    []string{},
			newEnvs:    []string{"PYTHONPATH=1234"},
			resultEnvs: []string{"PYTHONPATH=1234"},
		},
		{
			name:       "replace single var",
			oldEnvs:    []string{"FOO=BAR"},
			newEnvs:    []string{"FOO=BAZ"},
			resultEnvs: []string{"FOO=BAZ"},
		},
		{
			name:       "replace two with same",
			oldEnvs:    []string{"FOO=BAR", "ABC=123"},
			newEnvs:    []string{"FOO=BAR", "ABC=456"},
			resultEnvs: []string{"FOO=BAR", "ABC=456"},
		},
		{
			name:       "replace duplicate",
			oldEnvs:    []string{"FOO=BAR", "ABC=123", "FOO=BAR", "FOO=BAR"},
			newEnvs:    []string{"FOO=BAZ"},
			resultEnvs: []string{"FOO=BAZ", "ABC=123", "FOO=BAZ", "FOO=BAZ"},
		},
		{
			name:       "replace and new",
			oldEnvs:    []string{"FOO=BAR", "FOO=BAR"},
			newEnvs:    []string{"FOO=BAZ", "ABC=123"},
			resultEnvs: []string{"FOO=BAZ", "FOO=BAZ", "ABC=123"},
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			result := UpdateEnvs(d.oldEnvs, d.newEnvs)
			if diff := cmp.Diff(result, d.resultEnvs); diff != "" {
				t.Error(diff)
			}
		})
	}
}

type testLangProcessor struct {
	LangProcessor
	generateDDService func(args []string, envs []string) bool
}

func (t testLangProcessor) GenerateDDService(args []string, envs []string) bool {
	return t.generateDDService(args, envs)
}

func Test_maybeAdjustNames(t *testing.T) {
	data := []struct {
		name              string
		props             ConfigProps
		serviceNameConfig ServiceNameConfig
		generateDDService func(args []string, envs []string) bool
		pi                ProcessInfo
		expectedProps     ConfigProps
	}{
		{
			name: "no_map_use_generated",
			props: ConfigProps{
				ServiceProps: ServiceProps{
					DDName:    "generated_name",
					ConfigKey: "generated_name",
					Names:     nil,
				},
				ServiceNameSource: ServiceNameSourceGenerated,
			},
			serviceNameConfig: ServiceNameConfig{
				Mapping: map[string]string{},
			},
			generateDDService: func(args []string, envs []string) bool {
				return true
			},
			pi: ProcessInfo{
				Args: nil,
				Envs: nil,
			},
			expectedProps: ConfigProps{
				ServiceProps: ServiceProps{
					ConfigKey: "generated_name",
					DDName:    "generated_name",
					Names:     nil,
				},
				ServiceNameSource: ServiceNameSourceGenerated,
			},
		},
		{
			name: "map_use_generated",
			props: ConfigProps{
				ServiceProps: ServiceProps{
					ConfigKey: "generated_name",
					DDName:    "generated_name",
					Names:     nil,
				},
				ServiceNameSource: ServiceNameSourceGenerated,
			},
			serviceNameConfig: ServiceNameConfig{
				Mapping: map[string]string{
					"other_generated_name": "other_server_provided_name",
				},
			},
			generateDDService: func(args []string, envs []string) bool {
				return true
			},
			pi: ProcessInfo{
				Args: nil,
				Envs: nil,
			},
			expectedProps: ConfigProps{
				ServiceProps: ServiceProps{
					ConfigKey: "generated_name",
					DDName:    "generated_name",
					Names:     nil,
				},
				ServiceNameSource: ServiceNameSourceGenerated,
			},
		},
		{
			name: "map_use_server",
			props: ConfigProps{
				ServiceProps: ServiceProps{
					ConfigKey: "generated_name",
					DDName:    "generated_name",
					Names:     nil,
				},
				ServiceNameSource: ServiceNameSourceGenerated,
			},
			serviceNameConfig: ServiceNameConfig{
				Mapping: map[string]string{
					"generated_name": "server_provided_name",
				},
			},
			generateDDService: func(args []string, envs []string) bool {
				return true
			},
			pi: ProcessInfo{
				Args: nil,
				Envs: nil,
			},
			expectedProps: ConfigProps{
				ServiceProps: ServiceProps{
					ConfigKey: "generated_name",
					DDName:    "server_provided_name",
					Names:     nil,
				},
				ServiceNameSource: ServiceNameSourceServerProvided,
			},
		},
		{
			name: "map_use_server_multi_service",
			props: ConfigProps{
				ServiceProps: ServiceProps{
					ConfigKey: "generated_name_service_a_service_b",
					DDName:    "generated_name",
					Names:     []string{"service_a", "service_b"},
				},
				ServiceNameSource: ServiceNameSourceGenerated,
			},
			serviceNameConfig: ServiceNameConfig{
				Mapping: map[string]string{
					"generated_name_service_a_service_b": "server_provided_name",
				},
			},
			generateDDService: func(args []string, envs []string) bool {
				return true
			},
			pi: ProcessInfo{
				Args: nil,
				Envs: nil,
			},
			expectedProps: ConfigProps{
				ServiceProps: ServiceProps{
					ConfigKey: "generated_name_service_a_service_b",
					DDName:    "server_provided_name",
					Names:     []string{"service_a", "service_b"},
				},
				ServiceNameSource: ServiceNameSourceServerProvided,
			},
		},
		{
			name: "map_use_generated_multi_service",
			props: ConfigProps{
				ServiceProps: ServiceProps{
					ConfigKey: "generated_name_service_a_service_b_service_c",
					DDName:    "generated_name",
					Names:     []string{"service_a", "service_b", "service_c"},
				},
				ServiceNameSource: ServiceNameSourceGenerated,
			},
			serviceNameConfig: ServiceNameConfig{
				Mapping: map[string]string{
					"generated_name_service_a-service_b": "server_provided_name",
				},
			},
			generateDDService: func(args []string, envs []string) bool {
				return true
			},
			pi: ProcessInfo{
				Args: nil,
				Envs: nil,
			},
			expectedProps: ConfigProps{
				ServiceProps: ServiceProps{
					ConfigKey: "generated_name_service_a_service_b_service_c",
					DDName:    "generated_name",
					Names:     []string{"service_a", "service_b", "service_c"},
				},
				ServiceNameSource: ServiceNameSourceGenerated,
			},
		},
		{
			name: "map_use_nothing_multi_service",
			props: ConfigProps{
				ServiceProps: ServiceProps{
					ConfigKey: "generated_name_service_a_service_b_service_c",
					DDName:    "generated_name",
					Names:     []string{"service_a", "service_b", "service_c"},
				},
				ServiceNameSource: ServiceNameSourceGenerated,
			},
			serviceNameConfig: ServiceNameConfig{
				Mapping: map[string]string{
					"generated_name_service_a_service_b": "server_provided_name",
				},
			},
			generateDDService: func(args []string, envs []string) bool {
				return false
			},
			pi: ProcessInfo{
				Args: nil,
				Envs: nil,
			},
			expectedProps: ConfigProps{
				ServiceProps: ServiceProps{
					ConfigKey: "generated_name_service_a_service_b_service_c",
					DDName:    "",
					Names:     []string{"service_a", "service_b", "service_c"},
				},
				ServiceNameSource: ServiceNameSourceUnprovided,
			},
		},
		{
			name: "map_use_provided_multi_service",
			props: ConfigProps{
				ServiceProps: ServiceProps{
					DDName: "provided_name",
					Names:  []string{"service_b", "service_a", "service_c"},
				},
				ServiceNameSource: ServiceNameSourceProvided,
			},
			serviceNameConfig: ServiceNameConfig{
				Mapping: map[string]string{
					"generated_name-service_a-service_b": "server_provided_name",
				},
			},
			generateDDService: func(args []string, envs []string) bool {
				return false
			},
			pi: ProcessInfo{
				Args: nil,
				Envs: nil,
			},
			expectedProps: ConfigProps{
				ServiceProps: ServiceProps{
					DDName: "provided_name",
					// the names aren't sorted in this case
					Names: []string{"service_b", "service_a", "service_c"},
				},
				ServiceNameSource: ServiceNameSourceProvided,
			},
		},
	}
	cle := CommandLineEvaluator{
		Logger: zap.NewNop(),
	}
	for _, d := range data {
		tlp := testLangProcessor{
			generateDDService: d.generateDDService,
		}
		t.Run(d.name, func(t *testing.T) {
			props := cle.maybeAdjustNames(d.props, d.serviceNameConfig, tlp, d.pi)
			if diff := cmp.Diff(d.expectedProps, props); diff != "" {
				t.Error(diff)
			}
		})
	}
}
