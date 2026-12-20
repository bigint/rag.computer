package urlsafe

import (
	"context"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"syscall"
	"time"
)

const maxRedirects = 5

type Options struct {
	AllowPrivate bool
	Timeout      time.Duration
}

type guard struct {
	allowPrivate bool
	secure       *http.Transport
	cleartext    *http.Transport
}

var (
	publicGuard  = newGuard(false)
	privateGuard = newGuard(true)
)

func newGuard(allowPrivate bool) *guard {
	return &guard{
		allowPrivate: allowPrivate,
		secure:       newTransport(allowPrivate, false),
		cleartext:    newTransport(allowPrivate, true),
	}
}

func newTransport(allowPrivate, cleartext bool) *http.Transport {
	dialer := &net.Dialer{
		Timeout:   10 * time.Second,
		KeepAlive: 30 * time.Second,
		Control: func(network, address string, _ syscall.RawConn) error {
			return admit(address, allowPrivate, cleartext)
		},
	}
	return &http.Transport{
		Proxy:                 nil,
		DialContext:           dialer.DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   20,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: time.Second,
	}
}

func admit(address string, allowPrivate, cleartext bool) error {
	addrPort, err := netip.ParseAddrPort(address)
	if err != nil {
		return errBlocked
	}
	addr := addrPort.Addr().Unmap()
	if Blocked(addr, allowPrivate) {
		return errBlocked
	}
	if cleartext && Public(addr) {
		return errPublicHTTP
	}
	return nil
}

func (g *guard) RoundTrip(req *http.Request) (*http.Response, error) {
	switch req.URL.Scheme {
	case "https":
		return g.secure.RoundTrip(req)
	case "http":
		if !g.allowPrivate {
			return nil, errHTTPS
		}
		return g.cleartext.RoundTrip(req)
	}
	return nil, errScheme
}

func NewClient(o Options) *http.Client {
	g := publicGuard
	if o.AllowPrivate {
		g = privateGuard
	}
	return &http.Client{
		Transport:     g,
		Timeout:       o.Timeout,
		CheckRedirect: sameHost,
	}
}

func sameHost(req *http.Request, via []*http.Request) error {
	if len(via) >= maxRedirects {
		return errRedirects
	}
	first := via[0].URL
	if req.URL.Host != first.Host || (first.Scheme == "https" && req.URL.Scheme != "https") {
		return errRedirect
	}
	return nil
}

func (p Policy) Client(ctx context.Context, raw string, timeout time.Duration) (*http.Client, string, error) {
	normalized, err := p.Check(ctx, raw)
	if err != nil {
		return nil, "", err
	}
	return NewClient(Options{AllowPrivate: p.privateFor(raw), Timeout: timeout}), normalized, nil
}

func (p Policy) Lazy(raw string, timeout time.Duration) (*http.Client, string, error) {
	normalized, err := NormalizeRoot(raw)
	if err != nil {
		return nil, "", err
	}
	allowPrivate := p.privateFor(raw)
	if strings.HasPrefix(normalized, "http://") && !allowPrivate {
		return nil, "", errHTTPS
	}
	return NewClient(Options{AllowPrivate: allowPrivate, Timeout: timeout}), normalized, nil
}
