package storage

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/url"
	"strings"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// S3Options configures any S3 compatible object storage.
type S3Options struct {
	// Endpoint is a host or http(s) URL, empty for AWS.
	Endpoint string
	Region   string
	Bucket   string
	// Prefix is put in front of every object name, e.g. "linkshelf/".
	Prefix string
	// Without keys the environment and the instance's IAM role are used.
	AccessKeyId     string
	SecretAccessKey string
	UsePathStyle    bool
}

type s3 struct {
	client *minio.Client
	bucket string
	prefix string
}

// NewS3 does not contact the server, a wrong setting shows up on the first upload.
func NewS3(options S3Options) (Storage, error) {
	bucket := strings.TrimSpace(options.Bucket)
	if bucket == "" {
		return nil, fmt.Errorf("storage.s3.bucket must be set when storage.type is s3")
	}

	endpoint, secure := "s3.amazonaws.com", true
	if raw := strings.TrimSpace(options.Endpoint); raw != "" {
		if !strings.Contains(raw, "://") {
			raw = "https://" + raw
		}
		parsed, err := url.Parse(raw)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || strings.Trim(parsed.Path, "/") != "" {
			return nil, fmt.Errorf("storage.s3.endpoint must be a host or an http(s) URL without a path, got %q", options.Endpoint)
		}
		endpoint, secure = parsed.Host, parsed.Scheme == "https"
	}

	var creds *credentials.Credentials
	if options.AccessKeyId != "" {
		creds = credentials.NewStaticV4(options.AccessKeyId, options.SecretAccessKey, "")
	} else {
		creds = credentials.NewChainCredentials([]credentials.Provider{
			&credentials.EnvAWS{}, &credentials.IAM{},
		})
	}

	lookup := minio.BucketLookupAuto
	if options.UsePathStyle {
		lookup = minio.BucketLookupPath
	}

	client, err := minio.New(endpoint, &minio.Options{
		Creds:        creds,
		Secure:       secure,
		Region:       strings.TrimSpace(options.Region),
		BucketLookup: lookup,
	})
	if err != nil {
		return nil, fmt.Errorf("create s3 client: %w", err)
	}

	return &s3{client: client, bucket: bucket, prefix: options.Prefix}, nil
}

func (s *s3) Put(ctx context.Context, key, contentType string, data []byte) error {
	if err := validKey(key); err != nil {
		return err
	}
	_, err := s.client.PutObject(ctx, s.bucket, s.prefix+key, bytes.NewReader(data), int64(len(data)),
		minio.PutObjectOptions{ContentType: contentType})
	return err
}

func (s *s3) Get(ctx context.Context, key string) ([]byte, error) {
	if err := validKey(key); err != nil {
		return nil, err
	}
	object, err := s.client.GetObject(ctx, s.bucket, s.prefix+key, minio.GetObjectOptions{})
	if err != nil {
		return nil, err
	}
	defer func() { _ = object.Close() }()

	data, err := io.ReadAll(object)
	if minio.ToErrorResponse(err).Code == "NoSuchKey" {
		return nil, ErrNotExist
	}
	return data, err
}

func (s *s3) Delete(ctx context.Context, key string) error {
	if err := validKey(key); err != nil {
		return err
	}
	return s.client.RemoveObject(ctx, s.bucket, s.prefix+key, minio.RemoveObjectOptions{})
}
