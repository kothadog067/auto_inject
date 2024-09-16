package preload_go

import (
	"testing"
)

func TestLibraryConfigFieldsSupporPerLanguage(t *testing.T) {
	for _, tt := range []struct {
		name    string
		library hasLibraryConfigurationSupport
	}{
		{"dotnet", DotNet{}},
		{"python", Python{}},
		{"java", Java{}},
		{"php", PHP{}},
		{"ruby", Ruby{}},
		{"nodejs", Node{}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			support := tt.library.LibraryConfigurationSupport()
			for _, field := range allLibraryConfigFields {
				_, exists := support.Fields[field]
				if !exists {
					t.Errorf("field %v is not in library support, expected to be exhaustive", field)
				}
			}
		})
	}
}

func TestLibraryConfigFields(t *testing.T) {
	var config LibraryConfig
	for _, field := range allLibraryConfigFields {
		_, err := field.value(config)
		if err != nil {
			t.Errorf("unexpected error for field %v: %v", field, err)
		}
	}
}
