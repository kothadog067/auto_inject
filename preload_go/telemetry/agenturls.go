package telemetry

import (
	"net"
	"net/url"
	"os"

	"go.uber.org/zap"
)

const (
	UnixDomainSocketPath string = "/var/run/datadog/apm.socket"
	DogstatsDSocketPath  string = "/var/run/datadog/dsd.socket"
)

func agentURLFromEnv(logger *zap.Logger) *url.URL {
	if agentURL := os.Getenv("DD_TRACE_AGENT_URL"); agentURL != "" {
		logger.Debug("url", zap.String("url", agentURL))
		u, err := url.Parse(agentURL)
		if err != nil {
			logger.Warn("Failed to parse DD_TRACE_AGENT_URL", zap.Error(err))
		} else {
			switch u.Scheme {
			case "unix", "http", "https":
				return u
			default:
				logger.Warn("Unsupported protocol in Agent URL. Must be one of: http, https, unix.",
					zap.String("protocol", u.Scheme),
					zap.String("url", agentURL))
			}
		}
	}

	host, providedHost := os.LookupEnv("DD_AGENT_HOST")
	port, providedPort := os.LookupEnv("DD_TRACE_AGENT_PORT")
	if host == "" {
		// We treat set but empty the same as unset
		providedHost = false
		host = "localhost"
	}
	if port == "" {
		// We treat set but empty the same as unset
		providedPort = false
		port = "8126"
	}
	httpURL := &url.URL{
		Scheme: "http",
		Host:   net.JoinHostPort(host, port),
	}
	if providedHost || providedPort {
		return httpURL
	}

	if _, err := os.Stat(UnixDomainSocketPath); err == nil {
		return &url.URL{
			Scheme: "unix",
			Path:   UnixDomainSocketPath,
		}
	}

	return httpURL
}

// defaultDogstatsdAddr returns the default connection address for Dogstatsd.
//
//nolint:unused
//lint:ignore U1000 keeping this function around for now
func defaultDogstatsdAddr() string {
	if url := os.Getenv("DD_DOGSTATSD_URL"); url != "" {
		return url
	}
	envHost, envPort := os.Getenv("DD_AGENT_HOST"), os.Getenv("DD_DOGSTATSD_PORT")
	if _, err := os.Stat(DogstatsDSocketPath); err == nil && envHost == "" && envPort == "" {
		// socket exists and user didn't specify otherwise via env vars
		return "unix://" + DogstatsDSocketPath
	}

	host, port := "localhost", "8125"
	if envHost != "" {
		host = envHost
	}
	if envPort != "" {
		port = envPort
	}

	return net.JoinHostPort(host, port)
}
