package storage

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type B2Provider struct {
	client *s3.Client
}

func NewB2Provider(keyID, appKey, endpoint string) *B2Provider {
	parts := strings.Split(endpoint, ".")
	region := "us-east-005" // fallback default
	if len(parts) >= 2 {
		region = parts[1]
	}

	creds := credentials.NewStaticCredentialsProvider(keyID, appKey, "")

	cfg, _ := config.LoadDefaultConfig(context.TODO(),
		config.WithCredentialsProvider(creds),
		config.WithRegion(region),
	)

	s3Client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(endpoint)
	})

	return &B2Provider{client: s3Client}
}

func (b *B2Provider) Upload(ctx context.Context, bucket, remotePath, localPath string) (err error) {
	file, err := os.Open(localPath)
	if err != nil {
		return err
	}

	defer func() {
		closeErr := file.Close()
		if err == nil {
			err = closeErr
		}
	}()

	_, err = b.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(remotePath),
		Body:   file,
	})

	return err
}

func (b *B2Provider) Delete(ctx context.Context, bucket, remotePath string) error {
	_, err := b.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(remotePath),
	})
	return err
}

func (b *B2Provider) List(ctx context.Context, bucket, prefix string) ([]string, error) {
	output, err := b.client.ListObjectsV2(
		ctx, &s3.ListObjectsV2Input{
			Bucket: aws.String(bucket),
			Prefix: aws.String(prefix),
		})
	if err != nil {
		return nil, err
	}

	var filenames []string
	for _, object := range output.Contents {
		filenames = append(filenames, *object.Key)
	}
	return filenames, nil
}

func (b *B2Provider) Download(ctx context.Context, bucket, remotePath, localPath string) (err error) {
	output, err := b.client.GetObject(
		ctx, &s3.GetObjectInput{
			Bucket: aws.String(bucket),
			Key:    aws.String(remotePath),
		})
	if err != nil {
		return err
	}

	defer func() {
		closeErr := output.Body.Close()
		if err == nil {
			err = closeErr
		}
	}()

	destPath := localPath
	fi, statErr := os.Stat(localPath)
	if (statErr == nil && fi.IsDir()) || strings.HasSuffix(localPath, "/") || localPath == "." {
		fileName := filepath.Base(remotePath)
		destPath = filepath.Join(localPath, fileName)
	}

	if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
		return err
	}

	f, err := os.Create(destPath)
	if err != nil {
		return err
	}

	defer func() {
		closeErr := f.Close()
		if err == nil {
			err = closeErr
		}
	}()

	_, err = io.Copy(f, output.Body)
	return err
}
