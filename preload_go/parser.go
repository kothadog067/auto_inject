package main

import (
	"fmt"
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
	GetConfig(name string, pi ProcessInfo) (ProcessInfoResult, error)
}

type S3ConfigReader struct{}

type RCConfigReader struct{}

type Processor struct {
	ConfigReader ConfigReader
}

// Parser finds the configuration for the launched process. It takes in a ProcessInfo that contains the
// original filename, args, and envvars and returns a ProcessInfo that has the configuration that should
// run. The returned ProcessInfo is complete; it should entirely replace the passed-in ProcessInfo.
func (p Processor) Parser(pi ProcessInfo) (ProcessInfoResult, error) {
	// look up name+env from filename, args, envp
	name, err := FindName(pi)
	if err != nil {
		return ProcessInfoResult{}, fmt.Errorf("error in parser finding service name: %w", err)
	}
	pir, err := p.ConfigReader.GetConfig(name, pi)
	return pir, err
}

// FindName
// share this with USM functionality so the names match in service catalog
// todo
func FindName(pi ProcessInfo) (string, error) {
	return "", nil
}
