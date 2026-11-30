package storage

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go"
	smithyhttp "github.com/aws/smithy-go/transport/http"
)

// R2Config is the Cloudflare R2 configuration.
type R2Config struct {
	AccountID       string
	AccessKeyID     string
	SecretAccessKey string
	Bucket          string
	// Endpoint overrides the account endpoint (useful for tests or an
	// S3-compatible provider). Defaults to the R2 account endpoint.
	Endpoint string
	// PublicBaseURL is the custom asset domain, e.g. https://assets.bolapp.ng.
	PublicBaseURL string
	// PresignTTL caps the lifetime of presigned URLs.
	PresignTTL time.Duration
}

// R2 stores objects in a Cloudflare R2 bucket using the S3-compatible API.
type R2 struct {
	client     *s3.Client
	presigner  *s3.PresignClient
	bucket     string
	publicBase string
	ttl        time.Duration
}

func NewR2(ctx context.Context, cfg R2Config) (*R2, error) {
	account := strings.TrimSpace(cfg.AccountID)
	accessKey := strings.TrimSpace(cfg.AccessKeyID)
	secretKey := strings.TrimSpace(cfg.SecretAccessKey)
	bucket := strings.TrimSpace(cfg.Bucket)
	if account == "" || accessKey == "" || secretKey == "" || bucket == "" {
		return nil, ErrDisabled
	}
	endpoint := strings.TrimRight(strings.TrimSpace(cfg.Endpoint), "/")
	if endpoint == "" {
		endpoint = "https://" + account + ".r2.cloudflarestorage.com"
	}
	ttl := cfg.PresignTTL
	if ttl <= 0 {
		ttl = 15 * time.Minute
	}
	if ttl > time.Hour {
		ttl = time.Hour
	}

	awsConfig := aws.Config{
		Region:      "auto",
		Credentials: credentials.NewStaticCredentialsProvider(accessKey, secretKey, ""),
		HTTPClient:  &http.Client{Timeout: 30 * time.Second},
	}
	client := s3.NewFromConfig(awsConfig, func(options *s3.Options) {
		options.BaseEndpoint = aws.String(endpoint)
		options.UsePathStyle = true
		// Presigned browser PUTs cannot compute AWS checksum headers, so only
		// require checksums when an operation truly needs one.
		options.RequestChecksumCalculation = aws.RequestChecksumCalculationWhenRequired
		options.ResponseChecksumValidation = aws.ResponseChecksumValidationWhenRequired
	})
	_ = ctx

	return &R2{
		client:     client,
		presigner:  s3.NewPresignClient(client),
		bucket:     bucket,
		publicBase: strings.TrimRight(strings.TrimSpace(cfg.PublicBaseURL), "/"),
		ttl:        ttl,
	}, nil
}

func (r *R2) Enabled() bool { return r != nil }

func (r *R2) PublicBase() string {
	if r == nil {
		return ""
	}
	return r.publicBase
}

func (r *R2) PublicURL(key string) string {
	key = strings.TrimLeft(strings.TrimSpace(key), "/")
	if r == nil || r.publicBase == "" || key == "" {
		return ""
	}
	return r.publicBase + "/" + key
}

func (r *R2) PresignPut(ctx context.Context, key, contentType string, ttl time.Duration) (string, http.Header, error) {
	if r == nil {
		return "", nil, ErrDisabled
	}
	contentType = NormalizeContentType(contentType)
	presigned, err := r.presigner.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(r.bucket),
		Key:         aws.String(key),
		ContentType: aws.String(contentType),
	}, s3.WithPresignExpires(r.expiry(ttl)))
	if err != nil {
		return "", nil, fmt.Errorf("r2: presign upload: %w", err)
	}
	headers := make(http.Header)
	headers.Set("Content-Type", contentType)
	return presigned.URL, headers, nil
}

func (r *R2) PresignGet(ctx context.Context, key, downloadName string, ttl time.Duration) (string, error) {
	if r == nil {
		return "", ErrDisabled
	}
	input := &s3.GetObjectInput{
		Bucket: aws.String(r.bucket),
		Key:    aws.String(key),
	}
	if downloadName != "" {
		input.ResponseContentDisposition = aws.String(
			fmt.Sprintf("attachment; filename=\"%s\"", SafeFilename(downloadName, "")))
	}
	presigned, err := r.presigner.PresignGetObject(ctx, input, s3.WithPresignExpires(r.expiry(ttl)))
	if err != nil {
		return "", fmt.Errorf("r2: presign download: %w", err)
	}
	return presigned.URL, nil
}

func (r *R2) Put(ctx context.Context, opts PutOptions) error {
	if r == nil {
		return ErrDisabled
	}
	input := &s3.PutObjectInput{
		Bucket:      aws.String(r.bucket),
		Key:         aws.String(opts.Key),
		Body:        opts.Body,
		ContentType: aws.String(NormalizeContentType(opts.ContentType)),
	}
	if opts.Size > 0 {
		input.ContentLength = aws.Int64(opts.Size)
	}
	if _, err := r.client.PutObject(ctx, input); err != nil {
		return fmt.Errorf("r2: upload object: %w", err)
	}
	return nil
}

func (r *R2) Head(ctx context.Context, key string) (ObjectInfo, error) {
	if r == nil {
		return ObjectInfo{}, ErrDisabled
	}
	output, err := r.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(r.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		if isNotFound(err) {
			return ObjectInfo{}, ErrMissingObject
		}
		return ObjectInfo{}, fmt.Errorf("r2: head object: %w", err)
	}
	return ObjectInfo{
		Size:        aws.ToInt64(output.ContentLength),
		ContentType: NormalizeContentType(aws.ToString(output.ContentType)),
	}, nil
}

func (r *R2) Delete(ctx context.Context, key string) error {
	if r == nil {
		return ErrDisabled
	}
	if _, err := r.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(r.bucket),
		Key:    aws.String(key),
	}); err != nil {
		return fmt.Errorf("r2: delete object: %w", err)
	}
	return nil
}

func (r *R2) expiry(ttl time.Duration) time.Duration {
	if ttl > 0 && ttl < r.ttl {
		return ttl
	}
	return r.ttl
}

func isNotFound(err error) bool {
	var apiErr smithy.APIError
	if errors.As(err, &apiErr) {
		code := apiErr.ErrorCode()
		if code == "NotFound" || code == "NoSuchKey" || code == "404" {
			return true
		}
	}
	var responseErr *smithyhttp.ResponseError
	return errors.As(err, &responseErr) && responseErr.HTTPStatusCode() == http.StatusNotFound
}

var _ Store = (*R2)(nil)
