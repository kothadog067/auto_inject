package preload_go

import (
	"context"
)

type DefaultConfigReader struct{}

func (dcr DefaultConfigReader) GetConfig(_ context.Context, _, _ string) (Config, error) {
	rate := 1.0
	return Config{
		Version:                        1,
		ServiceLanguage:                "java",
		Tracing:                        boolP(true),
		LogInjection:                   boolP(true),
		HealthMetrics:                  boolP(true),
		RuntimeMetrics:                 boolP(true),
		TracingSamplingRate:            &rate,
		TracingRateLimit:               intP(1),
		TracingTags:                    []string{"DD_INJECTION:true"},
		TracingServiceMapping:          nil,
		TracingHeaderTags:              nil,
		AdditionalEnvironmentVariables: nil,
	}, nil
}
