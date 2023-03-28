package preload_go

import (
	"context"
	"fmt"

	"go.uber.org/zap"
)

type ProcessInfo struct {
	FileName string
	Args     []string
	Envs     []string
}

type ProcessInfoResult struct {
	ProcessInfo
	Found bool
}

type ConfigReader interface {
	GetConfig(ctx context.Context, props ConfigProps) (Config, error)
}

type ConfigProps struct {
	Env     string
	Service string
	Version string
	Labels  map[string]string
}

type Processor struct {
	ConfigReader      ConfigReader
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
	pir, err := p.CLE.Process(ctx, props, pi, p.ConfigReader)
	return pir, err
}

type USMConfigPropsFinder struct {
	Logger  *zap.Logger
	Env     string
	Service string
	Version string
}

// FindEnvAndService
// share this with USM functionality so the names match in service catalog
// TODO
func (u USMConfigPropsFinder) FindEnvAndService(pi ProcessInfo) (ConfigProps, error) {
	u.Logger.Debug("FindEnvAndService currently reads DD_ENV, DD_SERVICE, and DD_VERSION only")
	return ConfigProps{
		Env:     u.Env,
		Service: u.Service,
		Version: u.Version,
	}, nil
}

type ConfigPropsFinder interface {
	FindEnvAndService(pi ProcessInfo) (ConfigProps, error)
}
