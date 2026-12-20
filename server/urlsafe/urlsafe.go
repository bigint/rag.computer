package urlsafe

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"net/url"
	"strings"
	"time"
)

const resolveTimeout = 5 * time.Second

type Error struct {
	Message string
}

func (e *Error) Error() string {
	return e.Message
}

func unsafe(message string) error {
	return &Error{Message: message}
}

func IsUnsafe(err error) bool {
	var target *Error
	return errors.As(err, &target)
}

var (
	errScheme      = unsafe("The URL must use http or https.")
	errHost        = unsafe("The URL must include a hostname.")
	errCredentials = unsafe("The URL must not include credentials.")
	errHTTPS       = unsafe("The URL must use HTTPS.")
	errPublicHTTP  = unsafe("The URL must use HTTPS for public endpoints.")
	errBlocked     = unsafe("The URL must not target private, loopback, link-local, or reserved networks.")
	errResolve     = unsafe("The URL's hostname could not be resolved.")
	errRedirect    = unsafe("The URL redirected to another host.")
	errRedirects   = unsafe("The URL redirected too many times.")
)

type Policy struct {
	Allowlist    []string
	AllowPrivate bool
}

func NormalizeRoot(raw string) (string, error) {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return "", errScheme
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return "", errScheme
	}
	if parsed.User != nil {
		return "", errCredentials
	}
	host := strings.ToLower(parsed.Hostname())
	if host == "" {
		return "", errHost
	}
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	port := parsed.Port()
	if (scheme == "https" && port == "443") || (scheme == "http" && port == "80") {
		port = ""
	}
	if port != "" {
		host += ":" + port
	}
	return scheme + "://" + host + strings.TrimRight(parsed.EscapedPath(), "/"), nil
}

func (p Policy) Allows(raw string) bool {
	normalized, err := NormalizeRoot(raw)
	if err != nil {
		return false
	}
	for _, allowed := range p.Allowlist {
		if root, err := NormalizeRoot(allowed); err == nil && root == normalized {
			return true
		}
	}
	return false
}

func (p Policy) privateFor(raw string) bool {
	return p.AllowPrivate || p.Allows(raw)
}

func CheckBaseURL(raw string, allowlist []string, allowPrivate bool) error {
	_, err := Policy{Allowlist: allowlist, AllowPrivate: allowPrivate}.Check(context.Background(), raw)
	return err
}

func Check(raw string) error {
	return CheckBaseURL(raw, nil, false)
}

func (p Policy) Check(ctx context.Context, raw string) (string, error) {
	normalized, err := NormalizeRoot(raw)
	if err != nil {
		return "", err
	}
	allowPrivate := p.privateFor(raw)
	parsed, _ := url.Parse(normalized)
	cleartext := parsed.Scheme == "http"
	if cleartext && !allowPrivate {
		return "", errHTTPS
	}
	addrs, err := resolve(ctx, parsed.Hostname())
	if err != nil {
		return "", err
	}
	for _, addr := range addrs {
		if Blocked(addr, allowPrivate) {
			return "", errBlocked
		}
		if cleartext && Public(addr) {
			return "", errPublicHTTP
		}
	}
	return normalized, nil
}

func resolve(ctx context.Context, host string) ([]netip.Addr, error) {
	if addr, err := netip.ParseAddr(host); err == nil {
		return []netip.Addr{addr.Unmap()}, nil
	}
	ctx, cancel := context.WithTimeout(ctx, resolveTimeout)
	defer cancel()
	found, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil || len(found) == 0 {
		return nil, errResolve
	}
	addrs := make([]netip.Addr, len(found))
	for i, addr := range found {
		addrs[i] = addr.Unmap()
	}
	return addrs, nil
}
