package core

import (
	"context"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestConnectionIssue(t *testing.T) {
	for _, tc := range []struct {
		issue string
		cause error
		vpn   bool
	}{
		{"dns", &net.DNSError{Name: "private-sentinel", Err: "unknown"}, true},
		{"unreachable", &net.OpError{Op: "dial", Err: syscall.EHOSTUNREACH}, true},
		{"timeout", context.DeadlineExceeded, true},
		{"refused", syscall.ECONNREFUSED, false},
		{"tls", x509.UnknownAuthorityError{}, false},
		{"auth", ErrAuth, false},
		{"permission", ErrPermission, false},
		{"transport", errors.New("private-sentinel"), false},
	} {
		raw := &url.Error{Op: "POST", URL: "https://private-sentinel", Err: tc.cause}
		safe := SafeError(fmt.Errorf("wrapped: %w", SafeError(raw)))
		if ConnectionIssue(safe) != tc.issue {
			t.Errorf("%s got %v", tc.issue, safe)
		}
		if tc.issue == "auth" || tc.issue == "permission" || tc.issue == "timeout" {
			if !errors.Is(safe, tc.cause) {
				t.Error("sentinel lost", tc.issue)
			}
		}
		for _, uk := range []bool{true, false} {
			message := IssueMessage(tc.issue, uk)
			if message == "" || strings.Contains(message, "private-sentinel") || strings.Contains(message, "VPN") != tc.vpn {
				t.Error(tc.issue, message)
			}
		}
	}
}
func TestProbeConnectionIssues(t *testing.T) {
	for _, issue := range []string{"refused", "tls", "timeout", "auth", "permission"} {
		t.Run(issue, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch issue {
				case "timeout":
					time.Sleep(200 * time.Millisecond)
				case "permission":
					w.WriteHeader(403)
				default:
					w.WriteHeader(401)
				}
				fmt.Fprintln(w, "private-sentinel")
			}))
			defer s.Close()
			if issue == "refused" {
				s.Close()
			}
			if issue == "tls" {
				s = httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("untrusted certificate accepted") }))
				defer s.Close()
			}
			duration := 3 * time.Second
			if issue == "timeout" {
				duration = 100 * time.Millisecond
			}
			ctx, cancel := context.WithTimeout(context.Background(), duration)
			defer cancel()
			_, err := probe(ctx, s.URL+"/private-sentinel", Credentials{Login: "fixture", Password: "private-sentinel"})
			if err == nil || ConnectionIssue(err) != issue || strings.Contains(err.Error(), "private-sentinel") {
				t.Errorf("want %s got %v", issue, err)
			}
		})
	}
}

// Inject the failures seen when a private DNS zone or route disappears.
// The test never consults system DNS or changes the machine's VPN.
func TestPrivateServerUnavailable(t *testing.T) {
	for _, tc := range []struct {
		issue string
		cause error
	}{
		{"dns", &net.DNSError{Name: "private-sentinel.invalid", Err: "no such host", IsNotFound: true}},
		{"unreachable", &net.OpError{Op: "dial", Err: syscall.ENETUNREACH}},
	} {
		endpoint := "https://private-sentinel.invalid/mcp"
		client, auth := newHTTP(endpoint, Credentials{Login: "fixture", Password: "private-sentinel"})
		auth.base = &http.Transport{DialContext: func(context.Context, string, string) (net.Conn, error) { return nil, tc.cause }}
		response, err := client.Post(endpoint, "application/json", nil)
		if response != nil {
			response.Body.Close()
		}
		safe := SafeError(err)
		if ConnectionIssue(safe) != tc.issue || strings.Contains(safe.Error(), "private-sentinel") || !strings.Contains(safe.Error(), "VPN") {
			t.Errorf("expected %s VPN hint, got %v", tc.issue, safe)
		}
	}
}
