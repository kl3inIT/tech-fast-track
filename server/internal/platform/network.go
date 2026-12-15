package platform

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"slices"
	"strings"
)

// NetworkConfig is how the service tells callers' networks apart for its
// limits without keeping their addresses: the client address is read from
// X-Forwarded-For only through the proxies trusted, and only its keyed hash
// leaves the request's first step.
type NetworkConfig struct {
	// Key keys the HMAC-SHA256 of the client address: 32 bytes.
	Key []byte
	// TrustedProxies are the networks whose X-Forwarded-For is believed.
	TrustedProxies []netip.Prefix
}

// defaultTrustedProxies are loopback and the private ranges, where the host's
// proxy reaches the container over Docker's networks; no service publishes a
// port, so nothing else reaches it.
var defaultTrustedProxies = []netip.Prefix{
	netip.MustParsePrefix("127.0.0.0/8"),
	netip.MustParsePrefix("10.0.0.0/8"),
	netip.MustParsePrefix("172.16.0.0/12"),
	netip.MustParsePrefix("192.168.0.0/16"),
	netip.MustParsePrefix("::1/128"),
	netip.MustParsePrefix("fc00::/7"),
}

// parseTrustedProxies reads a comma-separated list of CIDR prefixes; empty is
// the default list.
func parseTrustedProxies(v string) ([]netip.Prefix, error) {
	if strings.TrimSpace(v) == "" {
		return defaultTrustedProxies, nil
	}

	var out []netip.Prefix

	for part := range strings.SplitSeq(v, ",") {
		p, err := netip.ParsePrefix(strings.TrimSpace(part))
		if err != nil {
			return nil, fmt.Errorf("FASTTRACK_TRUSTED_PROXIES: %w", err)
		}

		out = append(out, p.Masked())
	}

	return out, nil
}

// ClientAddressOf is the caller's address: walking X-Forwarded-For from the
// right, the first address outside the trusted proxies, when the connection
// itself comes from one; the connection's address otherwise. Learned from
// realclientip-go's rightmost-trusted-range strategy.
func ClientAddressOf(forwarded, remote string, trusted []netip.Prefix) string {
	host := remote
	if h, _, err := net.SplitHostPort(remote); err == nil {
		host = h
	}

	addr, err := netip.ParseAddr(host)
	if err != nil || !isTrusted(addr, trusted) {
		return host
	}

	for _, each := range slices.Backward(strings.Split(forwarded, ",")) {
		hop, err := netip.ParseAddr(strings.TrimSpace(each))
		if err != nil {
			return host
		}

		if !isTrusted(hop.Unmap(), trusted) {
			return hop.Unmap().String()
		}

		host = hop.Unmap().String()
	}

	return host
}

func isTrusted(addr netip.Addr, trusted []netip.Prefix) bool {
	for _, p := range trusted {
		if p.Contains(addr.Unmap()) {
			return true
		}
	}

	return false
}

// keyOf is the network key of an address: its HMAC-SHA256 under Key, so a
// limiter's memory never holds the address itself.
func (c NetworkConfig) keyOf(address string) string {
	mac := hmac.New(sha256.New, c.Key)
	mac.Write([]byte(address))

	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func (c NetworkConfig) check() error {
	if len(c.Key) != keyLength {
		return errors.New("the network key must be 32 bytes")
	}

	return nil
}
