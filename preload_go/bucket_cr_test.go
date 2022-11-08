package preload_go

import (
	"context"
	"fmt"
	"github.com/minio/minio-go/v7"
	"log"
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
			expected:      ConfigFile{Content: []byte("sampling_rate: 0.5\n"), LastUpdate: fileModTime("./testdata/dev/test-svc.yaml")},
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
		expected     Config
		wantErr      bool
	}{
		{
			name:         "found",
			inputURL:     "file://./testdata",
			inputEnv:     "dev",
			inputService: "test-svc",
			expected: Config{
				TraceSampleRate: floatp(0.5),
			},
			wantErr: false,
		},
		{
			name:         "found, override env",
			inputURL:     "file://./testdata",
			inputEnv:     "dev",
			inputService: "test-svc",
			expected: Config{
				TraceSampleRate: floatp(0.5),
			},
			wantErr: false,
		},
		{
			name:         "file not found",
			inputURL:     "file://./testdata",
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
			inputURL:     "file://./testdata",
			inputEnv:     "",
			inputService: "",
			expected:     Config{},
			wantErr:      true,
		},
		{
			name:         "invalid config file",
			inputURL:     "file://./testdata",
			inputEnv:     "dev",
			inputService: "invalid",
			expected:     Config{},
			wantErr:      true,
		},
		{
			name:         "invalid env",
			inputURL:     "file://./testdata",
			inputEnv:     "i\nvalid",
			inputService: "test-svc",
			expected:     Config{},
			wantErr:      true,
		},
		{
			name:         "invalid service",
			inputURL:     "file://./testdata",
			inputEnv:     "dev",
			inputService: "i\nvalid",
			expected:     Config{},
			wantErr:      true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bcr := BucketConfigReader{Url: tt.inputURL}
			actualConfig, err := bcr.GetConfig(context.TODO(), tt.inputEnv, tt.inputService)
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

//
//func TestDownloadFromBucket(t *testing.T) {
//	_, ok := os.LookupEnv("INTEGRATION")
//	if !ok {
//		fmt.Println("--- SKIP: to enable integration test, set the INTEGRATION environment variable")
//		os.Exit(0)
//	}
//	tests := []struct {
//		name         string
//		inputURL     string
//		inputEnv     string
//		inputService string
//		expected     Config
//		wantErr      bool
//	}{
//		{
//			name:         "found",
//			inputURL:     "file://./testdata",
//			inputEnv:     "dev",
//			inputService: "test-svc",
//			expected: Config{
//				TraceSampleRate: floatp(0.5),
//			},
//			wantErr: false,
//		},
//		{
//			name:         "found, override env",
//			inputURL:     "file://./testdata",
//			inputEnv:     "dev",
//			inputService: "test-svc",
//			expected: Config{
//				TraceSampleRate: floatp(0.5),
//			},
//			wantErr: false,
//		},
//		{
//			name:         "file not found",
//			inputURL:     "file://./testdata",
//			inputEnv:     "not-found",
//			inputService: "not-found",
//			expected:     Config{},
//			wantErr:      true,
//		},
//		{
//			name:         "empty url",
//			inputURL:     "",
//			inputEnv:     "dev",
//			inputService: "test-svc",
//			expected:     Config{},
//			wantErr:      true,
//		},
//		{
//			name:         "empty env and service",
//			inputURL:     "file://./testdata",
//			inputEnv:     "",
//			inputService: "",
//			expected:     Config{},
//			wantErr:      true,
//		},
//		{
//			name:         "invalid config file",
//			inputURL:     "file://./testdata",
//			inputEnv:     "dev",
//			inputService: "invalid",
//			expected:     Config{},
//			wantErr:      true,
//		},
//		{
//			name:         "invalid env",
//			inputURL:     "file://./testdata",
//			inputEnv:     "i\nvalid",
//			inputService: "test-svc",
//			expected:     Config{},
//			wantErr:      true,
//		},
//		{
//			name:         "invalid service",
//			inputURL:     "file://./testdata",
//			inputEnv:     "dev",
//			inputService: "i\nvalid",
//			expected:     Config{},
//			wantErr:      true,
//		},
//	}
//	for _, tt := range tests {
//		t.Run(tt.name, func(t *testing.T) {
//			bcr := BucketConfigReader{Url: tt.inputURL}
//			actualConfig, err := bcr.GetConfig(context.TODO(), tt.inputEnv, tt.inputService)
//			if (err != nil) != tt.wantErr {
//				t.Errorf("BucketConfigReader.GetConfig() error = %v, wantErr %v", err, tt.wantErr)
//				return
//			}
//			less := func(a, b string) bool { return a < b }
//			if diff := cmp.Diff(actualConfig, tt.expected, cmpopts.SortSlices(less)); diff != "" {
//				t.Error(diff)
//			}
//		})
//	}
//	bcr := BucketConfigReader{Url: tt.inputURL}
//	actualConfig, err := bcr.GetConfig(context.TODO(), tt.inputEnv, tt.inputService)
//	if (err != nil) != tt.wantErr {
//		t.Errorf("BucketConfigReader.GetConfig() error = %v, wantErr %v", err, tt.wantErr)
//		return
//	}
//	less := func(a, b string) bool { return a < b }
//	if diff := cmp.Diff(actualConfig, tt.expected, cmpopts.SortSlices(less)); diff != "" {
//		t.Error(diff)
//	}
//}

func TestUploadLocalTestConfigs(t *testing.T) {
	time.After(5 * time.Second)
	ctx := context.Background()
	endpoint := ":9000"

	// Initialize minio client object.
	minioClient, err := minio.New(endpoint, &minio.Options{})
	if err != nil {
		log.Fatalln(err)
	}

	// Make a new bucket called mymusic.
	bucketName := "preload"
	//location := "us-east-1"

	err = minioClient.MakeBucket(ctx, bucketName, minio.MakeBucketOptions{})
	if err != nil {
		// Check to see if we already own this bucket (which happens if you run this twice)
		exists, errBucketExists := minioClient.BucketExists(ctx, bucketName)
		if errBucketExists == nil && exists {
			log.Printf("We already own %s\n", bucketName)
		} else {
			log.Fatalln(err)
		}
	} else {
		log.Printf("Successfully created %s\n", bucketName)
	}

	// Upload the zip file
	objectName := "test-svc.yaml"
	filePath := "../testdata/dev/test-svc.yaml"
	contentType := "text/yaml"

	// Upload the zip file with FPutObject
	info, err := minioClient.FPutObject(ctx, bucketName, objectName, filePath, minio.PutObjectOptions{ContentType: contentType})
	if err != nil {
		log.Fatalln(err)
	}

	fmt.Println("Successfully uploaded object: ", info)

}
