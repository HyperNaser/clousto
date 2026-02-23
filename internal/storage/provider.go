// Package storage is where the different storage logic implementation
package storage

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager"
)

type Provider interface {
	UploadFile(ctx context.Context, bucket, remotePath, localPath string) error
	UploadDir(ctx context.Context, bucket, remotePrefix, localDir string) (*transfermanager.UploadDirectoryOutput, error)
	DownloadFile(ctx context.Context, bucket, remotePath, localPath string) error
	Delete(ctx context.Context, bucket, remotePrefix string, dryRun bool) ([]string, error)
	List(ctx context.Context, bucket, prefix string) ([]string, error)
}
