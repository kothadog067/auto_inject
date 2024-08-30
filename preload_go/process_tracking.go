package preload_go

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Injected processes need to be tracked by the Installer for garbage collection
// and by Service Discovery to report them to the customer.
// We write the injection environment to a file in the installer locks directory
// and the injected shareed library will keep the file open until the process exits.
// This way, the installer can track the process by the presence of the file descriptor
// in /proc/<pid>/fd.

type injectedProcess struct {
	// LocalPID is the PID of the process that is being injected
	// viewed from its own perpective: if the process injected by LD_PRELOAD
	// on Docker, this is the PID of the process inside the container.
	LocalPID        int      `json:"local_pid"`
	LocalHostname   string   `json:"local_hostname"`
	InjectedEnv     []string `json:"injected_envs"`
	LanguageName    string   `json:"language_name"`
	TracerVersion   string   `json:"tracer_version"`
	InjectorVersion string   `json:"injector_version"`
}

// TrackProcess writes the process information to a file in the installer locks directory.
//
// Injected processes need to be tracked by the Installer for garbage collection
// and by Service Discovery to report them to the customer.
// We write the injection environment to a file in the installer locks directory
// and the injected shared library will keep the file open until the process exits.
// This way, the installer can track the process by the presence of the file descriptor
// in /proc/<pid>/fd.
func TrackProcess(injectedEnv []string, installationLocation string) error {
	hostname, err := os.Hostname()
	if err != nil {
		return err
	}
	pidFilePath := filepath.Join(DatadogInstallerBase, "run", "locks", fmt.Sprintf("%s_%d", hostname, os.Getppid()))
	pidFile, err := os.Create(pidFilePath)
	if err != nil {
		return err
	}
	defer pidFile.Close()

	err = pidFile.Chmod(0640)
	if err != nil {
		return err
	}

	// Write the process information to the file
	process := injectedProcess{
		LocalPID:        os.Getppid(),
		LocalHostname:   hostname,
		InjectedEnv:     injectedEnv,
		InjectorVersion: InjectorVersion,
	}

	installationLocationElements := strings.Split(installationLocation, string(filepath.Separator))
	if len(installationLocationElements) >= 5 &&
		strings.HasPrefix(installationLocation, DatadogInstallerBase) {
		// OCI
		process.LanguageName = strings.TrimPrefix(installationLocationElements[3], "datadog-apm-library-")
		process.TracerVersion = installationLocationElements[4]
	} else if len(installationLocationElements) >= 5 && strings.HasPrefix(installationLocation, DebRPMBasePath) {
		// DEB/RPM. No tracer version in the path
		process.LanguageName = installationLocationElements[4]
	}

	content, err := json.Marshal(process)
	if err != nil {
		return err
	}

	_, err = pidFile.Write(content)
	if err != nil {
		return err
	}

	return nil
}
