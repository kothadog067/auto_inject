package telemetry

import "os"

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
