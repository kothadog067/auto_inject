package preload_go

import (
	"context"
	"testing"

	"github.com/datadog/preload_go/telemetry"

	"github.com/google/go-cmp/cmp"
	"go.uber.org/zap"
)

func TestCLIEvaluator_ProcessNoInstallation(t *testing.T) {
	logger := zap.NewNop()
	cle := NewCommandLineEvaluator(logger, "", telemetry.Docker)
	tempDir := t.TempDir()
	var cr ConfigReader = DefaultConfigReader{}
	data := []struct {
		name     string
		langName string
		target   string
		cr       ConfigReader
		pi       ProcessInfo
		pir      ProcessInfoResult
		errMsg   string
	}{
		{
			name:     "java",
			langName: "java",
			target:   "",
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-jar", "foo.jar"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "java",
					Args:     []string{"java", "-javaagent:" + LibrariesInstallBase + "/java/dd-java-agent.jar", "-jar", "foo.jar"},
					Envs: []string{
						"DD_TRACE_SAMPLE_RATE=1.00",
						"DD_TRACE_AGENT_URL=unix://" + UnixDomainSocketPath,
						"DD_TRACE_ENABLED=true", "DD_LOGS_INJECTION=true",
						"DD_TRACE_HEALTH_METRICS_ENABLED=true",
						"DD_TAGS=_dd.injection.mode:docker",
					},
				},
				Found: true,
			},
			errMsg: "",
		},
		{
			name:     "java_with_dd_tags",
			langName: "java",
			target:   "",
			cr: TestConfigReader{
				func(props ConfigProps) (Config, error) {
					cfg, _ := DefaultConfigReader{}.GetConfig(context.Background(), ConfigProps{})
					cfg.TracingTags = append(cfg.TracingTags, "a:b")
					return cfg, nil
				},
			},
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-jar", "foo.jar"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "java",
					Args:     []string{"java", "-javaagent:" + LibrariesInstallBase + "/java/dd-java-agent.jar", "-jar", "foo.jar"},
					Envs: []string{
						"DD_TRACE_SAMPLE_RATE=1.00",
						"DD_TRACE_AGENT_URL=unix://" + UnixDomainSocketPath,
						"DD_TRACE_ENABLED=true", "DD_LOGS_INJECTION=true",
						"DD_TRACE_HEALTH_METRICS_ENABLED=true",
						"DD_TAGS=a:b,_dd.injection.mode:docker",
					},
				},
				Found: true,
			},
			errMsg: "",
		},
		{
			name:     "java_bad",
			langName: "java",
			target:   "no_such_file",
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-jar", "foo.jar"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{},
				Found:       false,
			},
			errMsg: "language support not installed: java",
		},
		{
			name:     "npm_bad",
			langName: "npm",
			target:   "no_such_file",
			pi: ProcessInfo{
				FileName: "npm",
				Args:     []string{"npm", "start"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{},
				Found:       false,
			},
			errMsg: "language support not installed: npm",
		},
		{
			name:     "node_bad",
			langName: "node",
			target:   "no_such_file",
			pi: ProcessInfo{
				FileName: "node",
				Args:     []string{"node", "index.js"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{},
				Found:       false,
			},
			errMsg: "language support not installed: node",
		},
		{
			name:     "nodemon_bad",
			langName: "nodemon",
			target:   "no_such_file",
			pi: ProcessInfo{
				FileName: "node",
				Args:     []string{"nodemon", "index.js"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{},
				Found:       false,
			},
			errMsg: "language support not installed: nodemon",
		},
		{
			name:     "dotnet_bad",
			langName: "dotnet",
			target:   "no_such_file",
			pi: ProcessInfo{
				FileName: "node",
				Args:     []string{"dotnet", "foo"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{},
				Found:       false,
			},
			errMsg: "language support not installed: dotnet",
		},
		{
			name:     "python_bad",
			langName: "python",
			target:   "no_such_file",
			pi: ProcessInfo{
				FileName: "python",
				Args:     []string{"python", "foo.py"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{},
				Found:       false,
			},
			errMsg: "language support not installed: python",
		},
		{
			name:     "python3_bad",
			langName: "python3",
			target:   "no_such_file",
			pi: ProcessInfo{
				FileName: "python3",
				Args:     []string{"python3", "foo.py"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{},
				Found:       false,
			},
			errMsg: "language support not installed: python3",
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			if d.target != "" {
				cle.InstallationLocations[d.langName] = d.target
			} else {
				cle.InstallationLocations[d.langName] = tempDir
			}
			curCr := cr
			if d.cr != nil {
				curCr = d.cr
			}
			pir, err := cle.Process(context.Background(), ConfigProps{}, d.pi, curCr)
			var errMsg string
			if err != nil {
				errMsg = err.Error()
			}
			if diff := cmp.Diff(pir, d.pir, cmp.Comparer(pirComparator)); diff != "" {
				t.Error(diff)
			}
			if diff := cmp.Diff(errMsg, d.errMsg); diff != "" {
				t.Error(diff)
			}
		})
	}
}
