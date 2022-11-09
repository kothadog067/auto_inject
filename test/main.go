package main

import (
	"context"
	"fmt"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
)

import "gocloud.dev/blob/s3blob"
import _ "gocloud.dev/blob/fileblob"

func main() {
	sess, err := session.NewSession(&aws.Config{
		Credentials:      credentials.NewEnvCredentials(),
		Endpoint:         aws.String("http://localhost:9000/"),
		DisableSSL:       aws.Bool(true),
		S3ForcePathStyle: aws.Bool(true),
		Region:           aws.String("us-east-1"),
	})
	ctx := context.Background()
	//http://localhost:9000/preload/dev/test-svc.yaml
	//bucket, err := blob.OpenBucket(ctx, "minio://preload?endpoint=localhost:9000&disableSSL=true&s3ForcePathStyle=true")
	bucket, err := s3blob.OpenBucket(ctx, sess, "preload", nil)
	if err != nil {
		panic(err)
	}
	defer bucket.Close()
	content, err := bucket.ReadAll(ctx, "dev/test-svc.yaml")
	if err != nil {
		panic(err)
	}

	fmt.Println(string(content))

}
