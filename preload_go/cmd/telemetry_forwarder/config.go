//go:build !windows

package main

import (
	"github.com/datadog/preload_go/config"
)

func getConfig() config.InjectionConfig {
	return config.GetConfig("/etc/datadog-agent/inject/host_config.yaml")
}
