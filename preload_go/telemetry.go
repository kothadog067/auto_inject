package preload_go

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"strings"

	"go.uber.org/zap"

	"github.com/datadog/preload_go/telemetry"
)

const (
	UnknownValue string = "unknown"
)

type Platform string

const (
	PlatformNone   Platform = "host"
	PlatformDocker Platform = "docker"
	PlatformK8s    Platform = "k8s"
)

func PlatformFromEnv() Platform {
	if val, ok := os.LookupEnv("DD_INJECT_SENDER_TYPE"); ok {
		return Platform(val)
	}

	return PlatformNone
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

func NewTelemetryClient(logger *zap.Logger) *TelemetryClient {
	tags := []string{
		fmt.Sprintf("injector_version:%s", InjectorVersion),
		fmt.Sprintf("platform:%s", PlatformFromEnv()),
	}
	return &TelemetryClient{
		client: telemetry.NewClient(TelemetryClientConfig(logger, nil), logger),
		Tags:   tags,
	}
}

func (tc TelemetryClient) Incr(ti telemetry.Meta, metrics ...telemetry.Metric) {
	for i, m := range metrics {
		metrics[i].Tags = append(m.Tags, tc.Tags...)
	}
	tc.client.Incr(ti.Normalized(UnknownValue), metrics...)
}

func (tc TelemetryClient) Flush(ctx context.Context) error {
	return tc.client.Flush(ctx)
}
