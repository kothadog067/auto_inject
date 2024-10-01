package preload_go

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/datadog/preload_go/usm"

	"github.com/datadog/preload_go/libraryrequirements"

	"go.uber.org/zap"
)

type FileFinder func(string) (io.ReadCloser, bool)

type ProcessInfo struct {
	FileName          string
	Libc              libraryrequirements.LibC
	Args              []string
	Envs              []string
	NewEnvs           []EnvVar
	FindFile          FileFinder
	ServiceNameSource string
}

func (pi ProcessInfo) FileExists(path string) bool {
	find := pi.FindFile
	if find == nil {
		find = findFile
	}

	r, found := find(path)
	if !found {
		return false
	}

	defer r.Close()

	return found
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

type ProcessInfoResult struct {
	ProcessInfo
	Found                bool
	EnvsToUpdate         []EnvVar
	SendTelemetry        func()
	InstallationLocation string
	Lang                 LangProcessor
}

type ConfigProps struct {
	Env                  string
	ServiceProps         ServiceProps
	Version              string
	ProcessProps         ProcessProps
	ContainerProps       ContainerProps
	ServiceNameGenerated bool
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
	Config            LibraryConfig
	Logger            *zap.Logger
	CLE               CommandLineEvaluator
	ConfigPropsFinder ConfigPropsFinder
}

// Parser finds the configuration for the launched Process. It takes in a ProcessInfo that contains the
// original filename, args, and envvars and returns a ProcessInfo that has the configuration that should
// run. The returned ProcessInfo is complete; it should entirely replace the passed-in ProcessInfo.
func (p Processor) Parser(ctx context.Context, pi ProcessInfo) (ProcessInfoResult, error) {
	// look up env+service from filename, args, envp
	props, err := p.ConfigPropsFinder.FindEnvAndService(pi)
	if err != nil {
		return ProcessInfoResult{}, fmt.Errorf("error in parser finding service name and env: %w", err)
	}
	pir, err := p.CLE.Process(ctx, props, pi, p.Config)
	return pir, err
}

type USMConfigPropsFinder struct {
	Logger            *zap.Logger
	Env               string
	GenerateDDService bool
}

type ServiceNameSourceParser struct {
	Args              []string
	Envs              []string
	ServiceNameSource string
}

func (p ServiceNameSourceParser) evaluate() string {
	source, prop, _ := strings.Cut(p.ServiceNameSource, ":")
	switch source {
	case "env":
		for _, v := range p.Envs {
			name, val, _ := strings.Cut(v, "=")
			if name == prop {
				return val
			}
		}
	case "java_prop":
		for _, v := range p.Args {
			if strings.HasPrefix(v, "-D") {
				name, val, _ := strings.Cut(v[2:], "=")
				if name == prop {
					return val
				}
			}
		}
	}
	return ""
}

// FindEnvAndService
// share this with USM functionality so the names match in service catalog
func (u USMConfigPropsFinder) FindEnvAndService(pi ProcessInfo) (ConfigProps, error) {
	props := ConfigProps{
		Env: u.Env,
		ProcessProps: ProcessProps{
			Path: pi.FileName,
			Args: pi.Args,
		},
	}
	// check to see if values were set in the environment variables for the process
	for _, v := range pi.Envs {
		if strings.HasPrefix(v, "DD_ENV=") {
			_, val, _ := strings.Cut(v, "=")
			props.Env = val
		}
		if strings.HasPrefix(v, "DD_SERVICE=") {
			_, val, _ := strings.Cut(v, "=")
			props.ServiceProps.ConfigKey = val
			props.ServiceProps.DDName = val
		}
		if strings.HasPrefix(v, "DD_VERSION=") {
			_, val, _ := strings.Cut(v, "=")
			props.Version = val
		}
	}
	if props.ServiceProps.ConfigKey == "" && pi.ServiceNameSource != "" {
		parser := ServiceNameSourceParser{Args: pi.Args, Envs: pi.Envs, ServiceNameSource: pi.ServiceNameSource}
		if serviceName := parser.evaluate(); serviceName != "" {
			props.ServiceProps.ConfigKey = serviceName
			props.ServiceProps.DDName = serviceName
		}
	}
	if props.ServiceProps.ConfigKey == "" && u.GenerateDDService {
		u.Logger.Debug("using USM algorithm for service name")
		if meta, ok := usm.ExtractServiceMetadata(u.Logger, pi.Args, pi.Envs); ok {
			props.ServiceProps.DDName = meta.Name
			props.ServiceProps.ConfigKey = meta.GetServiceKey()
			props.ServiceProps.Names = meta.AdditionalNames
			if len(props.ServiceProps.DDName) > 0 && len(props.ServiceProps.Names) == 0 {
				// can only infer a service name if we are not in multiservice case
				props.ServiceNameGenerated = true
			}
		}
		u.Logger.Debug("usm name", zap.String("service_name", props.ServiceProps.DDName), zap.Strings("additional_services", props.ServiceProps.Names))
	}
	u.Logger.Debug("props values", zap.Any("props", props))
	return props, nil
}

type ConfigPropsFinder interface {
	FindEnvAndService(pi ProcessInfo) (ConfigProps, error)
}
