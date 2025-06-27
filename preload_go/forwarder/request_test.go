package forwarder_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/datadog/preload_go/forwarder"
	"github.com/datadog/preload_go/metadata"
)

func TestEnrich(t *testing.T) {
	tests := []struct {
		name     string
		payload  forwarder.LibraryEntryPointTelemetry
		expected forwarder.LibraryEntryPointTelemetry
	}{
		{
			name: "success enrich",
			payload: forwarder.LibraryEntryPointTelemetry{
				Metadata: forwarder.PayloadMetadata{
					LanguageName:    "go",
					LanguageVersion: "1.20",
					RuntimeName:     "go",
					RuntimeVersion:  "1.20",
					TracerName:      "dd-trace-go",
					TracerVersion:   "1.0.0",
					Pid:             12345,
				},
				Points: []forwarder.PayloadPoints{
					{
						Name: forwarder.SuccessMetricPrefix,
						Tags: []string{"tag1:value1", "tag2:value2"},
					},
				},
			},
			expected: forwarder.LibraryEntryPointTelemetry{
				Metadata: forwarder.PayloadMetadata{
					LanguageName:    "go",
					LanguageVersion: "1.20",
					RuntimeName:     "go",
					RuntimeVersion:  "1.20",
					TracerName:      "dd-trace-go",
					TracerVersion:   "1.0.0",
					Pid:             12345,
					Result:          metadata.ResultSuccess,
					ResultClass:     metadata.ResultClassSuccess,
					ResultReason:    "the tracer was successfully injected",
				},
			},
		},
		{
			name: "abort enrich",
			payload: forwarder.LibraryEntryPointTelemetry{
				Metadata: forwarder.PayloadMetadata{
					LanguageName:    "go",
					LanguageVersion: "1.20",
					RuntimeName:     "go",
					RuntimeVersion:  "1.20",
					TracerName:      "dd-trace-go",
					TracerVersion:   "1.0.0",
					Pid:             12345,
				},
				Points: []forwarder.PayloadPoints{
					{
						Name: forwarder.AbortMetricPrefix,
						Tags: []string{"tag1:value1", "reason:incompatible_runtime"},
					},
				},
			},
			expected: forwarder.LibraryEntryPointTelemetry{
				Metadata: forwarder.PayloadMetadata{
					LanguageName:    "go",
					LanguageVersion: "1.20",
					RuntimeName:     "go",
					RuntimeVersion:  "1.20",
					TracerName:      "dd-trace-go",
					TracerVersion:   "1.0.0",
					Pid:             12345,
					Result:          metadata.ResultAbort,
					ResultClass:     metadata.ResultClassIncompatibleRuntime,
					ResultReason:    "incompatible runtime",
				},
			},
		},
		{
			name: "failed enrich",
			payload: forwarder.LibraryEntryPointTelemetry{
				Metadata: forwarder.PayloadMetadata{
					LanguageName:    "go",
					LanguageVersion: "1.20",
					RuntimeName:     "go",
					RuntimeVersion:  "1.20",
					TracerName:      "dd-trace-go",
					TracerVersion:   "1.0.0",
					Pid:             12345,
				},
				Points: []forwarder.PayloadPoints{
					{
						Name: forwarder.ErrorMetricPrefix,
						Tags: []string{"tag1:value1", "error_type:incorrect_installation"},
					},
				},
			},
			expected: forwarder.LibraryEntryPointTelemetry{
				Metadata: forwarder.PayloadMetadata{
					LanguageName:    "go",
					LanguageVersion: "1.20",
					RuntimeName:     "go",
					RuntimeVersion:  "1.20",
					TracerName:      "dd-trace-go",
					TracerVersion:   "1.0.0",
					Pid:             12345,
					Result:          metadata.ResultError,
					ResultClass:     metadata.ResultClassIncorrectInstallation,
					ResultReason:    "incorrect installation",
				},
			},
		},
		{
			name: "result and reason already set",
			payload: forwarder.LibraryEntryPointTelemetry{
				Metadata: forwarder.PayloadMetadata{
					LanguageName:    "go",
					LanguageVersion: "1.20",
					RuntimeName:     "go",
					RuntimeVersion:  "1.20",
					TracerName:      "dd-trace-go",
					TracerVersion:   "1.0.0",
					Pid:             12345,
					Result:          metadata.ResultAbort,
					ResultClass:     metadata.ResultClassIncorrectInstallation,
					ResultReason:    "missing dependency",
				},
				Points: []forwarder.PayloadPoints{
					{
						Name: forwarder.AbortMetricPrefix,
						Tags: []string{"tag1:value1", "error_type:missing_dependency"},
					},
				},
			},
			expected: forwarder.LibraryEntryPointTelemetry{
				Metadata: forwarder.PayloadMetadata{
					LanguageName:    "go",
					LanguageVersion: "1.20",
					RuntimeName:     "go",
					RuntimeVersion:  "1.20",
					TracerName:      "dd-trace-go",
					TracerVersion:   "1.0.0",
					Pid:             12345,
					Result:          metadata.ResultAbort,
					ResultClass:     metadata.ResultClassIncorrectInstallation,
					ResultReason:    "missing dependency",
				},
			},
		},
		{
			name: "tracer name not set",
			payload: forwarder.LibraryEntryPointTelemetry{
				Metadata: forwarder.PayloadMetadata{
					LanguageName:    "go",
					LanguageVersion: "1.20",
					RuntimeName:     "go",
					RuntimeVersion:  "1.20",
					TracerName:      "",
					TracerVersion:   "1.0.0",
					Pid:             12345,
				},
				Points: []forwarder.PayloadPoints{
					{
						Name: forwarder.SuccessMetricPrefix,
						Tags: []string{"tag1:value1", "tag2:value2"},
					},
				},
			},
			expected: forwarder.LibraryEntryPointTelemetry{
				Metadata: forwarder.PayloadMetadata{
					LanguageName:    "go",
					LanguageVersion: "1.20",
					RuntimeName:     "go",
					RuntimeVersion:  "1.20",
					TracerName:      "go",
					TracerVersion:   "1.0.0",
					Pid:             12345,
					Result:          metadata.ResultSuccess,
					ResultClass:     metadata.ResultClassSuccess,
					ResultReason:    "the tracer was successfully injected",
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.payload.Enrich()
			require.Equal(t, tt.expected.Metadata.LanguageName, tt.payload.Metadata.LanguageName)
			require.Equal(t, tt.expected.Metadata.LanguageVersion, tt.payload.Metadata.LanguageVersion)
			require.Equal(t, tt.expected.Metadata.RuntimeName, tt.payload.Metadata.RuntimeName)
			require.Equal(t, tt.expected.Metadata.RuntimeVersion, tt.payload.Metadata.RuntimeVersion)
			require.Equal(t, tt.expected.Metadata.TracerName, tt.payload.Metadata.TracerName)
			require.Equal(t, tt.expected.Metadata.TracerVersion, tt.payload.Metadata.TracerVersion)
			require.Equal(t, tt.expected.Metadata.Pid, tt.payload.Metadata.Pid)
			require.Equal(t, tt.expected.Metadata.Result, tt.payload.Metadata.Result)
			require.Equal(t, tt.expected.Metadata.ResultClass, tt.payload.Metadata.ResultClass)
			require.Equal(t, tt.expected.Metadata.ResultReason, tt.payload.Metadata.ResultReason)
		})
	}
}
