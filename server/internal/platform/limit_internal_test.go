package platform

import (
	"errors"
	"strings"
	"testing"
	"time"
)

// A key makes its n calls in a window, is refused after with the time left,
// and may call again once the window ended; another key counts apart, and keys
// whose window ended are forgotten.
func TestLimiter(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 10, 27, 20, 0, 0, 0, time.UTC)
	l := NewLimiter(3, time.Minute)
	l.now = func() time.Time { return now }

	for i := range 3 {
		if err := l.Take("192.0.2.20"); err != nil {
			t.Fatalf("call %d: %v", i+1, err)
		}
	}

	now = now.Add(20 * time.Second)

	err := l.Take("192.0.2.20")

	var refused *FailureError
	if !errors.As(err, &refused) || refused.Code != ErrTooManyRequests.Code || refused.RetryAfter != 40*time.Second {
		t.Fatalf("the fourth call: %v, want ErrTooManyRequests retrying after 40s", err)
	}

	if err := l.Take("192.0.2.21"); err != nil {
		t.Errorf("another address: %v", err)
	}

	now = now.Add(40 * time.Second)

	if err := l.Take("192.0.2.20"); err != nil {
		t.Errorf("once the window ended: %v", err)
	}

	now = now.Add(2 * time.Minute)
	_ = l.Take("192.0.2.22")

	if _, kept := l.seen["192.0.2.21"]; kept || len(l.seen) != 1 {
		t.Errorf("after the sweep %d keys are kept, want only the latest", len(l.seen))
	}
}

func TestClientAddressOf(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct{ forwarded, remote, want string }{
		// Through the proxy on a Docker network: the first hop outside it.
		{"192.0.2.20, 172.18.0.5", "172.18.0.6:41234", "192.0.2.20"},
		// A forged first hop is skipped: the proxy appended the real one.
		{"198.51.100.1, 192.0.2.20", "172.18.0.6:41234", "192.0.2.20"},
		{"", "172.18.0.6:41234", "172.18.0.6"},
		{" ", "[::1]:8080", "::1"},
		// A caller outside the trusted networks cannot name another address.
		{"192.0.2.99", "203.0.113.5:5000", "203.0.113.5"},
		{"not-an-address", "10.0.0.2:5000", "10.0.0.2"},
	} {
		if got := ClientAddressOf(tc.forwarded, tc.remote, defaultTrustedProxies); got != tc.want {
			t.Errorf("ClientAddressOf(%q, %q) = %q, want %q", tc.forwarded, tc.remote, got, tc.want)
		}
	}
}

// TestNetworkKey: the key of an address is its HMAC, never the address, and
// differs under another secret.
func TestNetworkKey(t *testing.T) {
	t.Parallel()

	a := NetworkConfig{Key: make([]byte, 32)}
	b := NetworkConfig{Key: append(make([]byte, 31), 1)}

	key := a.keyOf("192.0.2.20")
	if strings.Contains(key, "192") || key == b.keyOf("192.0.2.20") || key != a.keyOf("192.0.2.20") {
		t.Errorf("keyOf gave %q", key)
	}
}
