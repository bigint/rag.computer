package urlsafe

import (
	"net/netip"
)

var reserved = prefixes(
	"0.0.0.0/8",
	"192.0.0.0/24",
	"192.0.2.0/24",
	"198.18.0.0/15",
	"198.51.100.0/24",
	"203.0.113.0/24",
	"240.0.0.0/4",
	"255.255.255.255/32",
	"64:ff9b:1::/48",
	"100::/64",
	"2001::/23",
	"2001:db8::/32",
	"2002::/16",
	"3fff::/20",
	"5f00::/16",
)

var private = prefixes(
	"100.64.0.0/10",
	"64:ff9b::/96",
)

func prefixes(texts ...string) []netip.Prefix {
	out := make([]netip.Prefix, len(texts))
	for i, text := range texts {
		out[i] = netip.MustParsePrefix(text)
	}
	return out
}

func within(addr netip.Addr, set []netip.Prefix) bool {
	for _, prefix := range set {
		if prefix.Contains(addr) {
			return true
		}
	}
	return false
}

func Blocked(addr netip.Addr, allowPrivate bool) bool {
	addr = addr.Unmap()
	switch {
	case !addr.IsValid(), addr.IsUnspecified(), addr.IsLinkLocalUnicast(), addr.IsLinkLocalMulticast(),
		addr.IsInterfaceLocalMulticast(), addr.IsMulticast(), within(addr, reserved):
		return true
	case addr.IsLoopback(), addr.IsPrivate(), within(addr, private):
		return !allowPrivate
	}
	return false
}

func Public(addr netip.Addr) bool {
	return !Blocked(addr, false)
}
