package docker

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"syscall"

	"github.com/datadog/preload_go/docker/internal/lookup"
	"github.com/datadog/preload_go/docker/internal/oci"
	"github.com/opencontainers/runtime-spec/specs-go"
	"github.com/pkg/errors"
	"go.uber.org/zap"
)

type Processor struct {
	Logger       *zap.Logger
	Args         []string
	Runtimes     []string
	AutoInject   bool
	Configurator Configurator
}

func (p Processor) Skip() error {
	realRuntime, err := p.FindRealRuntime()
	if err != nil {
		return err
	}
	return p.RunRealRuntime(realRuntime)
}

func (p Processor) Run() error {
	ctx := context.Background()

	realRuntime, err := p.FindRealRuntime()
	if err != nil {
		return err
	}

	if !p.AutoInject {
		p.Logger.Debug("injection disabled")
		return p.RunRealRuntime(realRuntime)
	}
	if !oci.HasCreateSubcommand(p.Args) {
		p.Logger.Debug("Skipping modifier for non-create subcommand")
		return p.RunRealRuntime(realRuntime)
	}

	configPath, err := p.FindConfigFile()
	if err != nil {
		return err
	}

	spec, err := p.LoadConfig(configPath)
	if err != nil {
		return err
	}

	spec, err = p.Process(ctx, spec)
	if err != nil {
		return err
	}

	err = p.SaveConfig(configPath, spec)
	if err != nil {
		return err
	}

	return p.RunRealRuntime(realRuntime)
}

func (p Processor) FindRealRuntime() (string, error) {
	realRuntime, err := p.findRuntime(p.Runtimes)
	if err != nil {
		return "", err
	}
	return realRuntime, nil
}

func (p Processor) FindConfigFile() (string, error) {
	bundleDir, err := oci.GetBundleDir(p.Args)
	if err != nil {
		return "", fmt.Errorf("error getting bundle directory: %w", err)
	}
	p.Logger.Debug("Using bundle directory", zap.String("dir_name", bundleDir))

	ociSpecPath := oci.GetSpecFilePath(bundleDir)
	p.Logger.Info("Using OCI specification file path", zap.String("file_path", ociSpecPath))
	return ociSpecPath, nil
}

// findRuntime checks elements in a list of supplied candidates for a matching executable in the PATH.
// The absolute path to the first match is returned.
func (p Processor) findRuntime(candidates []string) (string, error) {
	if len(candidates) == 0 {
		return "", fmt.Errorf("at least one runtime candidate must be specified")
	}

	locator := lookup.NewExecutableLocator(p.Logger, "/")
	for _, candidate := range candidates {
		p.Logger.Debug("Looking for runtime binary", zap.String("binary_name", candidate))
		targets, err := locator.Locate(candidate)
		if err == nil && len(targets) > 0 {
			p.Logger.Debug("Found runtime binary", zap.String("full_binary_name", targets[0]))
			return targets[0], nil
		}
		p.Logger.Debug("Runtime binary not found", zap.String("binary_name", candidate), zap.Error(err), zap.Strings("targets", targets))
	}

	return "", fmt.Errorf("no runtime binary found from candidate list: %v", candidates)
}

func (p Processor) LoadConfig(configPath string) (specs.Spec, error) {
	specFile, err := os.Open(configPath)
	if err != nil {
		return specs.Spec{}, errors.Wrap(err, "error opening OCI specification file")
	}
	defer specFile.Close()

	spec, err := loadFrom(specFile)
	if err != nil {
		return specs.Spec{}, errors.Wrap(err, "error loading OCI specification from file")
	}
	return spec, nil
}

// loadFrom reads the contents of the OCI spec from the specified io.Reader.
func loadFrom(reader io.Reader) (specs.Spec, error) {
	decoder := json.NewDecoder(reader)

	var spec specs.Spec

	err := decoder.Decode(&spec)
	if err != nil {
		return specs.Spec{}, errors.Wrap(err, "error reading OCI specification")
	}

	return spec, nil
}

const (
	// AutoInject is an environment variable that indicates if host-based injection should be disabled.
	// It is used by the C preload library and can be set inside a docker container to {0, false, n}
	// to block injection into the container.
	AutoInject = "DD_AUTO_INJECT"
)

func (p Processor) Process(ctx context.Context, spec specs.Spec) (specs.Spec, error) {
	// check to see if this container has injecting turned off
	for _, v := range spec.Process.Env {
		key, val, _ := strings.Cut(v, "=")
		if key == AutoInject {
			if FalseFlags[strings.ToLower(val)] {
				p.Logger.Debug("Auto-injection disabled in container environment variable")
				return spec, nil
			}
		}
	}
	p.Logger.Debug("initial arguments", zap.Any("args", spec.Process.Args))
	configUpdate, err := p.Configurator.Config(ctx, spec.Process.Args, spec.Process.Env)
	if err != nil {
		return spec, errors.Wrap(err, "error in Process -- detectLanguageAndInstrument")
	}

	p.Logger.Debug("config updates", zap.Any("updates", configUpdate))
	spec.Process.Args = configUpdate.NewArgs
	spec.Process.Env = append(spec.Process.Env, configUpdate.AdditionalEnvs...)
	spec.Mounts = append(spec.Mounts, configUpdate.AdditionalMounts...)

	return spec, nil
}

type ConfigUpdates struct {
	NewArgs          []string
	AdditionalEnvs   []string
	AdditionalMounts []specs.Mount
}

type Configurator interface {
	Config(ctx context.Context, args []string, envVars []string) (ConfigUpdates, error)
}

func (p Processor) SaveConfig(configPath string, spec specs.Spec) error {
	specFile, err := os.Create(configPath)
	if err != nil {
		return errors.Wrap(err, "error opening OCI specification file")
	}
	defer specFile.Close()
	encoder := json.NewEncoder(specFile)

	err = encoder.Encode(spec)
	if err != nil {
		return errors.Wrap(err, "error writing OCI specification")
	}

	return nil
}

func (p Processor) RunRealRuntime(realRuntime string) error {
	args := make([]string, 0, len(p.Args))
	args = append(args, realRuntime)
	if len(p.Args) > 1 {
		args = append(args, p.Args[1:]...)
	}
	p.Logger.Debug("launching real runtime", zap.Strings("args", args))
	err := syscall.Exec(args[0], args, os.Environ())
	if err != nil {
		return errors.Wrap(err, fmt.Sprintf("could not exec '%v'", args[0]))
	}

	// syscall.Exec is not expected to return. This is an error state regardless of whether
	// err is nil or not.
	return fmt.Errorf("unexpected return from exec '%v'", args[0])
}
