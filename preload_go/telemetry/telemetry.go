package telemetry

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"

	"go.uber.org/zap"

	"github.com/datadog/preload_go/version"
)

const telemetryURLPath = "/telemetry/proxy/api/v2/apmtelemetry"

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
			fmt.Sprintf("injector_version:%s", version.InjectorVersion),
			fmt.Sprintf("platform:%s", PlatformFromEnv()),
		}),
	)
}

// originDetectionHeaders returns common request headers
// for this telemetry client so that every request it makes
// can be correlated with container information (if this is running
// in a containerized environment).
func originDetectionHeaders() map[string]string {
	headers := map[string]string{}
	if val, ok := os.LookupEnv("DD_ENTITY_ID"); ok {
		headers["Datadog-Entity-ID"] = val
	}
	if val, ok := os.LookupEnv("DD_EXTERNAL_ENV"); ok {
		headers["Datadog-External-Env"] = val
	}
	return headers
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
			Headers:              originDetectionHeaders(),
		}
	default:
		return ClientConfig{
			URL:     url.String() + telemetryURLPath,
			Headers: originDetectionHeaders(),
		}
	}
}
