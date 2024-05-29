package telemetry

import (
	"encoding/json"
	"os"
	"time"

	"github.com/datadog/preload_go/pointer"
)

/*
{
    "request_type":"apm-onboarding-event",
    "api_version":"v2",
    "payload":{
       "event_name":"service.library_injection.successful",
       "tags":{
 "service_name": "testing_service",
 "env": "staging",
 "lib_language": "jvm",
 "lib_version": "1.6.0"
 "install_time": 1699479027,
 "install_type": "linux_single_step",
 "install_id": "af345157-46cb-5e3a-bf93-edd8c20c53e9",
 "architecture": "docker",
 "injection_time": 1699479027,
 "agent_hostname": i-h24fj34fs,
 "agent_version": "1.7.4"
},
 "error": {
	code: 0
	message: ""
}
       },
}
*/

type InstallationTags struct {
	ServiceName   string   `json:"service_name"`
	Env           *string  `json:"env,omitempty"`
	LibLanguage   *string  `json:"lib_language,omitempty"`
	LibVersion    *string  `json:"lib_version,omitempty"`
	InstallTime   int64    `json:"install_time"`
	InstallType   string   `json:"install_type"`
	InstallID     string   `json:"install_id"`
	Architecture  Platform `json:"architecture"`
	InjectionTime int64    `json:"injection_time"`
	AgentHostname string   `json:"agent_hostname"`
	AgentVersion  *string  `json:"agent_version"`
}

type InstallationPayload struct {
	EventName string           `json:"event_name"`
	Tags      InstallationTags `json:"tags"`
}

type InstallationError struct {
	Code    int    `json:"code,"`
	Message string `json:"message"`
}

const (
	InstallationAPIVersion       = "v2"
	InstallationEventNameSuccess = "service.library_injection.successful"
	InstallationEventNameFailed  = "service.library_injection.failed"
)

type InstallationTelemetry struct {
	RequestType RequestType         `json:"request_type"`
	APIVersion  string              `json:"api_version"`
	Payload     InstallationPayload `json:"payload"`
	Error       InstallationError   `json:"error,omitempty"`
}

func (it InstallationTelemetry) Type() RequestType {
	return it.RequestType
}

func (ms *MetricSender) buildInstallationTelemetry(platform Platform, si ServiceInfo, ti TracerInfo, status Status) InstallationTelemetry {
	var instError InstallationError

	eventName := InstallationEventNameSuccess
	if status == Failure {
		eventName = InstallationEventNameFailed
	}

	var env *string
	if si.Env != "" {
		env = pointer.Make(si.Env)
	}

	var language *string
	if ti.Language != "" {
		language = pointer.Make(mapLanguage(ti.Language))
	}

	var version *string
	if ti.TracerVersion != "" {
		version = pointer.Make(ti.TracerVersion)
	}

	// read the install.json file
	//{"install_id":"af0d6ae2-f3a5-4e00-a203-9389ff13eea4","install_type":"linux_single_step_hst","install_time":1716240637}
	var installInfo struct {
		InstallID   string `json:"install_id"`
		InstallType string `json:"install_type"`
		InstallTime int64  `json:"install_time"`
	}
	// this is the location on linux. The injection code only supports linux, so
	// it seems OK to hard-code this.
	contents, err := os.ReadFile(ms.InstallJSONLocation)
	if err != nil {
		// can't read file, populate to indicate that
		instError.Code = 18
		instError.Message = "CantFindInstallJson"
	} else {
		err = json.Unmarshal(contents, &installInfo)
		if err != nil {
			// indicate an error
			instError.Code = 1
			instError.Message = err.Error()
		}
		if installInfo.InstallID == "" {
			installInfo.InstallID = "empty"
		}
		if installInfo.InstallType == "" {
			installInfo.InstallType = "empty"
		}
	}

	hostname, err := os.Hostname()
	if err != nil {
		instError.Code = 1
		instError.Message = err.Error()
	}

	return InstallationTelemetry{
		RequestType: InstallationRequestType,
		APIVersion:  InstallationAPIVersion,
		Payload: InstallationPayload{
			EventName: eventName,
			Tags: InstallationTags{
				ServiceName:   si.Service,
				Env:           env,
				LibLanguage:   language,
				LibVersion:    version,
				InstallTime:   installInfo.InstallTime,
				InstallType:   installInfo.InstallType,
				InstallID:     installInfo.InstallID,
				Architecture:  platform,
				InjectionTime: time.Now().Unix(),
				AgentHostname: hostname,
				AgentVersion:  nil,
			},
		},
		Error: instError,
	}
}
