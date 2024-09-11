package preload_go

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInjectInfo(t *testing.T) {
	f := bytes.Buffer{}
	err := trackProcess(&f, &ProcessInfoResult{
		Found: true,
		EnvsToUpdate: []EnvVar{
			{Key: "FOO", Value: "BAR"},
		},
		InstallationLocation: "/opt/datadog-packages/datadog-apm-library-python/1.2.3/site-customize.py",
		Lang:                 Python{},
	})
	assert.NoError(t, err)

	output := InjectedProcess{}
	rest, err := output.UnmarshalMsg(f.Bytes())
	assert.NoError(t, err)
	assert.Empty(t, rest)

	assert.Equal(t, "python", output.LanguageName)
	assert.Equal(t, "1.2.3", output.TracerVersion)
	assert.Equal(t, [][]byte{
		[]byte("FOO=BAR"),
	}, output.InjectedEnv)
}

func TestGuardrailsInfo(t *testing.T) {

	type testCase struct {
		name     string
		input    LibraryEntryPointTelemetry
		expected GuardrailsProcess
	}
	testCases := []testCase{
		{name: "complete",
			input: LibraryEntryPointTelemetry{
				Metadata: PayloadMetadata{
					LanguageName:    "python",
					LanguageVersion: "3.12",
					RuntimeName:     "Cpython",
					RuntimeVersion:  "3.12",
					TracerVersion:   "2.12.0",
				},
				Points: []PayloadPoints{
					{Name: "library_entrypoint.complete"},
				},
			}, expected: GuardrailsProcess{
				LanguageVersion:    "3.12",
				RuntimeName:        "Cpython",
				RuntimeVersion:     "3.12",
				InjectionCompleted: true,
				InjectionStatus:    "complete",
			}},
		{name: "abort",
			input: LibraryEntryPointTelemetry{
				Metadata: PayloadMetadata{
					LanguageName:    "python",
					LanguageVersion: "3.12",
					RuntimeName:     "Cpython",
					RuntimeVersion:  "3.12",
					TracerVersion:   "2.12.0",
				},
				Points: []PayloadPoints{
					{Name: "library_entrypoint.abort"},
				},
			}, expected: GuardrailsProcess{
				LanguageVersion:    "3.12",
				RuntimeName:        "Cpython",
				RuntimeVersion:     "3.12",
				InjectionCompleted: false,
				InjectionStatus:    "abort",
			}},
		{
			name: "error",
			input: LibraryEntryPointTelemetry{
				Metadata: PayloadMetadata{
					LanguageName:    "python",
					LanguageVersion: "3.12",
					RuntimeName:     "Cpython",
					RuntimeVersion:  "3.12",
					TracerVersion:   "2.12.0",
				},
				Points: []PayloadPoints{
					{Name: "library_entrypoint.error"},
				},
			}, expected: GuardrailsProcess{
				LanguageVersion:    "3.12",
				RuntimeName:        "Cpython",
				RuntimeVersion:     "3.12",
				InjectionCompleted: false,
				InjectionStatus:    "error",
			}},
	}
	for _, c := range testCases {
		t.Run(c.name, func(t *testing.T) {
			f := bytes.Buffer{}
			err := trackGuardrailsOutput(&f, &c.input)
			assert.NoError(t, err)

			output := GuardrailsProcess{}
			rest, err := output.UnmarshalMsg(f.Bytes())
			assert.NoError(t, err)
			assert.Empty(t, rest)

			assert.Equal(t, &c.expected, &output)
		})
	}
}
