package telemetry

import (
	"context"
	"errors"
	"fmt"
)

type MetricSender struct {
	LocalTelemetry *LocalTelemetryClient
	// InstruTelClient *InstruTelClient
	seqID       int64
	StatsClient StatClient
}

// Success is called to report that a tracer injection was successful.
func (ms *MetricSender) Success(ctx context.Context, platform Platform, info TelemetryInfo) error {
	return ms.doSend(ctx, platform, info, "success")
}

func (ms *MetricSender) doSend(ctx context.Context, platform Platform, info TelemetryInfo, status string) (err error) {
	insrTelErr := ms.LocalTelemetry.WriteStatus(status)
	// send user-visible information about lib injection via the agent
	statsdErr := ms.StatsClient.Count(fmt.Sprintf("datadog.apm.%s_lib_injection.%s", platform, status),
		1,
		[]string{
			fmt.Sprintf("language:%s", mapLanguage(info.Ti.Language)),
			fmt.Sprintf("version:%s", info.Ti.TracerVersion)},
		1)
	if statsdErr == nil {
		ms.StatsClient.Close()
	}
	return errors.Join(insrTelErr, statsdErr)
}

type StatClient interface {
	Count(name string, value int64, tags []string, rate float64) error
	Close() error
}

// Failure is called to report that a tracer injection was unsuccessful.
func (ms *MetricSender) Failure(ctx context.Context, platform Platform, info TelemetryInfo) error {
	return ms.doSend(ctx, platform, info, "failure")
}

type Platform string

const (
	Direct Platform = "host"
	Docker Platform = "docker"
	K8S    Platform = "k8s"
)

type ServiceInfo struct {
	Service string
	Env     string
	Version string
}

type TracerInfo struct {
	Language        string
	TracerVersion   string
	LanguageVersion string
}

type TelemetryInfo struct {
	Si ServiceInfo
	Ti TracerInfo
}

const UnknownValue = "UNKNOWN"

func NormalizeTelemetryInfo(info *TelemetryInfo) {
	if info.Ti.Language == "" {
		info.Ti.Language = UnknownValue
	}
	if info.Ti.TracerVersion == "" {
		info.Ti.TracerVersion = UnknownValue
	}
	if info.Ti.LanguageVersion == "" {
		info.Ti.LanguageVersion = UnknownValue
	}
	if info.Si.Service == "" {
		info.Si.Service = UnknownValue
	}
}
