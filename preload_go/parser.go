package preload_go

import (
	"io"
	"os"
	"strings"

	"github.com/hashicorp/go-version"
	"go.uber.org/zap"
)

type FileFinder func(string) (io.ReadCloser, bool)

type ProcessInfo struct {
	FileName string
	Libc     LibC
	Args     []string
	Envs     []string
	FindFile FileFinder
}

func findFile(fileName string) (io.ReadCloser, bool) {
	f, err := os.Open(fileName)
	if err != nil {
		return nil, false
	}
	return f, true
}

func (pi ProcessInfo) FileReader() (io.ReadCloser, bool) {
	fileFinder := pi.FindFile
	if fileFinder == nil {
		fileFinder = findFile
	}
	// if it's an absolute path, use if
	if strings.HasPrefix(pi.FileName, "/") {
		return fileFinder(pi.FileName)
	}
	for _, env := range pi.Envs {
		if key, val, _ := strings.Cut(env, "="); key == "PATH" {
			paths := strings.Split(val, ":")
			for _, path := range paths {
				if r, found := fileFinder(path + string(os.PathSeparator) + pi.FileName); found {
					return r, true
				}
			}
		}
	}
	// well, just try it as a relative path, maybe it works
	return fileFinder(pi.FileName)
}

type ServiceInfo struct {
	Name    string
	Version string
	Env     string
}

type ProcessInfoResult struct {
	ProcessInfo
	Found         bool
	LibraryInfo   LibraryInfo
	ServiceInfo   ServiceInfo
	EnvsToUpdate  []EnvVar
	SendTelemetry func()
}

type ConfigReader interface {
	GetConfig(props ConfigProps) (ProcLibConfig, error)
}

type ConfigProps struct {
	Env            string
	ServiceProps   ServiceProps
	Version        string
	ProcessProps   ProcessProps
	ContainerProps ContainerProps
}

type ServiceProps struct {
	// ConfigKey is a key derived from names to lookup the configuration
	ConfigKey string
	// DDName is the service name as should be provided through DD_SERVICE
	DDName string
	// Names contains discovered services in case of multi service
	Names []string
}

type ProcessProps struct {
	Path string
	Args []string
}

type ContainerProps struct {
	Labels    map[string]string
	Name      string
	ShortName string
	Tag       string
}

type Processor struct {
	CLE               CommandLineEvaluator
	ConfigPropsFinder ConfigPropsFinder
}

type USMConfigPropsFinder struct {
	Logger *zap.Logger
}

type ConfigPropsFinder interface {
	FindEnvAndService(pi ProcessInfo) (ConfigProps, error)
}

type LibC string

func (l LibC) IsMusl() bool {
	return strings.HasPrefix(string(l), "musl")
}

func (l LibC) IsGlibc() bool {
	return strings.HasPrefix(string(l), "glibc")
}

func (l LibC) Version() string {
	parts := strings.SplitN(string(l), ":", 2)
	if len(parts) < 2 {
		return ""
	}
	return parts[1]
}

func (l LibC) AtLeastVersion(min string) bool {
	minVer, err := version.NewVersion(min)
	if err != nil {
		return false
	}
	curVer, err := version.NewVersion(l.Version())
	if err != nil {
		return false
	}

	return curVer.GreaterThanOrEqual(minVer)
}
