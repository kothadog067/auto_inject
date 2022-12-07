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
	GetConfig(ctx context.Context, env, service string) (Config, error)
}

type RCConfigReader struct{}

type Processor struct {
	ConfigReader ConfigReader
	Logger       *zap.Logger
}

// Parser finds the configuration for the launched Process. It takes in a ProcessInfo that contains the
// original filename, args, and envvars and returns a ProcessInfo that has the configuration that should
// run. The returned ProcessInfo is complete; it should entirely replace the passed-in ProcessInfo.
func (p Processor) Parser(ctx context.Context, pi ProcessInfo) (ProcessInfoResult, error) {
	// look up env+service from filename, args, envp
	env, service, err := FindEnvAndService(p.Logger, pi)
	if err != nil {
		return ProcessInfoResult{}, fmt.Errorf("error in parser finding service name and env: %w", err)
	}
	pir, err := Process(ctx, env, service, pi, p.ConfigReader, p.Logger)
	return pir, err
}

// FindEnvAndService
// share this with USM functionality so the names match in service catalog
// TODO
func FindEnvAndService(logger *zap.Logger, pi ProcessInfo) (string, string, error) {
	logger.Debug("findEnvAndService currently unimplemented")
	return "", "", nil
}
