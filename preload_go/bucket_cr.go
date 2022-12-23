package preload_go

import (
	"context"
	"fmt"
	"net/url"

	"gocloud.dev/blob"
	_ "gocloud.dev/blob/azureblob"
	_ "gocloud.dev/blob/gcsblob"
	_ "gocloud.dev/blob/s3blob"
)

// BucketConfigReader implements the ConfigReader interface.
// It retrieves configuration from a blob store bucket.
// BucketConfigReader reads the blob store URL from the DD_CONFIG_BUCKET_URL env variable.
// The supported blob storage solutions are AWS S3, GCP GCS and Azure Blob
//
// AWS S3:
//
//	DD_CONFIG_BUCKET_URL should be set with the s3:// prefix: DD_CONFIG_BUCKET_URL="s3://<bucket name>?region=<region>"
//	If you have authenticated with the AWS CLI, it will use those credentials.
//	See https://docs.aws.amazon.com/sdk-for-go/api/aws/session/ to configure credentials via environment variables
//
// GCP GCS:
//
//	DD_CONFIG_BUCKET_URL should be set with the gs:// prefix: DD_CONFIG_BUCKET_URL="gs://<bucket name>"
//	It uses Application Default Credentials, if you have authenticated via gcloud auth application-default login, it will use those credentials
//	See https://cloud.google.com/docs/authentication#service-accounts to configure credentials via environment variables
//
// Azure Blob:
//
//	DD_CONFIG_BUCKET_URL should be set with the azblob:// prefix and should point to a storage container name: DD_CONFIG_BUCKET_URL="azblob://<container-name>"
//	It uses the credentials found in AZURE_STORAGE_ACCOUNT (i.e bucket name) plus at least one of AZURE_STORAGE_KEY and AZURE_STORAGE_SAS_TOKEN
type BucketConfigReader struct {
	Url string
}

// GetConfig pulls the configuration for a service from a bucket and applies it to the corresponding Process.
func (bcr BucketConfigReader) GetConfig(ctx context.Context, props ConfigProps) (Config, error) {
	filePath, err := url.JoinPath(props.Env, props.Service+".yaml") // TODO: we're not sure yet whether the file format will be Yaml
	if err != nil {
		return Config{}, fmt.Errorf("cannot build file path: %w", err)
	}
	configFile, err := downloadFromBucket(ctx, bcr.Url, filePath)
	if err != nil {
		return Config{}, fmt.Errorf("cannot download file: %w", err)
	}
	return configFile.ToConfig()
}

// downloadFromBucket downloads a config file from the blob store bucket
func downloadFromBucket(ctx context.Context, url, filePath string) (ConfigFile, error) {
	bucket, err := blob.OpenBucket(ctx, url)
	if err != nil {
		return ConfigFile{}, err
	}
	defer bucket.Close()
	content, err := bucket.ReadAll(ctx, filePath)
	if err != nil {
		return ConfigFile{}, err
	}
	attr, err := bucket.Attributes(ctx, filePath)
	if err != nil {
		return ConfigFile{}, err
	}
	return ConfigFile{
		Content:    content,
		LastUpdate: attr.ModTime,
	}, nil
}
