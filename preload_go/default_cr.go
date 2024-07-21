package preload_go

type DefaultConfigReader struct{}

func (dcr DefaultConfigReader) GetConfig(_ ConfigProps) (ProcLibConfig, error) {
	return ProcLibConfig{
		TracingEnabled:        MakePointer(true),
		LogInjection:          MakePointer(true),
		HealthMetricsEnabled:  MakePointer(true),
		RuntimeMetricsEnabled: MakePointer(true),
		TracingTags:           nil,
		TracingServiceMapping: nil,
		TracingHeaderTags:     nil,
	}, nil
}
