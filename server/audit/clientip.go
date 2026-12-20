package audit

import (
	"context"
	"net"
	"net/http"
	"net/netip"
	"strings"
)

type clientIPKey struct{}

func WithClientIP(ctx context.Context, ip string) context.Context {
	return context.WithValue(ctx, clientIPKey{}, ip)
}

func ClientIP(r *http.Request) string {
	if ip, ok := r.Context().Value(clientIPKey{}).(string); ok {
		return ip
	}
	return remoteIP(r)
}

func ResolveClientIP(r *http.Request, trusted []string) string {
	immediate := remoteIP(r)
	forwarded := r.Header.Values("X-Forwarded-For")
	if immediate == "" || len(forwarded) == 0 || len(trusted) == 0 {
		return immediate
	}
	networks := parseNetworks(trusted)
	if !isTrusted(immediate, networks) {
		return immediate
	}
	var chain []string
	for _, header := range forwarded {
		for part := range strings.SplitSeq(header, ",") {
			if part = strings.TrimSpace(part); part != "" {
				chain = append(chain, part)
			}
		}
	}
	for i := len(chain) - 1; i >= 0; i-- {
		if !isTrusted(chain[i], networks) {
			if addr, err := netip.ParseAddr(chain[i]); err == nil {
				return addr.Unmap().String()
			}
			return immediate
		}
	}
	return immediate
}

func remoteIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	addr, err := netip.ParseAddr(host)
	if err != nil {
		return ""
	}
	return addr.Unmap().String()
}

func parseNetworks(entries []string) []netip.Prefix {
	networks := make([]netip.Prefix, 0, len(entries))
	for _, entry := range entries {
		entry = strings.TrimSpace(entry)
		if prefix, err := netip.ParsePrefix(entry); err == nil {
			networks = append(networks, prefix.Masked())
			continue
		}
		if addr, err := netip.ParseAddr(entry); err == nil {
			addr = addr.Unmap()
			networks = append(networks, netip.PrefixFrom(addr, addr.BitLen()))
		}
	}
	return networks
}

func isTrusted(ip string, networks []netip.Prefix) bool {
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return false
	}
	addr = addr.Unmap()
	for _, network := range networks {
		if network.Contains(addr) {
			return true
		}
	}
	return false
}
