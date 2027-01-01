package netutil

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"time"

	gnetutil "github.com/tx7do/go-utils/netutil"
)

const (
	// safeHTTPTimeout is the total deadline for a single outbound HTTP fetch.
	safeHTTPTimeout = 30 * time.Second
	// safeHTTPMaxBodySize caps the response body to prevent memory exhaustion
	// when a remote server streams an unexpectedly large payload.
	safeHTTPMaxBodySize = 10 << 20 // 10 MiB
)

// safeTransport returns an http.Transport whose DialContext resolves the
// hostname and rejects the connection if any resolved IP is internal or
// reserved via go-utils/netutil.IsBlockedIPAddr (DNS-rebinding mitigation).
func safeTransport() *http.Transport {
	dialer := &net.Dialer{
		Timeout: 10 * time.Second,
	}
	return &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			host, _, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}
			ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
			if err != nil {
				return nil, err
			}
			for _, ipAddr := range ips {
				if gnetutil.IsBlockedIPAddr(ipAddr.IP) {
					return nil, fmt.Errorf("connection to internal/reserved IP blocked: %s", ipAddr.IP)
				}
			}
			return dialer.DialContext(ctx, network, addr)
		},
		MaxIdleConns:          10,
		IdleConnTimeout:       30 * time.Second,
		ResponseHeaderTimeout: 10 * time.Second,
	}
}

// SafeHTTPClient returns an *http.Client configured with a bounded timeout
// and a transport that blocks connections to internal/reserved IP addresses.
// Callers should still validate the URL scheme via ValidateURL before use.
func SafeHTTPClient() *http.Client {
	return &http.Client{
		Timeout:   safeHTTPTimeout,
		Transport: safeTransport(),
	}
}

// ValidateURL delegates to github.com/tx7do/go-utils/netutil.ValidateURL.
func ValidateURL(rawURL string) (*url.URL, error) {
	return gnetutil.ValidateURL(rawURL)
}

// LimitReader wraps r with the maximum response body size to prevent memory
// exhaustion from unbounded remote payloads.
func LimitReader(r io.Reader) io.Reader {
	return io.LimitReader(r, safeHTTPMaxBodySize)
}
