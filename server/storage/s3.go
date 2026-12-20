package storage

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"

	"github.com/bigint/rag.computer/server/config"
)

const deleteBatch = 1000

type remote struct {
	client *s3.Client
	bucket string
	prefix string
}

func newS3(ctx context.Context, settings config.S3) (*remote, error) {
	region := settings.Region
	if region == "" {
		region = "us-east-1"
	}
	options := []func(*awsconfig.LoadOptions) error{awsconfig.WithRegion(region)}
	if settings.AccessKeyID != "" && settings.SecretAccessKey != "" {
		options = append(options, awsconfig.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(settings.AccessKeyID, settings.SecretAccessKey, "")))
	}
	loaded, err := awsconfig.LoadDefaultConfig(ctx, options...)
	if err != nil {
		return nil, fmt.Errorf("S3 staging storage couldn't be configured: %w", err)
	}
	client := s3.NewFromConfig(loaded, func(o *s3.Options) {
		if settings.Endpoint != "" {
			o.BaseEndpoint = aws.String(settings.Endpoint)
		}
		o.UsePathStyle = settings.ForcePathStyle
		o.RequestChecksumCalculation = aws.RequestChecksumCalculationWhenRequired
		o.ResponseChecksumValidation = aws.ResponseChecksumValidationWhenRequired
	})
	return &remote{client: client, bucket: settings.Bucket, prefix: strings.Trim(settings.Prefix, "/")}, nil
}

func (s *remote) objectKey(key string) string {
	if s.prefix == "" {
		return key
	}
	return s.prefix + "/" + key
}

func (s *remote) put(ctx context.Context, key string, r io.Reader) (int64, []byte, error) {
	spool, err := os.CreateTemp("", "bigrag-upload-*")
	if err != nil {
		return 0, nil, err
	}
	defer func() {
		spool.Close()
		os.Remove(spool.Name())
	}()
	hash := sha256.New()
	written, err := io.Copy(io.MultiWriter(spool, hash), contextReader{ctx: ctx, r: r})
	if err != nil {
		return 0, nil, err
	}
	if _, err := spool.Seek(0, io.SeekStart); err != nil {
		return 0, nil, err
	}
	_, err = s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(s.bucket),
		Key:           aws.String(s.objectKey(key)),
		Body:          spool,
		ContentLength: aws.Int64(written),
	})
	if err != nil {
		return 0, nil, err
	}
	return written, hash.Sum(nil), nil
}

func (s *remote) open(ctx context.Context, key string) (io.ReadCloser, error) {
	output, err := s.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(s.objectKey(key)),
	})
	if isMissing(err) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return output.Body, nil
}

func (s *remote) delete(ctx context.Context, key string) error {
	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(s.objectKey(key)),
	})
	if isMissing(err) {
		return nil
	}
	return err
}

func (s *remote) deletePrefix(ctx context.Context, prefix string) error {
	var batch []types.ObjectIdentifier
	flush := func() error {
		if len(batch) == 0 {
			return nil
		}
		_, err := s.client.DeleteObjects(ctx, &s3.DeleteObjectsInput{
			Bucket: aws.String(s.bucket),
			Delete: &types.Delete{Objects: batch, Quiet: aws.Bool(true)},
		})
		batch = batch[:0]
		return err
	}
	err := s.listRaw(ctx, s.objectKey(prefix), func(item types.Object) error {
		batch = append(batch, types.ObjectIdentifier{Key: item.Key})
		if len(batch) >= deleteBatch {
			return flush()
		}
		return nil
	})
	if err != nil {
		return err
	}
	return flush()
}

func (s *remote) exists(ctx context.Context, key string) (bool, error) {
	_, err := s.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(s.objectKey(key)),
	})
	if isMissing(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func (s *remote) localPath(ctx context.Context, key string) (string, func(), error) {
	body, err := s.open(ctx, key)
	if err != nil {
		return "", func() {}, err
	}
	defer body.Close()
	file, err := os.CreateTemp("", "bigrag-staged-*"+path.Ext(key))
	if err != nil {
		return "", func() {}, err
	}
	cleanup := func() { os.Remove(file.Name()) }
	_, err = io.Copy(file, contextReader{ctx: ctx, r: body})
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		cleanup()
		return "", func() {}, err
	}
	return file.Name(), cleanup, nil
}

func (s *remote) list(ctx context.Context, visit func(object) error) error {
	listPrefix := ""
	if s.prefix != "" {
		listPrefix = s.prefix + "/"
	}
	return s.listRaw(ctx, listPrefix, func(item types.Object) error {
		key := strings.TrimPrefix(aws.ToString(item.Key), listPrefix)
		if _, err := cleanKey(key); err != nil {
			return nil
		}
		return visit(object{key: key, modified: aws.ToTime(item.LastModified)})
	})
}

func (s *remote) listRaw(ctx context.Context, prefix string, visit func(types.Object) error) error {
	pages := s3.NewListObjectsV2Paginator(s.client, &s3.ListObjectsV2Input{
		Bucket: aws.String(s.bucket),
		Prefix: aws.String(prefix),
	})
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return err
		}
		for _, item := range page.Contents {
			if err := visit(item); err != nil {
				return err
			}
		}
	}
	return nil
}

func isMissing(err error) bool {
	if err == nil {
		return false
	}
	var noSuchKey *types.NoSuchKey
	var notFound *types.NotFound
	return errors.As(err, &noSuchKey) || errors.As(err, &notFound)
}
