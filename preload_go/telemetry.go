package preload_go

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"go.uber.org/zap"

	"github.com/datadog/preload_go/telemetry"
)

const (
	UnknownValue    string = "unknown"
	InjectorVersion        = UnknownValue
)

type ContainerEnv string

const (
	ContainerEnvNone   ContainerEnv = "host"
	ContainerEnvDocker ContainerEnv = "docker"
	ContainerEnvK8s    ContainerEnv = "k8s"
)

type TelemetryClientInterface interface {
	Incr(telemetry.TelemetryInfo, string, float64, []string)
	Flush(context.Context) error
}

type TelemetryClient struct {
	client telemetry.Client
	Tags   []string
}

func TelemetryClientConfig(logger *zap.Logger, url *url.URL) telemetry.ClientConfig {
	if url == nil {
		url = agentURLFromEnv(logger)
	}
	switch url.Scheme {
	case "unix":
		socketPath := url.Path
		cleanPath := fmt.Sprintf("UDS_%s", strings.NewReplacer(":", "_", "/", "_", `\`, "_").Replace(socketPath))
		return telemetry.ClientConfig{
			URL:                  "http://" + cleanPath + "/telemetry/proxy/api/v2/apmtelemetry",
			UnixDomainSocketPath: socketPath,
		}
	default:
		return telemetry.ClientConfig{
			URL: url.String() + "/telemetry/proxy/api/v2/apmtelemetry",
		}
	}
}

func NewTelemetryClient(logger *zap.Logger, tags []string) *TelemetryClient {
	return &TelemetryClient{
		client: telemetry.NewClient(TelemetryClientConfig(logger, nil), logger),
		Tags:   tags,
	}
}

func (tc TelemetryClient) normalizeTelemetryInfo(info telemetry.TelemetryInfo) telemetry.TelemetryInfo {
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
	if info.Si.Env == "" {
		info.Si.Env = UnknownValue
	}
	return info
}

func (tc TelemetryClient) Incr(ti telemetry.TelemetryInfo, name string, val float64, tags []string) {
	tags = append(tags, tc.Tags...)
	tc.client.Incr(tc.normalizeTelemetryInfo(ti), name, val, tags)
}

func (tc TelemetryClient) Flush(ctx context.Context) error {
	return tc.client.Flush(ctx)
}
