package preload_go

import (
	"context"
)

type DefaultConfigReader struct{}

func (dcr DefaultConfigReader) GetConfig(_ context.Context, _, _ string) (Config, error) {
	rate := 1.0
	return Config{
		TracingEnabled:   true,
		Language:         "",
		LogsInjection:    true,
		TraceSampleRate:  &rate,
		ProfilingEnabled: true,
	}, nil
}
