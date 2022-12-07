package preload_go

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"go.uber.org/zap"

	"github.com/google/go-cmp/cmp"
)

func TestFindEnvAndService(t *testing.T) {
	logger := zap.NewNop()
	// stub test, doesn't do anything yet
	e, s, err := FindEnvAndService(logger, ProcessInfo{})
	if e != "" {
		t.Error("expected no env, got ", e)
	}
	if s != "" {
		t.Error("expected no name, got ", s)
	}
	if err != nil {
		t.Error("expected no error, got ", err)
	}
}

type TestConfigReader struct {
	getConfig func(env, service string) (Config, error)
}

func (tcr TestConfigReader) GetConfig(ctx context.Context, env, service string) (Config, error) {
	return tcr.getConfig(env, service)
}

func TestProcessor_Parser(t *testing.T) {
	logger := zap.NewNop()
	p := Processor{ConfigReader: TestConfigReader{}, Logger: logger}
	data := []struct {
		testName string
		f        func(env, service string) (Config, error)
		pi       ProcessInfo
		pir      ProcessInfoResult
		errMsg   string
	}{
		{
			testName: "unmanaged_service",
			f: func(env, service string) (Config, error) {
				return Config{}, nil
			},
			pi:     ProcessInfo{"tfunc", []string{"a", "b"}, []string{"x=y"}},
			pir:    ProcessInfoResult{ProcessInfo: ProcessInfo{"tfunc", []string{"a", "b"}, []string{"x=y"}}, Found: false},
			errMsg: "",
		},
		{
			testName: "config_error",
			f: func(env, service string) (Config, error) {
				return Config{}, errors.New("error")
			},
			pi:     ProcessInfo{"tfunc", []string{"a", "b"}, []string{"x=y"}},
			pir:    ProcessInfoResult{},
			errMsg: "error loading config: error",
		},
		{
			testName: "unknown_language",
			f: func(env, service string) (Config, error) {
				return Config{
					ServiceLanguage: "rust",
				}, nil
			},
			pi:     ProcessInfo{"tfunc", []string{"a", "b"}, []string{"x=y"}},
			pir:    ProcessInfoResult{},
			errMsg: "unknown language rust",
		},
		{
			testName: "java",
			f: func(env, service string) (Config, error) {
				return Config{
					Tracing:             boolP(true),
					ServiceLanguage:     "java",
					LogInjection:        boolP(true),
					TracingSamplingRate: nil,
					//ProfilingEnabled: true,
				}, nil
			},
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-jar", "Foo.jar"},
				Envs:     nil,
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "java",
					Args: []string{
						"java", "-javaagent:/opt/datadog/inject/dd-java-agent.jar",
						"-jar", "Foo.jar",
					},
					Envs: []string{
						"DD_LOGS_INJECTION=true",
						"DD_TRACE_AGENT_URL=unix:///opt/datadog/inject/apm.socket",
						"DD_TRACE_ENABLED=true",
						"DD_TAGS=DD_INJECTION:true",
					},
				},
				Found: true,
			},
			errMsg: "",
		},
		{
			testName: "dotnet_undetected",
			f: func(env, service string) (Config, error) {
				return Config{
					Tracing:             boolP(true),
					ServiceLanguage:     "dotnet",
					LogInjection:        boolP(true),
					TracingSamplingRate: nil,
					//ProfilingEnabled: true,
				}, nil
			},
			pi: ProcessInfo{
				FileName: "myproc",
				Args:     []string{"myproc"},
				Envs: []string{
					"FOO=BAR",
				},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "myproc",
					Args: []string{
						"myproc",
					},
					Envs: []string{
						"FOO=BAR",
						"DD_TRACE_ENABLED=true",
						"DD_LOGS_INJECTION=true",
						"DD_DOTNET_TRACER_HOME=/opt/datadog",
						"DD_TRACE_AGENT_URL=unix:///opt/datadog/inject/apm.socket",
						"DD_TAGS=DD_INJECTION:true",
					},
				},
				Found: true,
			},
			errMsg: "",
		},
	}
	for _, d := range data {
		t.Run(d.testName, func(t *testing.T) {
			p.ConfigReader = TestConfigReader{d.f}
			result, err := p.Parser(context.Background(), d.pi)
			var errMsg string
			if err != nil {
				errMsg = err.Error()
			}
			if diff := cmp.Diff(result, d.pir, cmp.Comparer(pirComparator)); diff != "" {
				t.Error(diff)
			}
			if diff := cmp.Diff(errMsg, d.errMsg); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func pirComparator(a ProcessInfoResult, b ProcessInfoResult) bool {
	// take care of the easy stuff
	if !reflect.DeepEqual(a.Args, b.Args) || a.FileName != b.FileName || a.Found != b.Found {
		return false
	}
	// compare env (add all to set, then remove all from set)
	am := map[string]bool{}
	for _, v := range a.Envs {
		am[v] = true
	}
	bm := map[string]bool{}
	for _, v := range b.Envs {
		bm[v] = true
	}
	return reflect.DeepEqual(am, bm)
}
