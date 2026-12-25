package server

import (
	"context"
	"net/http"
	"net/netip"
	"strings"
)

type clientContextKey struct{}

// withClient stores the address of the client in the context of every request.
func withClient(next http.Handler, trustedProxies int) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := context.WithValue(r.Context(), clientContextKey{}, clientAddress(r, trustedProxies))
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// clientFrom returns the address that withClient stored.
func clientFrom(ctx context.Context) string {
	client, _ := ctx.Value(clientContextKey{}).(string)
	return client
}

// clientAddress returns the address of the client behind trustedProxies reverse proxies.
//
// Each proxy appends the address it got the request from to X-Forwarded-For, so only the
// last entries are true and everything before them may be made up by the client. The
// Next.js server does not count: it passes the header on without adding to it. Without
// trusted proxies, or when the header is too short, it is the address of the connection.
func clientAddress(r *http.Request, trustedProxies int) string {
	forwarded := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
	if trustedProxies > 0 && len(forwarded) >= trustedProxies {
		if addr, ok := parseAddress(strings.TrimSpace(forwarded[len(forwarded)-trustedProxies])); ok {
			return addr
		}
	}
	addr, _ := parseAddress(r.RemoteAddr)
	return addr
}

// parseAddress reads an address with or without a port. For IPv6 it returns the /64
// network, because a single customer usually gets at least that many addresses.
func parseAddress(s string) (string, bool) {
	addr, err := netip.ParseAddr(s)
	if err != nil {
		withPort, err := netip.ParseAddrPort(s)
		if err != nil {
			return "", false
		}
		addr = withPort.Addr()
	}
	addr = addr.Unmap().WithZone("")
	if addr.Is4() {
		return addr.String(), true
	}
	return netip.PrefixFrom(addr, 64).Masked().String(), true
}
