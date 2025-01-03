package preload_go

import (
	"fmt"
	"net/url"
	"strings"

	"go.uber.org/zap"

	"github.com/datadog/preload_go/platform"
	"github.com/datadog/preload_go/telemetry"
)

const telemetryURLPath = "/telemetry/proxy/api/v2/apmtelemetry"

func TelemetryClientConfig(logger *zap.Logger, url *url.URL) telemetry.ClientConfig {
	if url == nil {
		url = agentURLFromEnv(logger)
	}
	switch url.Scheme {
	case "unix":
		socketPath := url.Path
		cleanPath := fmt.Sprintf("UDS_%s", strings.NewReplacer(":", "_", "/", "_", `\`, "_").Replace(socketPath))
		return telemetry.ClientConfig{
			URL:                  "http://" + cleanPath + telemetryURLPath,
			UnixDomainSocketPath: socketPath,
		}
	default:
		return telemetry.ClientConfig{
			URL: url.String() + telemetryURLPath,
		}
	}
}

func NewTelemetryClient(logger *zap.Logger) telemetry.Client {
	return telemetry.NewClient(
		TelemetryClientConfig(logger, nil),
		logger,
		telemetry.WithDefaultTags([]string{
			fmt.Sprintf("injector_version:%s", InjectorVersion),
			fmt.Sprintf("platform:%s", platform.PlatformFromEnv()),
		}),
	)
}
