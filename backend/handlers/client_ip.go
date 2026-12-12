package handlers

import (
	"net/http"
	"net/netip"
	"strings"
)

func clientIP(r *http.Request, trustedProxies []netip.Prefix) string {
	remote, err := netip.ParseAddrPort(r.RemoteAddr)
	if err != nil {
		return "unknown"
	}
	peer := remote.Addr().Unmap().WithZone("")
	if !isTrustedProxy(peer, trustedProxies) {
		return peer.String()
	}

	// Each trusted proxy appends the address it received from its peer.
	values := r.Header.Values("X-Forwarded-For")
	for i := len(values) - 1; i >= 0; i-- {
		addresses := strings.Split(values[i], ",")
		for j := len(addresses) - 1; j >= 0; j-- {
			ip, err := netip.ParseAddr(strings.TrimSpace(addresses[j]))
			if err != nil || ip.Zone() != "" {
				return peer.String()
			}
			ip = ip.Unmap()
			if !isTrustedProxy(ip, trustedProxies) {
				return ip.String()
			}
		}
	}
	return peer.String()
}

func isTrustedProxy(ip netip.Addr, trustedProxies []netip.Prefix) bool {
	for _, prefix := range trustedProxies {
		if prefix.Contains(ip) {
			return true
		}
	}
	return false
}
