package storage

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type S3 struct {
	client        *minio.Client
	presignClient *minio.Client
	bucket        string
}

func NewS3(endpoint, publicEndpoint, bucket, accessKey, secretKey, region string, secure bool) (*S3, error) {
	makeClient := func(host string) (*minio.Client, error) {
		return minio.New(host, &minio.Options{Creds: credentials.NewStaticV4(accessKey, secretKey, ""), Secure: secure, Region: region})
	}
	client, err := makeClient(endpoint)
	if err != nil {
		return nil, fmt.Errorf("configure S3-compatible storage: %w", err)
	}
	presignClient := client
	if publicEndpoint != "" && publicEndpoint != endpoint {
		presignClient, err = makeClient(publicEndpoint)
		if err != nil {
			return nil, fmt.Errorf("configure public S3 presigning endpoint: %w", err)
		}
	}
	return &S3{client: client, presignClient: presignClient, bucket: bucket}, nil
}

func (s *S3) BucketReady(ctx context.Context) error {
	exists, err := s.client.BucketExists(ctx, s.bucket)
	if err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("configured asset bucket does not exist")
	}
	return nil
}

func (s *S3) PresignPost(ctx context.Context, key, contentType string, ttl time.Duration, maxSize int64) (*url.URL, map[string]string, error) {
	policy := minio.NewPostPolicy()
	if err := policy.SetBucket(s.bucket); err != nil {
		return nil, nil, err
	}
	if err := policy.SetKey(key); err != nil {
		return nil, nil, err
	}
	if err := policy.SetExpires(time.Now().UTC().Add(ttl)); err != nil {
		return nil, nil, err
	}
	if err := policy.SetContentType(contentType); err != nil {
		return nil, nil, err
	}
	if err := policy.SetContentDisposition("attachment"); err != nil {
		return nil, nil, err
	}
	if err := policy.SetContentLengthRange(1, maxSize); err != nil {
		return nil, nil, err
	}
	return s.presignClient.PresignedPostPolicy(ctx, policy)
}
func (s *S3) PresignGet(ctx context.Context, key string, ttl time.Duration) (*url.URL, error) {
	return s.presignClient.PresignedGetObject(ctx, s.bucket, key, ttl, url.Values{"response-content-disposition": []string{"attachment"}})
}
func (s *S3) CopyVerified(ctx context.Context, sourceKey, destinationKey, etag string) error {
	if etag == "" {
		return fmt.Errorf("source object ETag is required for conditional copy")
	}
	_, err := s.client.CopyObject(ctx,
		minio.CopyDestOptions{Bucket: s.bucket, Object: destinationKey},
		minio.CopySrcOptions{Bucket: s.bucket, Object: sourceKey, MatchETag: etag},
	)
	return err
}

func (s *S3) Stat(ctx context.Context, key string) (minio.ObjectInfo, error) {
	return s.client.StatObject(ctx, s.bucket, key, minio.StatObjectOptions{})
}
func (s *S3) Read(ctx context.Context, key string, limit int64) ([]byte, error) {
	object, err := s.client.GetObject(ctx, s.bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, err
	}
	defer object.Close()
	data, err := io.ReadAll(io.LimitReader(object, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("asset exceeds configured size limit")
	}
	return data, nil
}
func (s *S3) Remove(ctx context.Context, key string) error {
	return s.client.RemoveObject(ctx, s.bucket, key, minio.RemoveObjectOptions{})
}
