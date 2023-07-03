package preload_go

import (
	"context"
)

type DefaultConfigReader struct{}

func (dcr DefaultConfigReader) GetConfig(_ context.Context, _ ConfigProps) (Config, error) {
	return Config{
		Version:                        1,
		ServiceLanguage:                "",
		Tracing:                        MakePointer(true),
		LogInjection:                   MakePointer(true),
		HealthMetrics:                  MakePointer(true),
		RuntimeMetrics:                 MakePointer(true),
		TracingTags:                    nil,
		TracingServiceMapping:          nil,
		TracingHeaderTags:              nil,
		AdditionalEnvironmentVariables: nil,
	}, nil
}
