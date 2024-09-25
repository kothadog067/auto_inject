package preload_go

import (
	"context"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"

	"go.uber.org/zap"

	"github.com/datadog/preload_go/telemetry"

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

type TestTelemetryClient struct {
	Ti   telemetry.TelemetryInfo
	Name string
	Val  float64
	Tags []string
}

func (ttc *TestTelemetryClient) Incr(ti telemetry.TelemetryInfo, name string, val float64, tags []string) {
	ttc.Ti = ti
	ttc.Name = name
	ttc.Val = val
	ttc.Tags = tags
}

func (ttc *TestTelemetryClient) Flush(ctx context.Context) error {
	return nil
}

type TestLangProcessor struct {
	IgnoreType           IgnoreType
	MatchFlag            bool
	Location             string
	Fields               map[libraryConfigField]libraryConfigFieldSupport
	LanguageSupportError bool
	NoGenerateArg        string
}

func (t TestLangProcessor) LibraryConfigurationSupport() LibraryConfigurationSupport {
	return LibraryConfigurationSupport{
		Fields: t.Fields,
	}
}

var (
	ErrTLP = errors.New("error")
)

func (t TestLangProcessor) LanguageSupport(pi ProcessInfo) ([]string, error) {
	if t.LanguageSupportError {
		return nil, ErrTLP
	}
	return []string{"enable=true"}, nil
}

func (t TestLangProcessor) Name() string {
	return "test"
}

func (t TestLangProcessor) Match(props ConfigProps, pi ProcessInfo) bool {
	return t.MatchFlag
}

func (t TestLangProcessor) InstallationLocation() string {
	return t.Location
}

func (t TestLangProcessor) Version() string {
	return ""
}

func (t TestLangProcessor) Ignore(args []string, envs []string, ignoredArguments IgnoredArguments, findFile FileFinder) IgnoreType {
	return t.IgnoreType
}

func (t TestLangProcessor) GenerateDDService(args []string, envs []string) bool {
	return !slices.Contains(args, t.NoGenerateArg)
}

func TestCommandLineEvaluatorProcess(t *testing.T) {
	data := []struct {
		name       string
		processors []LangProcessor
		props      ConfigProps
		pi         ProcessInfo
		config     LibraryConfig
		err        error
		pir        ProcessInfoResult
		ttc        TestTelemetryClient
	}{
		{
			name: "success",
			processors: []LangProcessor{
				TestLangProcessor{
					IgnoreType: IgnoreTypeNone,
					MatchFlag:  true,
					Location:   t.TempDir(),
				},
			},
			err: nil,
			pir: ProcessInfoResult{
				Found: true,
				EnvsToUpdate: []EnvVar{
					{Key: "DD_INJECTION_ENABLED", Value: "tracer"},
					{Key: "DD_TAGS", Value: "_dd.injection.mode:"},
					{Key: "enable", Value: "true"},
					{Key: "DD_TELEMETRY_FORWARDER_PATH", Value: os.Args[0]},
				},
			},
			ttc: TestTelemetryClient{
				Ti: telemetry.TelemetryInfo{
					Ti: telemetry.TracerInfo{
						Language: "test",
					},
				},
				Name: "inject.success",
				Val:  1,
				Tags: nil,
			},
		},
		{
			name: "missing_language",
			processors: []LangProcessor{
				TestLangProcessor{
					IgnoreType: IgnoreTypeNone,
					MatchFlag:  true,
					Location:   "not_installed",
				},
			},
			err: MissingLanguageError{Language: "test"},
			pir: ProcessInfoResult{
				Found:        false,
				EnvsToUpdate: nil,
			},
			ttc: TestTelemetryClient{
				Ti: telemetry.TelemetryInfo{
					Ti: telemetry.TracerInfo{
						Language: "test",
					},
				},
				Name: "inject.skip",
				Val:  1,
				Tags: []string{"reason:library_not_installed"},
			},
		},
		{
			name: "env_error",
			processors: []LangProcessor{
				TestLangProcessor{
					IgnoreType: IgnoreTypeNone,
					MatchFlag:  true,
					Location:   t.TempDir(),
					Fields: map[libraryConfigField]libraryConfigFieldSupport{
						libraryConfigFieldInvalid: {
							supported: true,
							name:      "fred",
						},
					},
				},
			},
			err: EnvError{Reason: ErrFieldInvalid},
			pir: ProcessInfoResult{
				Found:        false,
				EnvsToUpdate: nil,
			},
			ttc: TestTelemetryClient{
				Ti: telemetry.TelemetryInfo{
					Ti: telemetry.TracerInfo{
						Language: "test",
					},
				},
				Name: "inject.error",
				Val:  1,
				Tags: []string{"reason:error_building_env"},
			},
		},
		{
			name: "lang_support_error",
			processors: []LangProcessor{
				TestLangProcessor{
					IgnoreType:           IgnoreTypeNone,
					MatchFlag:            true,
					Location:             t.TempDir(),
					LanguageSupportError: true,
				},
			},
			err: LanguageSupportError{Reason: ErrTLP},
			pir: ProcessInfoResult{
				Found:        false,
				EnvsToUpdate: nil,
			},
			ttc: TestTelemetryClient{
				Ti: telemetry.TelemetryInfo{
					Ti: telemetry.TracerInfo{
						Language: "test",
					},
				},
				Name: "inject.error",
				Val:  1,
				Tags: []string{"reason:error_language_support_error"},
			},
		},
		{
			name: "success_prop_name",
			processors: []LangProcessor{
				TestLangProcessor{
					IgnoreType:    IgnoreTypeNone,
					MatchFlag:     true,
					Location:      t.TempDir(),
					NoGenerateArg: "disable",
				},
			},
			err: nil,
			pi: ProcessInfo{
				FileName:          "java",
				Libc:              "glibc",
				Args:              strings.Split("java -Dmyparam=propval -jar Foo.jar xyz", " "),
				Envs:              nil,
				NewEnvs:           nil,
				FindFile:          nil,
				ServiceNameSource: "java_prop:myparam",
			},
			props: ConfigProps{
				Env: "",
				ServiceProps: ServiceProps{
					ConfigKey: "propval",
					DDName:    "propval",
					Names:     nil,
				},
				Version:              "",
				ServiceNameGenerated: false,
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "java",
					Args:     strings.Split("java -Dmyparam=propval -jar Foo.jar xyz", " "),
					Envs:     nil,
				},
				Found: true,
				EnvsToUpdate: []EnvVar{
					{Key: "DD_SERVICE", Value: "propval"},
					{Key: "DD_INJECTION_ENABLED", Value: "tracer"},
					{Key: "DD_TAGS", Value: "_dd.injection.mode:"},
					{Key: "enable", Value: "true"},
					{Key: "DD_TELEMETRY_FORWARDER_PATH", Value: os.Args[0]},
				},
			},
			ttc: TestTelemetryClient{
				Ti: telemetry.TelemetryInfo{
					Si: telemetry.ServiceInfo{
						Service: "propval",
					},
					Ti: telemetry.TracerInfo{
						Language: "test",
					},
				},
				Name: "inject.success",
				Val:  1,
				Tags: nil,
			},
		},
		{
			name: "success_prop_name_no_strip",
			processors: []LangProcessor{
				TestLangProcessor{
					IgnoreType:    IgnoreTypeNone,
					MatchFlag:     true,
					Location:      t.TempDir(),
					NoGenerateArg: "disable",
				},
			},
			err: nil,
			pi: ProcessInfo{
				FileName:          "java",
				Libc:              "glibc",
				Args:              strings.Split("java -Dmyparam=propval -jar Foo.jar xyz disable", " "),
				Envs:              nil,
				NewEnvs:           nil,
				FindFile:          nil,
				ServiceNameSource: "java_prop:myparam",
			},
			props: ConfigProps{
				Env: "",
				ServiceProps: ServiceProps{
					ConfigKey: "propval",
					DDName:    "propval",
					Names:     nil,
				},
				Version:              "",
				ServiceNameGenerated: false,
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "java",
					Args:     strings.Split("java -Dmyparam=propval -jar Foo.jar xyz disable", " "),
					Envs:     nil,
				},
				Found: true,
				EnvsToUpdate: []EnvVar{
					{Key: "DD_SERVICE", Value: "propval"},
					{Key: "DD_INJECTION_ENABLED", Value: "tracer"},
					{Key: "DD_TAGS", Value: "_dd.injection.mode:"},
					{Key: "enable", Value: "true"},
					{Key: "DD_TELEMETRY_FORWARDER_PATH", Value: os.Args[0]},
				},
			},
			ttc: TestTelemetryClient{
				Ti: telemetry.TelemetryInfo{
					Si: telemetry.ServiceInfo{
						Service: "propval",
					},
					Ti: telemetry.TracerInfo{
						Language: "test",
					},
				},
				Name: "inject.success",
				Val:  1,
				Tags: nil,
			},
		},
		{
			name: "generated_name_strip",
			processors: []LangProcessor{
				TestLangProcessor{
					IgnoreType:    IgnoreTypeNone,
					MatchFlag:     true,
					Location:      t.TempDir(),
					NoGenerateArg: "disable",
				},
			},
			err: nil,
			pi: ProcessInfo{
				FileName: "java",
				Libc:     "glibc",
				Args:     strings.Split("java -jar Foo.jar xyz disable", " "),
				Envs:     nil,
				NewEnvs:  nil,
				FindFile: nil,
			},
			props: ConfigProps{
				Env: "",
				ServiceProps: ServiceProps{
					ConfigKey: "Foo",
					DDName:    "Foo",
					Names:     nil,
				},
				Version:              "",
				ServiceNameGenerated: true,
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "java",
					Args:     strings.Split("java -jar Foo.jar xyz disable", " "),
					Envs:     nil,
				},
				Found: true,
				EnvsToUpdate: []EnvVar{
					{Key: "DD_INJECTION_ENABLED", Value: "tracer"},
					{Key: "DD_TAGS", Value: "_dd.injection.mode:"},
					{Key: "enable", Value: "true"},
					{Key: "DD_TELEMETRY_FORWARDER_PATH", Value: os.Args[0]},
				},
			},
			ttc: TestTelemetryClient{
				Ti: telemetry.TelemetryInfo{
					Si: telemetry.ServiceInfo{
						Service: "Foo",
					},
					Ti: telemetry.TracerInfo{
						Language: "test",
					},
				},
				Name: "inject.success",
				Val:  1,
				Tags: nil,
			},
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			tc := TestTelemetryClient{}
			cle := CommandLineEvaluator{
				Logger:     zap.NewNop(),
				Processors: d.processors,
				IC: InjectConfig{
					ImmediateTelemetry: true,
				},
				tc: &tc,
			}
			pir, err := cle.Process(context.Background(), d.props, d.pi, d.config)
			if !errors.Is(err, d.err) {
				t.Errorf("expected `%v`, got `%v`", d.err, err)
			}
			// make sure the slices are sorted
			sorter := func(a, b EnvVar) int {
				c := strings.Compare(a.Key, b.Key)
				if c == 0 {
					return strings.Compare(a.Value, b.Value)
				}
				return c
			}
			slices.SortFunc(pir.EnvsToUpdate, sorter)
			slices.SortFunc(d.pir.EnvsToUpdate, sorter)
			if diff := cmp.Diff(pir, d.pir); diff != "" {
				t.Error(diff)
			}
			if diff := cmp.Diff(tc, d.ttc); diff != "" {
				t.Error(diff)
			}
		})
	}
}
