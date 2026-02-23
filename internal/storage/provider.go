// Package storage is where the different storage logic implementation
package storage

import "context"

type Provider interface {
	Upload(ctx context.Context, bucket, remotePath, localPath string) error
	Download(ctx context.Context, bucket, remotePath, localPath string) error
	Delete(ctx context.Context, bucket, remotePrefix string, dryRun bool) ([]string, error)
	List(ctx context.Context, bucket, prefix string) ([]string, error)
}
