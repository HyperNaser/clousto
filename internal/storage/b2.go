package storage

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

type B2Provider struct {
	client                *s3.Client
	transferManagerClient *transfermanager.Client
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

	transferManagerClient := transfermanager.New(s3Client)

	return &B2Provider{client: s3Client, transferManagerClient: transferManagerClient}
}

type uploadLogger struct{}

func (l *uploadLogger) UpdateRequest(input *transfermanager.UploadObjectInput) {
	if input.Key != nil {
		fmt.Printf("  -> Uploading: %s\n", *input.Key)
	}
}

func (b *B2Provider) UploadDir(ctx context.Context, bucket, remotePrefix, localDir string) (*transfermanager.UploadDirectoryOutput, error) {
	input := &transfermanager.UploadDirectoryInput{
		Bucket:    aws.String(bucket),
		Recursive: aws.Bool(true),
		Source:    aws.String(localDir),
		KeyPrefix: aws.String(remotePrefix),
		Callback:  &uploadLogger{},
	}

	output, err := b.transferManagerClient.UploadDirectory(ctx, input)

	return output, err
}

func (b *B2Provider) UploadFile(ctx context.Context, bucket, remotePath, localPath string) (err error) {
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

	_, err = b.transferManagerClient.UploadObject(ctx, &transfermanager.UploadObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(remotePath),
		Body:   file,
	})

	return err
}

func (b *B2Provider) Delete(ctx context.Context, bucket, remotePrefix string, dryRun bool) ([]string, error) {
	if dryRun {
		return b.List(ctx, bucket, remotePrefix)
	}

	var deletedFiles []string

	listReq := &s3.ListObjectsV2Input{
		Bucket: aws.String(bucket),
		Prefix: aws.String(remotePrefix),
	}

	paginator := s3.NewListObjectsV2Paginator(b.client, listReq)

	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to list objects: %w", err)
		}

		if len(page.Contents) == 0 {
			continue
		}

		var objectIds []types.ObjectIdentifier
		for _, obj := range page.Contents {
			objectIds = append(objectIds, types.ObjectIdentifier{
				Key: obj.Key,
			})
		}

		output, err := b.client.DeleteObjects(ctx, &s3.DeleteObjectsInput{
			Bucket: aws.String(bucket),
			Delete: &types.Delete{
				Objects: objectIds,
				Quiet:   aws.Bool(false),
			},
		})
		if err != nil {
			return deletedFiles, fmt.Errorf("failed to delete batch: %w", err)
		}

		for _, d := range output.Deleted {
			deletedFiles = append(deletedFiles, *d.Key)
		}

		if len(output.Errors) > 0 {
			for _, e := range output.Errors {
				fmt.Printf("failed to delete %s: %s\n", *e.Key, *e.Message)
			}
		}
	}

	return deletedFiles, nil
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

func (b *B2Provider) DownloadFile(ctx context.Context, bucket, remotePath, localPath string) (err error) {
	destPath := localPath
	fi, statErr := os.Stat(localPath)
	if (statErr == nil && fi.IsDir()) || strings.HasSuffix(localPath, "/") || localPath == "." {
		fileName := filepath.Base(remotePath)
		destPath = filepath.Join(localPath, fileName)
	}

	if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
		return err
	}

	file, err := os.Create(destPath)
	if err != nil {
		return err
	}

	defer func() {
		closeErr := file.Close()
		if err == nil {
			err = closeErr
		}
	}()

	_, err = b.transferManagerClient.DownloadObject(
		ctx, &transfermanager.DownloadObjectInput{
			Bucket:   aws.String(bucket),
			Key:      aws.String(remotePath),
			WriterAt: file,
		})

	return err
}

// func (b *B2Provider) DownloadDir(ctx context.Context, bucket, remotePath, localPath string) (err error) {
// 	_, err = b.transferManagerClient.DownloadDirectory(
// 		ctx, &transfermanager.DownloadDirectoryInput{
// 			Bucket:   aws.String(bucket),
// 			Destination: aws.String(localPath),
// 			KeyPrefix: aws.String(remotePath),
// 		})
// 	return err
// }
