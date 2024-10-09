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
	return true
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

func TestMergeTags(t *testing.T) {
	testCases := []struct {
		name     string
		tagsA    string
		tagsB    string
		expected string
	}{
		{
			name:     "concat tagsA, tagsB",
			tagsA:    "a:1,tag2",
			tagsB:    "b:3,c:4",
			expected: "a:1,tag2,b:3,c:4",
		},
		{
			name:     "tagsA is empty",
			tagsA:    "",
			tagsB:    "b:3,c:4",
			expected: "b:3,c:4",
		},
		{
			name:     "tagsB is empty",
			tagsA:    "a:1,tag2",
			tagsB:    "",
			expected: "a:1,tag2",
		},
		{
			name:     "tagsB has duplicate tags",
			tagsA:    "tag1,tag2,tag3",
			tagsB:    "tag3,tag1,tag4",
			expected: "tag1,tag2,tag3,tag4",
		},
		{
			name:     "tagsB is a subset of tagsA",
			tagsA:    "tag1,tag2,tag3",
			tagsB:    "tag2",
			expected: "tag1,tag2,tag3",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := mergeTags(tc.tagsA, tc.tagsB)
			if result != tc.expected {
				t.Errorf("expected: %s, got: %s", tc.expected, result)
			}
		})
	}
}
