package docker

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"syscall"

	"github.com/datadog/preload_go/security"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/filters"
	"github.com/docker/docker/client"

	"github.com/datadog/preload_go"

	"github.com/opencontainers/runtime-spec/specs-go"
	"github.com/pkg/errors"
	"go.uber.org/zap"

	"github.com/datadog/preload_go/docker/internal/lookup"
	"github.com/datadog/preload_go/docker/internal/oci"
)

type Processor struct {
	Logger       *zap.Logger
	Args         []string
	Runtimes     []string
	Configurator DefaultConfigurator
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

	if !oci.HasCreateSubcommand(p.Args) {
		p.Logger.Debug("Skipping modifier for non-create subcommand")
		return p.RunRealRuntime(realRuntime)
	}

	// if p.Configurator.ConfigReader == nil {
	// 	p.Logger.Debug("No configuration specified; skipping")
	// 	return p.RunRealRuntime(realRuntime)
	// }

	configPath, err := p.FindConfigFile()
	if err != nil {
		return err
	}

	spec, err := p.LoadConfig(configPath)
	if err != nil {
		return err
	}

	spec, err = p.Process(ctx, spec)
	// if errors.Is(err, preload_go.ErrNoConfigFound) {
	// 	p.Logger.Debug("No configuration specified; skipping")
	// 	return p.RunRealRuntime(realRuntime)
	// }
	if mle := (preload_go.MissingLanguageError{}); errors.As(err, &mle) {
		p.Logger.Debug("skipping", zap.Error(mle))
		return p.RunRealRuntime(realRuntime)
	}

	if ie := (preload_go.IgnoreError{}); errors.As(err, &ie) {
		p.Logger.Debug("skipping", zap.Error(ie))
		return p.RunRealRuntime(realRuntime)
	}

	if errors.Is(err, NoLibgccErr) {
		p.Logger.Debug("skipping", zap.Error(err))
		return p.RunRealRuntime(realRuntime)
	}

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
	AutoInject = "DD_INSTRUMENT_SERVICE_WITH_APM"
)

func (p Processor) Process(ctx context.Context, spec specs.Spec) (specs.Spec, error) {
	// check to see if this container has injecting turned off
	for _, v := range spec.Process.Env {
		key, val, _ := strings.Cut(v, "=")
		if key == AutoInject {
			if preload_go.FalseFlags[strings.ToLower(val)] {
				p.Logger.Debug("Auto-injection disabled in container environment variable")
				return spec, nil
			}
		}
	}

	findFile := func(name string) (io.ReadCloser, bool) {
		fileName := spec.Root.Path + "/" + name
		f, err := os.Open(fileName)
		if err != nil {
			return nil, false
		}
		return f, true
	}

	configUpdate, err := p.Configurator.Config(ctx, spec.Process.Args, spec.Process.Env, findFile)
	if err != nil {
		return spec, errors.Wrap(err, "error in Process -- detectLanguageAndInstrument")
	}

	p.Logger.Debug("config updates", zap.Any("additionalVolumeMounts", configUpdate.AdditionalMounts), zap.Strings("newEnvs", security.FilterEnvs(configUpdate.NewEnvs)))
	spec.Process.Args = configUpdate.NewArgs
	spec.Process.Env = configUpdate.NewEnvs
	// only add in a mount if it isn't already in the list (avoid rewriting a read-write mount to a read-only mount)
	type mountKey struct {
		Source      string
		Destination string
	}
	m := map[mountKey]bool{}
	for _, v := range spec.Mounts {
		m[mountKey{
			Source:      v.Source,
			Destination: v.Destination,
		}] = true
	}
	for _, v := range configUpdate.AdditionalMounts {
		if !m[mountKey{
			Source:      v.Source,
			Destination: v.Destination,
		}] {
			spec.Mounts = append(spec.Mounts, v)
		}
	}

	return spec, nil
}

type ConfigUpdates struct {
	NewArgs          []string
	NewEnvs          []string
	AdditionalMounts []specs.Mount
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
	err := syscall.Exec(args[0], args, os.Environ())
	if err != nil {
		return errors.Wrap(err, fmt.Sprintf("could not exec '%v'", args[0]))
	}

	// syscall.Exec is not expected to return. This is an error state regardless of whether
	// err is nil or not.
	return fmt.Errorf("unexpected return from exec '%v'", args[0])
}

type ConfigPropsFinder struct {
	Logger            *zap.Logger
	ContainerID       string
	Host              string
	Env               string
	ContainerLoader   ContainerLoader
	GenerateDDService bool
}

const (
	dockerLabelEnv     = "com.datadoghq.tags.env"
	dockerLabelVersion = "com.datadoghq.tags.version"
	dockerLabelService = "com.datadoghq.tags.service"
)

func (cpf ConfigPropsFinder) FindEnvAndService(pi preload_go.ProcessInfo) (preload_go.ConfigProps, error) {
	/*
				USM Current hierarchy (as of 03/01/23)
				The current hierarchy (highest → lowest priority) for service inference is:
					UST via environment variables: service in the connection/process tags
					UST via container labels: service in the container tags
					Windows IIS service inference: http.iis.app_pool in the connection/process tags
					Container-based service inference: app, short_image, kube_container_name, container_name, kube_deployment, kube_service in the container tags
					Manually configuration by user: service, app in the host tags
					Process-based service inference: scm_service_name, process_context in the connection/process tags

				For our docker use case, that means we should do:
				- check environment variables (DD_ENV, DD_SERVICE, DD_VERSION)
				- check labels (com.datadoghq.tags.service,com.datadoghq.tags.version)
				- SKIP windows (not on windows)
			    - short_image name (100% have this)

		another list:
		tags_prioritization =
			process:service, ENV (pretty sure)
			container:service, LABEL (confirmed from https://github.com/DataDog/datadog-agent/blob/cde38742675302cfea1764c856f52956b54dcb6f/pkg/tagger/collectors/workloadmeta_extract.go#L197)
			container:short_image, ALWAYS HAVE THIS CAN STOP HERE
	*/
	var env, service, version string
	var serviceNameGenerated bool
	imageInfo, err := cpf.getImageInfo()
	if err != nil {
		cpf.Logger.Error("error reading image info from docker", zap.Error(err))
		return preload_go.ConfigProps{}, err
	}
	cpf.Logger.Debug("image id for container", zap.String("container id", cpf.ContainerID), zap.String("image id", imageInfo.Name))
	// environment variables (highest priority)
	for _, v := range pi.Envs {
		if strings.HasPrefix(v, "DD_ENV=") {
			_, env, _ = strings.Cut(v, "=")
		}
		if strings.HasPrefix(v, "DD_SERVICE=") {
			_, service, _ = strings.Cut(v, "=")
		}
		if strings.HasPrefix(v, "DD_VERSION=") {
			_, version, _ = strings.Cut(v, "=")
		}
	}

	// labels (2nd priority)
	for k, v := range imageInfo.Labels {
		if env == "" && k == dockerLabelEnv {
			env = v
		}
		if service == "" && k == dockerLabelService {
			service = v
		}
		if version == "" && k == dockerLabelVersion {
			version = v
		}
	}

	_, _, shortName, tag, err := SplitImageName(imageInfo.Name)
	if err != nil {
		cpf.Logger.Error("error processing docker image name; can't use image name", zap.Error(err))
	}

	// short image name (next priority)
	if cpf.GenerateDDService && service == "" && shortName != "" {
		service = shortName
		serviceNameGenerated = true
	}

	// if shortName wasn't set because SplitImageName errored out, we should use the container name
	if cpf.GenerateDDService && service == "" && len(imageInfo.ContainerNames) > 0 {
		service = imageInfo.ContainerNames[0]
		if service != "" {
			serviceNameGenerated = true
		}
	}

	// lowest priority
	if env == "" {
		env = cpf.Env
	}

	return preload_go.ConfigProps{
		Env: env,
		ServiceProps: preload_go.ServiceProps{
			DDName:    service,
			ConfigKey: service,
		},
		Version:              version,
		ServiceNameGenerated: serviceNameGenerated,
		ContainerProps: preload_go.ContainerProps{
			Labels:    imageInfo.Labels,
			Name:      imageInfo.Name,
			ShortName: shortName,
			Tag:       tag,
		},
	}, nil
}

type ContainerLoader func(ctx context.Context, containerID string, host string) ([]types.Container, error)

func DockerLoadContainer(ctx context.Context, containerID string, host string) ([]types.Container, error) {
	cli, err := client.NewClientWithOpts(client.WithAPIVersionNegotiation(), client.WithHost(host))
	if err != nil {
		return nil, err
	}
	defer cli.Close()

	containers, err := cli.ContainerList(ctx, types.ContainerListOptions{
		All:     true,
		Filters: filters.NewArgs(filters.KeyValuePair{Key: "id", Value: containerID}),
	})
	return containers, err
}

type imageInfo struct {
	Name           string
	Labels         map[string]string
	ContainerNames []string
}

func (cpf ConfigPropsFinder) getImageInfo() (imageInfo, error) {
	cpf.Logger.Debug("in getImageInfo")
	ctx := context.Background()
	containers, err := cpf.ContainerLoader(ctx, cpf.ContainerID, cpf.Host)

	if err != nil {
		return imageInfo{}, err
	}

	// should only be 1, since ids should be unique
	if len(containers) == 0 {
		return imageInfo{}, fmt.Errorf("no container found for id %s", cpf.ContainerID)
	}
	if len(containers) > 1 {
		cpf.Logger.Warn("multiple containers with same id", zap.String("id", cpf.ContainerID))
	}

	return imageInfo{
		Name:           containers[0].Image,
		Labels:         containers[0].Labels,
		ContainerNames: containers[0].Names,
	}, nil
}
