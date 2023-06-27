package preload_go

import (
	"context"
)

type DefaultConfigReader struct{}

func (dcr DefaultConfigReader) GetConfig(_ context.Context, _ ConfigProps) (Config, error) {
	return Config{
		Version:                        1,
		ServiceLanguage:                "",
		Tracing:                        makePointer(true),
		LogInjection:                   makePointer(true),
		HealthMetrics:                  makePointer(true),
		RuntimeMetrics:                 makePointer(true),
		TracingSamplingRate:            makePointer(1.0),
		TracingRateLimit:               makePointer(100),
		TracingTags:                    nil,
		TracingServiceMapping:          nil,
		TracingHeaderTags:              nil,
		AdditionalEnvironmentVariables: nil,
	}, nil
}
