package preload_go

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	_ "gocloud.dev/blob/fileblob"
)

func Test_downloadFromBucket(t *testing.T) {
	tests := []struct {
		name          string
		inputURL      string
		inputFilePath string
		expected      ConfigFile
		wantErr       bool
	}{
		{
			name:          "found",
			inputURL:      "file://./testdata",
			inputFilePath: "dev/test-svc.yaml",
			expected:      ConfigFile{Content: []byte("tracing_sampling_rate: 0.5\n"), LastUpdate: fileModTime("./testdata/dev/test-svc.yaml")},
			wantErr:       false,
		},
		{
			name:          "file not found",
			inputURL:      "file://./testdata",
			inputFilePath: "dev/not-found.yaml",
			expected:      ConfigFile{},
			wantErr:       true,
		},
		{
			name:          "bucket not found",
			inputURL:      "file://./not-found",
			inputFilePath: "dev/test-svc.yaml",
			expected:      ConfigFile{},
			wantErr:       true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actualFile, err := downloadFromBucket(context.TODO(), tt.inputURL, tt.inputFilePath)
			if (err != nil) != tt.wantErr {
				t.Errorf("downloadFromBucket() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if diff := cmp.Diff(actualFile, tt.expected); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func floatp(f float64) *float64 {
	return &f
}

func TestBucketConfigReader_GetConfig(t *testing.T) {
	type args struct {
	}
	tests := []struct {
		name         string
		inputURL     string
		inputEnv     string
		inputService string
		expected     LibraryConfig
		wantErr      bool
	}{
		{
			name:         "found",
			inputURL:     "file://./testdata",
			inputEnv:     "dev",
			inputService: "test-svc",
			expected: LibraryConfig{
				OverrideEnvVars:     true,
				TracingSamplingRate: MakePointer(0.5),
			},
			wantErr: false,
		},
		{
			name:         "found, override env",
			inputURL:     "file://./testdata",
			inputEnv:     "dev",
			inputService: "test-svc",
			expected: LibraryConfig{
				OverrideEnvVars:     true,
				TracingSamplingRate: MakePointer(0.5),
			},
			wantErr: false,
		},
		{
			name:         "file not found",
			inputURL:     "file://./testdata",
			inputEnv:     "not-found",
			inputService: "not-found",
			expected:     LibraryConfig{},
			wantErr:      true,
		},
		{
			name:         "empty url",
			inputURL:     "",
			inputEnv:     "dev",
			inputService: "test-svc",
			expected:     LibraryConfig{},
			wantErr:      true,
		},
		{
			name:         "empty env and service",
			inputURL:     "file://./testdata",
			inputEnv:     "",
			inputService: "",
			expected:     LibraryConfig{},
			wantErr:      true,
		},
		{
			name:         "invalid config file",
			inputURL:     "file://./testdata",
			inputEnv:     "dev",
			inputService: "invalid",
			expected:     LibraryConfig{},
			wantErr:      true,
		},
		{
			name:         "invalid env",
			inputURL:     "file://./testdata",
			inputEnv:     "i\nvalid",
			inputService: "test-svc",
			expected:     LibraryConfig{},
			wantErr:      true,
		},
		{
			name:         "invalid service",
			inputURL:     "file://./testdata",
			inputEnv:     "dev",
			inputService: "i\nvalid",
			expected:     LibraryConfig{},
			wantErr:      true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bcr := BucketConfigReader{Url: tt.inputURL}
			actualConfig, err := bcr.GetConfig(context.TODO(), ConfigProps{
				Env:          tt.inputEnv,
				ServiceProps: ServiceProps{ConfigKey: tt.inputService},
				Version:      "",
			})
			if (err != nil) != tt.wantErr {
				t.Errorf("BucketConfigReader.GetConfig() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			less := func(a, b string) bool { return a < b }
			if diff := cmp.Diff(actualConfig, tt.expected, cmpopts.SortSlices(less)); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func fileModTime(name string) time.Time {
	file, err := os.Stat(name)
	if err != nil {
		panic(err)
	}
	return file.ModTime()
}
