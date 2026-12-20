package config

import (
	"cmp"
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const minSecretKey = 32

const maxWorkers = 256

const defaultDatabaseURL = "postgres://bigrag:bigrag@localhost:5432/bigrag?sslmode=disable"

const defaultDoclingURL = "http://localhost:5001"

const defaultUploadDir = "./data/uploads"

type Config struct {
	URL             url.URL
	HTTPS           bool
	SecretKey       string
	SecretsKey      [32]byte
	DatabaseURL     string
	Port            uint16
	WebDir          string
	DoclingURL      string
	DoclingAPIKey   string
	UploadDir       string
	Storage         S3
	EmbeddingAPIKey string
	ChatAPIKey      string
	Workers         int
	Version         string
}

type S3 struct {
	Bucket          string
	Endpoint        string
	Region          string
	Prefix          string
	AccessKeyID     string
	SecretAccessKey string
	ForcePathStyle  bool
}

func (s S3) Enabled() bool {
	return s.Bucket != ""
}

func (s S3) String() string {
	return fmt.Sprintf("bucket=%s endpoint=%s region=%s prefix=%s", s.Bucket, s.Endpoint, s.Region, s.Prefix)
}

func (c Config) String() string {
	return fmt.Sprintf("url=%s port=%d web_dir=%s docling_url=%s upload_dir=%s storage=[%s] workers=%d version=%s",
		c.Site(), c.Port, c.WebDir, c.DoclingURL, c.UploadDir, c.Storage, c.Workers, c.Version)
}

func (c Config) Site() string {
	return strings.TrimRight(c.URL.String(), "/")
}

func (c Config) Origin() string {
	return c.URL.Scheme + "://" + c.URL.Host
}

func Version() string {
	value, _ := trimmed("BIGRAG_VERSION")
	return cmp.Or(value, "dev")
}

func FromEnv() (Config, error) {
	rawURL, _ := trimmed("BIGRAG_URL")
	siteURL, ok := parseHTTPURL(rawURL)
	if !ok {
		return Config{}, fmt.Errorf("BIGRAG_URL must be the address bigRAG is reached at, such as https://rag.example.com (got %q)", rawURL)
	}

	secretKey, err := SecretKeyFromEnv()
	if err != nil {
		return Config{}, err
	}

	secretsKey, err := secretsKeyFromEnv()
	if err != nil {
		return Config{}, err
	}

	databaseURL, err := DatabaseURLFromEnv()
	if err != nil {
		return Config{}, err
	}

	port, err := PortFromEnv()
	if err != nil {
		return Config{}, err
	}

	webDir, _ := trimmed("BIGRAG_WEB_DIR")
	if webDir != "" {
		info, err := os.Stat(filepath.Join(webDir, "index.html"))
		if err != nil || !info.Mode().IsRegular() {
			return Config{}, fmt.Errorf("BIGRAG_WEB_DIR must be the built web app, a folder holding index.html (got %q)", webDir)
		}
	}

	rawDocling := or("BIGRAG_DOCLING_URL", defaultDoclingURL)
	doclingURL, ok := parseHTTPURL(rawDocling)
	if !ok {
		return Config{}, fmt.Errorf("BIGRAG_DOCLING_URL must be docling-serve's address, such as %s (got %q)", defaultDoclingURL, rawDocling)
	}
	doclingAPIKey, _ := trimmed("BIGRAG_DOCLING_API_KEY")

	storage, err := storageFromEnv()
	if err != nil {
		return Config{}, err
	}

	workers, err := workersFromEnv()
	if err != nil {
		return Config{}, err
	}

	embeddingAPIKey, _ := trimmed("BIGRAG_EMBEDDING_API_KEY")
	chatAPIKey, _ := trimmed("BIGRAG_CHAT_API_KEY")

	return Config{
		URL:             siteURL,
		HTTPS:           siteURL.Scheme == "https",
		SecretKey:       secretKey,
		SecretsKey:      secretsKey,
		DatabaseURL:     databaseURL,
		Port:            port,
		WebDir:          webDir,
		DoclingURL:      strings.TrimRight(doclingURL.String(), "/"),
		DoclingAPIKey:   doclingAPIKey,
		UploadDir:       or("BIGRAG_UPLOAD_DIR", defaultUploadDir),
		Storage:         storage,
		EmbeddingAPIKey: embeddingAPIKey,
		ChatAPIKey:      chatAPIKey,
		Workers:         workers,
		Version:         Version(),
	}, nil
}

func SecretKeyFromEnv() (string, error) {
	key, ok := trimmed("BIGRAG_SECRET_KEY")
	if !ok {
		return "", errors.New("BIGRAG_SECRET_KEY is required: it derives the setup code (make one with openssl rand -hex 64)")
	}
	if len(key) < minSecretKey {
		return "", fmt.Errorf("BIGRAG_SECRET_KEY must be at least %d bytes, got %d (make one with openssl rand -hex 64)", minSecretKey, len(key))
	}
	return key, nil
}

func PortFromEnv() (uint16, error) {
	raw := or("PORT", "4000")
	port, err := strconv.ParseUint(raw, 10, 16)
	if err != nil || port == 0 {
		return 0, fmt.Errorf("PORT must be a port number (got %q)", raw)
	}
	return uint16(port), nil
}

func DatabaseURLFromEnv() (string, error) {
	return or("BIGRAG_DATABASE_URL", defaultDatabaseURL), nil
}

func secretsKeyFromEnv() ([32]byte, error) {
	var key [32]byte
	raw, ok := trimmed("BIGRAG_SECRETS_KEY")
	if !ok {
		return key, errors.New("BIGRAG_SECRETS_KEY is required: it seals the provider keys and secrets bigRAG keeps (make one with openssl rand -base64 32)")
	}
	decoded, err := base64.StdEncoding.Strict().DecodeString(raw)
	if err != nil {
		return key, errors.New("BIGRAG_SECRETS_KEY must be standard base64 of 32 random bytes (make one with openssl rand -base64 32)")
	}
	if len(decoded) != len(key) {
		return key, fmt.Errorf("BIGRAG_SECRETS_KEY must decode to 32 bytes, got %d (make one with openssl rand -base64 32)", len(decoded))
	}
	copy(key[:], decoded)
	return key, nil
}

func storageFromEnv() (S3, error) {
	s3 := S3{}
	s3.Bucket, _ = trimmed("BIGRAG_STORAGE_S3_BUCKET")
	s3.Endpoint, _ = trimmed("BIGRAG_STORAGE_S3_ENDPOINT")
	s3.Region, _ = trimmed("BIGRAG_STORAGE_S3_REGION")
	s3.Prefix, _ = trimmed("BIGRAG_STORAGE_S3_PREFIX")
	s3.AccessKeyID, _ = trimmed("BIGRAG_STORAGE_S3_ACCESS_KEY_ID")
	s3.SecretAccessKey, _ = trimmed("BIGRAG_STORAGE_S3_SECRET_ACCESS_KEY")
	rawPathStyle, hasPathStyle := trimmed("BIGRAG_STORAGE_S3_FORCE_PATH_STYLE")
	if hasPathStyle {
		pathStyle, err := strconv.ParseBool(rawPathStyle)
		if err != nil {
			return S3{}, fmt.Errorf("BIGRAG_STORAGE_S3_FORCE_PATH_STYLE must be true or false (got %q)", rawPathStyle)
		}
		s3.ForcePathStyle = pathStyle
	}
	configured := s3.Endpoint != "" || s3.Region != "" || s3.Prefix != "" ||
		s3.AccessKeyID != "" || s3.SecretAccessKey != "" || hasPathStyle
	if s3.Bucket == "" {
		if configured {
			return S3{}, errors.New("BIGRAG_STORAGE_S3_BUCKET is required when any other BIGRAG_STORAGE_S3_ variable is set: name the bucket uploads are staged in, or unset them to stage uploads on disk")
		}
		return s3, nil
	}
	if (s3.AccessKeyID == "") != (s3.SecretAccessKey == "") {
		return S3{}, errors.New("BIGRAG_STORAGE_S3_ACCESS_KEY_ID and BIGRAG_STORAGE_S3_SECRET_ACCESS_KEY go together: set both, or neither to use the default AWS credentials")
	}
	if s3.Endpoint != "" {
		if _, ok := parseHTTPURL(s3.Endpoint); !ok {
			return S3{}, fmt.Errorf("BIGRAG_STORAGE_S3_ENDPOINT must be an http or https URL, such as https://<account>.r2.cloudflarestorage.com (got %q)", s3.Endpoint)
		}
	}
	return s3, nil
}

func workersFromEnv() (int, error) {
	raw := or("BIGRAG_WORKERS", "4")
	workers, err := strconv.Atoi(raw)
	if err != nil || workers < 0 || workers > maxWorkers {
		return 0, fmt.Errorf("BIGRAG_WORKERS must be a whole number from 0 to %d: how many documents one process ingests at once (got %q)", maxWorkers, raw)
	}
	return workers, nil
}

func parseHTTPURL(raw string) (url.URL, bool) {
	parsed, err := url.Parse(raw)
	if err != nil {
		return url.URL{}, false
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return url.URL{}, false
	}
	host := strings.ToLower(parsed.Hostname())
	if host == "" {
		return url.URL{}, false
	}
	port := parsed.Port()
	if (parsed.Scheme == "http" && port == "80") || (parsed.Scheme == "https" && port == "443") {
		port = ""
	}
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	if port != "" {
		host += ":" + port
	}
	parsed.Host = host
	if parsed.Path == "" {
		parsed.Path = "/"
	}
	return *parsed, true
}

func trimmed(name string) (string, bool) {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return "", false
	}
	return value, true
}

func or(name string, fallback string) string {
	value, ok := trimmed(name)
	if !ok {
		return fallback
	}
	return value
}
