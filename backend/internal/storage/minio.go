package storage

import (
	"context"
	"io"

	"documind-ai/backend/internal/config"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type Store struct {
	Client *minio.Client
	Bucket string
}

func New(ctx context.Context, cfg config.MinIOConfig) (*Store, error) {
	client, err := minio.New(cfg.Endpoint, &minio.Options{Creds: credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""), Secure: cfg.UseSSL})
	if err != nil {
		return nil, err
	}
	exists, err := client.BucketExists(ctx, cfg.Bucket)
	if err == nil && !exists {
		err = client.MakeBucket(ctx, cfg.Bucket, minio.MakeBucketOptions{})
	}
	if err != nil {
		return nil, err
	}
	return &Store{Client: client, Bucket: cfg.Bucket}, nil
}

func (s Store) Put(ctx context.Context, path, contentType string, reader io.Reader, size int64) error {
	_, err := s.Client.PutObject(ctx, s.Bucket, path, reader, size, minio.PutObjectOptions{ContentType: contentType})
	return err
}

func (s Store) Remove(ctx context.Context, path string) error {
	return s.Client.RemoveObject(ctx, s.Bucket, path, minio.RemoveObjectOptions{})
}
