package main

import (
	"github.com/datadog/preload_go/config"
)

func getConfig() config.InjectionConfig {
	return config.GetDefaultConfig()
}
