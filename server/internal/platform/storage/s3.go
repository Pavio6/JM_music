// Package storage keeps S3 configuration and private object access out of business code.
package storage

import (
	"bytes"
	"context"
	"errors"
	"io"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// Bucket signs browser requests separately from server-side storage operations.
type Bucket struct {
	name   string
	client *s3.Client
	signer *s3.PresignClient
}

// New uses path addressing so local clients do not need wildcard DNS.
func New(name, region, endpoint, public, key, secret string) *Bucket {
	opts := s3.Options{Region: region, BaseEndpoint: &endpoint, UsePathStyle: true, Credentials: credentials.NewStaticCredentialsProvider(key, secret, ""), RequestChecksumCalculation: aws.RequestChecksumCalculationWhenRequired}
	client := s3.New(opts)
	opts.BaseEndpoint = &public
	return &Bucket{name, client, s3.NewPresignClient(s3.New(opts))}
}

// Ensure creates a private bucket only when it is absent.
func (b *Bucket) Ensure(ctx context.Context) error {
	if _, err := b.client.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: &b.name}); err == nil {
		return nil
	}
	_, err := b.client.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: &b.name})
	return err
}

// UploadURL signs the exact byte count for a short-lived staging upload.
func (b *Bucket) UploadURL(ctx context.Context, key string, size int64) (string, error) {
	r, e := b.signer.PresignPutObject(ctx, &s3.PutObjectInput{Bucket: &b.name, Key: &key, ContentLength: &size}, s3.WithPresignExpires(5*time.Minute))
	if e != nil {
		return "", e
	}
	return r.URL, nil
}

// URL grants time-limited access without exposing storage credentials.
func (b *Bucket) URL(ctx context.Context, key string) (string, error) {
	r, e := b.signer.PresignGetObject(ctx, &s3.GetObjectInput{Bucket: &b.name, Key: &key}, s3.WithPresignExpires(15*time.Minute))
	if e != nil {
		return "", e
	}
	return r.URL, nil
}

// Download signs the attachment header so a browser cannot change the disposition.
func (b *Bucket) Download(ctx context.Context, key, mime string) (string, error) {
	name := "track.mp3"
	if mime == "audio/wav" {
		name = "track.wav"
	}
	r, e := b.signer.PresignGetObject(ctx, &s3.GetObjectInput{Bucket: &b.name, Key: &key, ResponseContentDisposition: aws.String("attachment; filename=" + name)}, s3.WithPresignExpires(time.Minute))
	if e != nil {
		return "", e
	}
	return r.URL, nil
}

// Read limits memory even if the upload differs from the declared length.
func (b *Bucket) Read(ctx context.Context, key string, size int64) ([]byte, error) {
	r, e := b.client.GetObject(ctx, &s3.GetObjectInput{Bucket: &b.name, Key: &key})
	if e != nil {
		return nil, e
	}
	defer r.Body.Close()
	data, e := io.ReadAll(io.LimitReader(r.Body, size+1))
	if e != nil {
		return nil, e
	}
	if int64(len(data)) != size {
		return nil, errors.New("invalid object size")
	}
	return data, nil
}

// Delete is idempotent so an interrupted cleanup can be retried.
func (b *Bucket) Delete(ctx context.Context, key string) error {
	_, err := b.client.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: &b.name, Key: &key})
	return err
}

// Put writes a verified asset to a new immutable key.
func (b *Bucket) Put(ctx context.Context, key, mime string, data []byte) error {
	_, e := b.client.PutObject(ctx, &s3.PutObjectInput{Bucket: &b.name, Key: &key, ContentType: &mime, Body: bytes.NewReader(data)})
	return e
}
