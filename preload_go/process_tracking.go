package preload_go

import (
	"io"
	"os"
	"strings"
)

//go:generate go run github.com/tinylib/msgp -io=false

// Injected processes need to be tracked by the Installer for garbage collection
// and by Service Discovery to report which service are instrumented/couild be to users.
//
// The tracking is done by creating a memfd in the injector.
// The lifetime of this file descriptor is tied with the lifetime of the process, so
// other components can go through open file descriptors on a process to find 'ours'
//
// We write to this memfd twice.
// * The first time when the go binary is called to process args/envs, to know which
// library was injected.
// * The second time after the language guardrail is sending telemetry feeback, to be
// able to know if the injection was actually successful.
//
// Both serialized structs are appended to the end of the file.

// InjectedProcess contains data that needs to be tracked by the Installer for garbage collection
// and by Service Discovery to report them to the customer.
type InjectedProcess struct {
	LocalHostname   string   `json:"local_hostname"`
	InjectedEnv     [][]byte `json:"injected_envs"`
	LanguageName    string   `json:"language_name"`
	TracerVersion   string   `json:"tracer_version"`
	InjectorVersion string   `json:"injector_version"`
}

// GuardrailProcess contains data that is reported by the library guardrails after injection.
// It contains information that cannot be known at injection time, such as:
// * What actuall runtime/version of the runtime/language did we instrument
// * Was the inejction successful
//
// These info can the be read by service discovery.
type GuardrailsProcess struct {
	LanguageVersion    string `json:"language_version"`
	RuntimeName        string `json:"runtime_name"`
	RuntimeVersion     string `json:"runtime_version"`
	InjectionCompleted bool   `json:"injection_completed"`
	InjectionStatus    string `json:"injection_status"`
	Reason             string `json:"reason"`
}

// trackProcess writes the inject process information to a file
func trackProcess(injectInfoFile io.Writer, result *ProcessInfoResult) error {
	hostname, err := os.Hostname()
	if err != nil {
		return err
	}

	envs := [][]byte{}
	for _, e := range result.EnvsToUpdate {
		env := append([]byte{}, e.Key...)
		env = append(env, "="...)
		env = append(env, e.Value...)
		envs = append(envs, env)
	}

	// Write the processInfo information to the file
	processInfo := InjectedProcess{
		LocalHostname:   hostname,
		InjectedEnv:     envs,
		InjectorVersion: InjectorVersion,
		LanguageName:    result.Lang.Name(),
	}

	if pkg, found := strings.CutPrefix(result.InstallationLocation, DatadogInstallerBase); found {
		// leftover /datadog-apm-library-{lang}/{version}
		elements := strings.SplitN(pkg, "/", 4)
		processInfo.TracerVersion = elements[2]
	}

	content, err := processInfo.MarshalMsg([]byte{})
	if err != nil {
		return err
	}

	_, err = injectInfoFile.Write(content)
	if err != nil {
		return err
	}

	return nil
}

// trackGuardrailsOutput writes the guardrails telemetry info to a file
func trackGuardrailsOutput(injectInfoFile io.Writer, telemetry *LibraryEntryPointTelemetry) error {
	injectionCompleted := false
	injectionsStatus := ""
	reason := ""
	for _, p := range telemetry.Points {
		for _, t := range p.Tags {
			if tag, found := strings.CutPrefix("reason:", t); found {
				reason = tag
			}
		}
		switch p.Name {
		case "library_entrypoint.error":
			injectionsStatus = "error"
		case "library_entrypoint.abort":
			injectionsStatus = "abort"
		case "library_entrypoint.complete":
			injectionCompleted = true
			injectionsStatus = "complete"
		}
	}
	guardrailsInfo := GuardrailsProcess{
		LanguageVersion:    telemetry.Metadata.LanguageVersion,
		RuntimeName:        telemetry.Metadata.RuntimeName,
		RuntimeVersion:     telemetry.Metadata.RuntimeVersion,
		InjectionCompleted: injectionCompleted,
		InjectionStatus:    injectionsStatus,
		Reason:             reason,
	}
	content, err := guardrailsInfo.MarshalMsg([]byte{})
	if err != nil {
		return err
	}
	_, err = injectInfoFile.Write(content)
	if err != nil {
		return err
	}

	return nil
}
