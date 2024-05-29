package telemetry

import (
	"os"
	"path"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/datadog/preload_go/pointer"
)

func TestMetricSender_buildInstallationTelemetry(t *testing.T) {
	ms := MetricSender{}
	tempDir := t.TempDir()
	installJSONLocation := path.Join(tempDir, "install.json")
	os.WriteFile(installJSONLocation, []byte(`{"install_id":"af0d6ae2-f3a5-4e00-a203-9389ff13eea4","install_type":"linux_single_step_hst","install_time":1716240637}`), 0600)
	installJSONLocationEmpty := path.Join(tempDir, "install_empty.json")
	os.WriteFile(installJSONLocationEmpty, []byte(`{"install_id":"","install_type":"","install_time":0}`), 0600)
	installJSONLocationBadJSON := path.Join(tempDir, "install_bad.json")
	os.WriteFile(installJSONLocationBadJSON, []byte(`{"This is not valid JSON`), 0600)
	data := []struct {
		name                string
		installJSONLocation string
		platform            Platform
		si                  ServiceInfo
		ti                  TracerInfo
		status              Status
		it                  InstallationTelemetry
	}{
		{
			name:                "works",
			installJSONLocation: installJSONLocation,
			platform:            "host",
			si: ServiceInfo{
				Service: "my_service",
				Env:     "dev",
				Version: "",
			},
			ti: TracerInfo{
				Language:        "jvm",
				TracerVersion:   "1.20",
				LanguageVersion: "",
			},
			status: "success",
			it: InstallationTelemetry{
				RequestType: "apm-onboarding-event",
				APIVersion:  "v2",
				Payload: InstallationPayload{
					EventName: "service.library_injection.successful",
					Tags: InstallationTags{
						ServiceName:   "my_service",
						Env:           pointer.Make("dev"),
						LibLanguage:   pointer.Make("jvm"),
						LibVersion:    pointer.Make("1.20"),
						InstallTime:   1716240637,
						InstallType:   "linux_single_step_hst",
						InstallID:     "af0d6ae2-f3a5-4e00-a203-9389ff13eea4",
						Architecture:  "host",
						InjectionTime: 12345,
						AgentHostname: "Doesn't matter",
						AgentVersion:  nil,
					},
				},
				Error: InstallationError{
					Code:    0,
					Message: "",
				},
			},
		},
		{
			name:                "works_bad_json",
			installJSONLocation: installJSONLocationBadJSON,
			platform:            "host",
			si: ServiceInfo{
				Service: "my_service",
				Env:     "dev",
				Version: "",
			},
			ti: TracerInfo{
				Language:        "jvm",
				TracerVersion:   "1.20",
				LanguageVersion: "",
			},
			status: "success",
			it: InstallationTelemetry{
				RequestType: "apm-onboarding-event",
				APIVersion:  "v2",
				Payload: InstallationPayload{
					EventName: "service.library_injection.successful",
					Tags: InstallationTags{
						ServiceName:   "my_service",
						Env:           pointer.Make("dev"),
						LibLanguage:   pointer.Make("jvm"),
						LibVersion:    pointer.Make("1.20"),
						InstallTime:   0,
						InstallType:   "empty",
						InstallID:     "empty",
						Architecture:  "host",
						InjectionTime: 12345,
						AgentHostname: "Doesn't matter",
						AgentVersion:  nil,
					},
				},
				Error: InstallationError{
					Code:    1,
					Message: "unexpected end of JSON input",
				},
			},
		},
		{
			name:                "works_empty",
			installJSONLocation: installJSONLocationEmpty,
			platform:            "host",
			si: ServiceInfo{
				Service: "my_service",
				Env:     "dev",
				Version: "",
			},
			ti: TracerInfo{
				Language:        "jvm",
				TracerVersion:   "1.20",
				LanguageVersion: "",
			},
			status: "success",
			it: InstallationTelemetry{
				RequestType: "apm-onboarding-event",
				APIVersion:  "v2",
				Payload: InstallationPayload{
					EventName: "service.library_injection.successful",
					Tags: InstallationTags{
						ServiceName:   "my_service",
						Env:           pointer.Make("dev"),
						LibLanguage:   pointer.Make("jvm"),
						LibVersion:    pointer.Make("1.20"),
						InstallTime:   0,
						InstallType:   "empty",
						InstallID:     "empty",
						Architecture:  "host",
						InjectionTime: 12345,
						AgentHostname: "Doesn't matter",
						AgentVersion:  nil,
					},
				},
				Error: InstallationError{
					Code:    0,
					Message: "",
				},
			},
		},
		{
			name:                "wrong_json_location",
			installJSONLocation: "bad_location",
			platform:            "host",
			si: ServiceInfo{
				Service: "my_service",
				Env:     "dev",
				Version: "",
			},
			ti: TracerInfo{
				Language:        "jvm",
				TracerVersion:   "1.20",
				LanguageVersion: "",
			},
			status: "success",
			it: InstallationTelemetry{
				RequestType: "apm-onboarding-event",
				APIVersion:  "v2",
				Payload: InstallationPayload{
					EventName: "service.library_injection.successful",
					Tags: InstallationTags{
						ServiceName:   "my_service",
						Env:           pointer.Make("dev"),
						LibLanguage:   pointer.Make("jvm"),
						LibVersion:    pointer.Make("1.20"),
						InstallTime:   0,
						InstallType:   "",
						InstallID:     "",
						Architecture:  "host",
						InjectionTime: 12345,
						AgentHostname: "Doesn't matter",
						AgentVersion:  nil,
					},
				},
				Error: InstallationError{
					Code:    18,
					Message: "CantFindInstallJson",
				},
			},
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			ms.InstallJSONLocation = d.installJSONLocation
			it := ms.buildInstallationTelemetry(d.platform, d.si, d.ti, d.status)
			if diff := cmp.Diff(d.it, it,
				cmp.FilterPath(func(path cmp.Path) bool {
					return path.GoString() == `{telemetry.InstallationTelemetry}.Payload.Tags.InjectionTime`
				}, cmp.Ignore()),
				cmp.FilterPath(func(path cmp.Path) bool {
					return path.GoString() == `{telemetry.InstallationTelemetry}.Payload.Tags.AgentHostname`
				}, cmp.Ignore()),
			); diff != "" {
				t.Error(diff)
			}
		})
	}
}
