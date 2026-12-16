package perk

import "testing"

// A default port names the same page, as new URL() drops it; another port does not.
func TestLinkKeyDefaultPorts(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		a, b string
		same bool
	}{
		{"https://example.com:443/offer", "https://example.com/offer", true},
		{"http://example.com:80/offer", "http://www.example.com/offer/", true},
		{"https://example.com:8443/offer", "https://example.com/offer", false},
		{"http://example.com:443/offer", "http://example.com/offer", false},
	} {
		if got := linkKey(tc.a) == linkKey(tc.b); got != tc.same {
			t.Errorf("linkKey(%q) == linkKey(%q) is %v, want %v", tc.a, tc.b, got, tc.same)
		}
	}
}
