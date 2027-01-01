package netutil

import (
	"bytes"
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateURL(t *testing.T) {
	u, err := ValidateURL("https://example.com/file.png")
	require.NoError(t, err)
	assert.Equal(t, "https", u.Scheme)
	assert.Equal(t, "example.com", u.Host)

	for _, bad := range []string{
		"",
		"ftp://example.com/a",
		"file:///etc/passwd",
		"http://",
		"http://user:pass@example.com/",
	} {
		_, err := ValidateURL(bad)
		assert.Error(t, err, "expected error for %q", bad)
	}
}

func TestSafeHTTPClientBlocksLoopback(t *testing.T) {
	client := SafeHTTPClient()
	_, err := client.Get("http://127.0.0.1:1/secret")
	assert.Error(t, err)
}

func TestSafeHTTPClient(t *testing.T) {
	client := SafeHTTPClient()
	require.NotNil(t, client)
	assert.Equal(t, safeHTTPTimeout, client.Timeout)
	require.NotNil(t, client.Transport)
}

func TestLimitReader(t *testing.T) {
	small := []byte("hello world")
	got, err := io.ReadAll(LimitReader(bytes.NewReader(small)))
	require.NoError(t, err)
	assert.Equal(t, small, got)
}
