package connectors

import (
	"net/url"
	"strings"
)

const (
	defaultRegion = "us-east-1"
	r2Region      = "auto"
	r2Domain      = "r2.cloudflarestorage.com"
)

type S3Config struct {
	Bucket         string
	Prefix         string
	Region         string
	EndpointURL    *string
	ForcePathStyle bool
}

type Credentials struct {
	AccessKeyID     string
	SecretAccessKey string
	SessionToken    string
}

func CleanPrefix(prefix string) string {
	return strings.TrimLeft(strings.TrimSpace(prefix), "/")
}

func CleanOptional(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func isR2(endpoint *string) bool {
	if endpoint == nil || strings.TrimSpace(*endpoint) == "" {
		return false
	}
	raw := strings.TrimSpace(*endpoint)
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return false
	}
	host := strings.TrimRight(strings.ToLower(parsed.Hostname()), ".")
	return host == r2Domain || strings.HasSuffix(host, "."+r2Domain)
}

func NormalizeRegion(region string, endpoint *string) string {
	if isR2(endpoint) {
		return r2Region
	}
	if value := strings.TrimSpace(region); value != "" {
		return value
	}
	return defaultRegion
}

func (c S3Config) RootID() string {
	if c.Prefix == "" {
		return c.Bucket
	}
	return c.Bucket + "/" + c.Prefix
}

func (c S3Config) RootName() string {
	return "s3://" + c.RootID()
}

func (c S3Config) remoteID(key string) string {
	return "s3://" + c.Bucket + "/" + key
}

func (c S3Config) keyOf(remoteID string) (string, bool) {
	return strings.CutPrefix(remoteID, "s3://"+c.Bucket+"/")
}

func (c S3Config) metadata(user map[string]any) map[string]any {
	if user == nil {
		user = map[string]any{}
	}
	var endpoint any
	if c.EndpointURL != nil {
		endpoint = *c.EndpointURL
	}
	return map[string]any{
		"s3": map[string]any{
			"bucket":           c.Bucket,
			"prefix":           c.Prefix,
			"region":           c.Region,
			"endpoint_url":     endpoint,
			"force_path_style": c.ForcePathStyle,
			"has_credentials":  true,
		},
		"user_metadata": user,
	}
}

func configFrom(metadata map[string]any) (S3Config, bool) {
	raw, _ := metadata["s3"].(map[string]any)
	text := func(key string) string {
		value, _ := raw[key].(string)
		return value
	}
	config := S3Config{
		Bucket:         strings.TrimSpace(text("bucket")),
		Prefix:         CleanPrefix(text("prefix")),
		ForcePathStyle: raw["force_path_style"] == true,
	}
	endpoint := text("endpoint_url")
	config.EndpointURL = CleanOptional(&endpoint)
	config.Region = NormalizeRegion(text("region"), config.EndpointURL)
	hasCredentials, _ := raw["has_credentials"].(bool)
	return config, hasCredentials
}

func userMetadata(metadata map[string]any) map[string]any {
	user, _ := metadata["user_metadata"].(map[string]any)
	if user == nil {
		return map[string]any{}
	}
	return user
}
