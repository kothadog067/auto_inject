package telemetry

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"go.uber.org/zap"
)

const (
	telemetryURLPath  = "/telemetry/proxy/api/v2/apmtelemetry"
	httpClientTimeout = 200 * time.Millisecond
)

var InjectorVersion = "unknown"

func NewDefaultClient(logger *zap.Logger) Client {
	return NewClient(
		NewDefaultConfig(logger, nil),
		logger,
		WithDefaultTags([]string{
			fmt.Sprintf("injector_version:%s", InjectorVersion),
			fmt.Sprintf("platform:%s", PlatformFromEnv()),
		}),
	)
}

func NewDefaultConfig(logger *zap.Logger, url *url.URL) ClientConfig {
	if url == nil {
		url = agentURLFromEnv(logger)
	}
	switch url.Scheme {
	case "unix":
		socketPath := url.Path
		cleanPath := fmt.Sprintf("UDS_%s", strings.NewReplacer(":", "_", "/", "_", `\`, "_").Replace(socketPath))
		return ClientConfig{
			Timeout:              httpClientTimeout,
			URL:                  "http://" + cleanPath + telemetryURLPath,
			UnixDomainSocketPath: socketPath,
		}
	default:
		return ClientConfig{
			Timeout: httpClientTimeout,
			URL:     url.String() + telemetryURLPath,
		}
	}
}
