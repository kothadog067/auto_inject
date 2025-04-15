package telemetry

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"

	"go.uber.org/zap"
)

const telemetryURLPath = "/telemetry/proxy/api/v2/apmtelemetry"

var (
	InjectorVersion = "unknown"
)

func NewDefaultClient(logger *zap.Logger) Client {
	if telemetryFlag, found := os.LookupEnv("DD_INSTRUMENTATION_TELEMETRY_ENABLED"); found {
		if enabled, err := strconv.ParseBool(telemetryFlag); err == nil && !enabled {
			logger.Info("telemetry is disabled by environment variable DD_INSTRUMENTATION_TELEMETRY_ENABLED")
			return NewNoopClient()
		}
	}

	return NewBufferedClient(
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
			URL:                  "http://" + cleanPath + telemetryURLPath,
			UnixDomainSocketPath: socketPath,
		}
	default:
		return ClientConfig{
			URL: url.String() + telemetryURLPath,
		}
	}
}
