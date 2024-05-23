//go:build minio
// +build minio

package preload_go

import (
	"context"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	_ "gocloud.dev/blob/fileblob"
	_ "gocloud.dev/blob/s3blob"

	"github.com/datadog/preload_go/pointer"
)

func TestUploadLocalTestConfigs(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY", "minioadmin")
	t.Setenv("AWS_SECRET_KEY", "minioadmin")
	t.Setenv("AWS_REGION", "us-west-2")
	tests := []struct {
		name         string
		inputURL     string
		inputEnv     string
		inputService string
		expected     Config
		wantErr      bool
	}{
		{
			name:         "found",
			inputURL:     "s3://preload?endpoint=localhost:9000&disableSSL=true&s3ForcePathStyle=true",
			inputEnv:     "dev",
			inputService: "test-svc",
			expected: Config{
				OverrideEnvVars:     true,
				TracingSamplingRate: pointer.Make(0.5),
			},
			wantErr: false,
		},
		{
			name:         "found, override env",
			inputURL:     "s3://preload?endpoint=localhost:9000&disableSSL=true&s3ForcePathStyle=true",
			inputEnv:     "dev",
			inputService: "test-svc",
			expected: Config{
				OverrideEnvVars:     true,
				TracingSamplingRate: pointer.Make(0.5),
			},
			wantErr: false,
		},
		{
			name:         "file not found",
			inputURL:     "s3://preload?endpoint=localhost:9000&disableSSL=true&s3ForcePathStyle=true",
			inputEnv:     "not-found",
			inputService: "not-found",
			expected:     Config{},
			wantErr:      true,
		},
		{
			name:         "empty url",
			inputURL:     "",
			inputEnv:     "dev",
			inputService: "test-svc",
			expected:     Config{},
			wantErr:      true,
		},
		{
			name:         "empty env and service",
			inputURL:     "s3://preload?endpoint=localhost:9000&disableSSL=true&s3ForcePathStyle=true",
			inputEnv:     "",
			inputService: "",
			expected:     Config{},
			wantErr:      true,
		},
		{
			name:         "invalid config file",
			inputURL:     "s3://preload?endpoint=localhost:9000&disableSSL=true&s3ForcePathStyle=true",
			inputEnv:     "dev",
			inputService: "invalid",
			expected:     Config{},
			wantErr:      true,
		},
		{
			name:         "invalid env",
			inputURL:     "s3://preload?endpoint=localhost:9000&disableSSL=true&s3ForcePathStyle=true",
			inputEnv:     "i\nvalid",
			inputService: "test-svc",
			expected:     Config{},
			wantErr:      true,
		},
		{
			name:         "invalid service",
			inputURL:     "s3://preload?endpoint=localhost:9000&disableSSL=true&s3ForcePathStyle=true",
			inputEnv:     "dev",
			inputService: "i\nvalid",
			expected:     Config{},
			wantErr:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bcr := BucketConfigReader{tt.inputURL}
			actualConfig, err := bcr.GetConfig(context.TODO(), ConfigProps{
				Env: tt.inputEnv,
				ServiceProps: ServiceProps{
					ConfigKey: tt.inputService,
					DDName:    tt.inputService,
				},
				Version: "",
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
