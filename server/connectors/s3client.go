package connectors

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/bigint/rag.computer/server/convert"
)

const (
	probeTimeout  = 12 * time.Second
	probeAttempts = 1
	syncAttempts  = 3
)

var (
	ErrProbeTimeout = &Error{Message: "The S3 bucket didn't respond in time."}
	ErrUnreachable  = &Error{Message: "The S3 bucket couldn't be reached with those settings."}
	errListing      = &Error{Message: "The S3 objects couldn't be listed."}
	errDownload     = &Error{Message: "The S3 object couldn't be downloaded."}
	errForeignKey   = &Error{Message: "The S3 object doesn't belong to this source's bucket."}
)

type Error struct {
	Message string
}

func (e *Error) Error() string {
	return e.Message
}

var (
	syncTransport  = newTransport(10*time.Second, 60*time.Second)
	probeTransport = newTransport(3*time.Second, 8*time.Second)
)

func newTransport(connect, firstByte time.Duration) *http.Transport {
	return &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           (&net.Dialer{Timeout: connect, KeepAlive: 30 * time.Second}).DialContext,
		TLSHandshakeTimeout:   connect,
		ResponseHeaderTimeout: firstByte,
		MaxIdleConns:          50,
		MaxIdleConnsPerHost:   20,
		IdleConnTimeout:       90 * time.Second,
		ForceAttemptHTTP2:     true,
	}
}

func endpointURL(endpoint string) string {
	if strings.Contains(endpoint, "://") {
		return endpoint
	}
	return "https://" + endpoint
}

func newClient(cfg S3Config, creds Credentials, probe bool) *s3.Client {
	transport, attempts := syncTransport, syncAttempts
	if probe {
		transport, attempts = probeTransport, probeAttempts
	}
	options := s3.Options{
		Region: cfg.Region,
		Credentials: aws.NewCredentialsCache(credentials.NewStaticCredentialsProvider(
			creds.AccessKeyID, creds.SecretAccessKey, creds.SessionToken)),
		HTTPClient:                 &http.Client{Transport: transport},
		UsePathStyle:               cfg.ForcePathStyle,
		RetryMaxAttempts:           attempts,
		RetryMode:                  aws.RetryModeStandard,
		RequestChecksumCalculation: aws.RequestChecksumCalculationWhenRequired,
		ResponseChecksumValidation: aws.ResponseChecksumValidationWhenRequired,
	}
	if cfg.EndpointURL != nil {
		options.BaseEndpoint = aws.String(endpointURL(*cfg.EndpointURL))
	}
	return s3.New(options)
}

func Probe(ctx context.Context, cfg S3Config, creds Credentials) error {
	ctx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()
	_, err := newClient(cfg, creds, true).ListObjectsV2(ctx, &s3.ListObjectsV2Input{
		Bucket:  aws.String(cfg.Bucket),
		Prefix:  aws.String(cfg.Prefix),
		MaxKeys: aws.Int32(1),
	})
	if err == nil {
		return nil
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return ErrProbeTimeout
	}
	return ErrUnreachable
}

type remote struct {
	id       string
	name     string
	key      string
	modified *time.Time
	size     int64
	version  *string
}

type downloaded struct {
	remote
	path string
	ext  string
	size int64
	hash string
	head []byte
}

func (d *downloaded) discard() {
	_ = os.Remove(d.path)
}

func listPages(ctx context.Context, client *s3.Client, cfg S3Config, visit func([]remote) error) error {
	pages := s3.NewListObjectsV2Paginator(client, &s3.ListObjectsV2Input{
		Bucket: aws.String(cfg.Bucket),
		Prefix: aws.String(cfg.Prefix),
	})
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return errListing
		}
		var found []remote
		for _, item := range page.Contents {
			key := aws.ToString(item.Key)
			size := aws.ToInt64(item.Size)
			if key == "" || (strings.HasSuffix(key, "/") && size == 0) || !convert.Supported(key) {
				continue
			}
			r := remote{id: cfg.remoteID(key), name: path.Base(key), key: key, modified: item.LastModified, size: size}
			if etag := strings.Trim(aws.ToString(item.ETag), `"`); etag != "" {
				r.version = &etag
			}
			found = append(found, r)
		}
		if len(found) == 0 {
			continue
		}
		if err := visit(found); err != nil {
			return err
		}
	}
	return nil
}

func download(ctx context.Context, client *s3.Client, cfg S3Config, r remote, maxBytes int64) (*downloaded, error) {
	key, ok := cfg.keyOf(r.id)
	if !ok {
		return nil, errForeignKey
	}
	ext := convert.Extension(key)
	object, err := client.GetObject(ctx, &s3.GetObjectInput{Bucket: aws.String(cfg.Bucket), Key: aws.String(key)})
	if err != nil {
		return nil, errDownload
	}
	defer object.Body.Close()
	file, err := os.CreateTemp("", "bigrag-s3-*"+ext)
	if err != nil {
		return nil, err
	}
	hash := sha256.New()
	head := &headWriter{limit: convert.HeadSize}
	written, err := io.Copy(io.MultiWriter(file, hash, head), io.LimitReader(object.Body, maxBytes+1))
	closeErr := file.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(file.Name())
		return nil, errDownload
	}
	if written > maxBytes {
		_ = os.Remove(file.Name())
		return nil, &Error{Message: fmt.Sprintf("The file is larger than the %d MB upload limit.", maxBytes>>20)}
	}
	return &downloaded{remote: r, path: file.Name(), ext: ext, size: written,
		hash: hex.EncodeToString(hash.Sum(nil)), head: head.data}, nil
}

type headWriter struct {
	limit int
	data  []byte
}

func (h *headWriter) Write(p []byte) (int, error) {
	if room := h.limit - len(h.data); room > 0 {
		h.data = append(h.data, p[:min(room, len(p))]...)
	}
	return len(p), nil
}
