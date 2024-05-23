package preload_go

import (
	"context"

	"github.com/datadog/preload_go/pointer"
)

type DefaultConfigReader struct{}

func (dcr DefaultConfigReader) GetConfig(_ context.Context, _ ConfigProps) (Config, error) {
	return Config{
		Version:                        1,
		ServiceLanguage:                "",
		Tracing:                        pointer.Make(true),
		LogInjection:                   pointer.Make(true),
		HealthMetrics:                  pointer.Make(true),
		RuntimeMetrics:                 pointer.Make(true),
		TracingTags:                    nil,
		TracingServiceMapping:          nil,
		TracingHeaderTags:              nil,
		AdditionalEnvironmentVariables: nil,
	}, nil
}
