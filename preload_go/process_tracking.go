package preload_go

import (
	"os"
	"strings"

	"github.com/vmihailenco/msgpack/v5"
)

// Injected processes need to be tracked by the Installer for garbage collection
// and by Service Discovery to report them to the customer.
// We write the injection environment to a file in the installer locks directory
// and the injected shareed library will keep the file open until the process exits.
// This way, the installer can track the process by the presence of the file descriptor
// in /proc/<pid>/fd.

type injectedProcess struct {
	LocalHostname   string   `json:"local_hostname"`
	InjectedEnv     [][]byte `json:"injected_envs"`
	LanguageName    string   `json:"language_name"`
	TracerVersion   string   `json:"tracer_version"`
	InjectorVersion string   `json:"injector_version"`
}

// trackProcess writes the process information to a file in the installer locks directory.
//
// Injected processes need to be tracked by the Installer for garbage collection
// and by Service Discovery to report them to the customer.
// We write the injection environment to a file in the installer locks directory
// and the injected shared library will keep the file open until the process exits.
// This way, the installer can track the process by the presence of the file descriptor
// in /proc/<pid>/fd.
func trackProcess(injectInfoFile *os.File, result *ProcessInfoResult) error {
	hostname, err := os.Hostname()
	if err != nil {
		return err
	}

	envs := [][]byte{}
	for _, e := range result.NewEnvs {
		env := append([]byte{}, e.Key...)
		env = append(env, "="...)
		env = append(env, e.Value...)
		envs = append(envs, env)
	}

	// Write the process information to the file
	process := injectedProcess{
		LocalHostname:   hostname,
		InjectedEnv:     envs,
		InjectorVersion: InjectorVersion,
		LanguageName:    result.Lang.Name(),
	}

	if pkg, found := strings.CutPrefix(result.InstallationLocation, DatadogInstallerBase); found {
		// leftover /datadog-apm-library-{lang}/{version}
		elements := strings.SplitN(pkg, "/", 3)
		process.TracerVersion = elements[2]
	}

	content, err := msgpack.Marshal(process)
	if err != nil {
		return err
	}

	_, err = injectInfoFile.Write(content)
	if err != nil {
		return err
	}

	return nil
}
