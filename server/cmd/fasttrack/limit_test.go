package main

import (
	"fmt"
	"net/http"
	"testing"
)

// forwardedFor is the header the edge proxy names the caller's address in.
const forwardedFor = "X-Forwarded-For"

// checkLimitsPerAddress: one address asking for more sign-in codes than an
// office would in ten minutes is refused with 429 and a wait, whatever the
// email addresses; another address is not.
func checkLimitsPerAddress(t *testing.T, svc service) {
	t.Helper()

	from := func(address string) http.Header { return http.Header{forwardedFor: {address}} }

	var c challenge

	for i := range 30 {
		send(t, http.MethodPost, svc.api+"/auth/sign-in-codes", from("203.0.113.7"),
			emailBody(fmt.Sprintf("limit.%d@example.com", i))).decode(t, http.StatusAccepted, &c)
	}

	refused := send(t, http.MethodPost, svc.api+"/auth/sign-in-codes", from("203.0.113.7"), emailBody("limit.30@example.com"))
	checkTooMany(t, "the 31st code", refused)

	send(t, http.MethodPost, svc.api+"/auth/sign-in-codes", from("203.0.113.8"), emailBody("limit.30@example.com")).
		decode(t, http.StatusAccepted, &c)
}

func checkTooMany(t *testing.T, what string, resp response) {
	t.Helper()

	var p problem

	resp.decode(t, http.StatusTooManyRequests, &p)

	if p.Code != "PLATFORM_TOO_MANY_REQUESTS" || resp.header.Get("Retry-After") == "" {
		t.Errorf("%s: %s with Retry-After %q", what, p.Code, resp.header.Get("Retry-After"))
	}
}
