package logging

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetClientRealIP(t *testing.T) {
	assert.Equal(t, "", getClientRealIP(nil))

	req := &http.Request{Header: http.Header{}, RemoteAddr: "1.2.3.4:5678"}
	assert.Equal(t, "1.2.3.4", getClientRealIP(req))

	req.Header.Set(HeaderKeyXRealIP, "9.9.9.9")
	assert.Equal(t, "9.9.9.9", getClientRealIP(req))

	req.Header.Set(HeaderKeyXForwardedFor, "bad, 8.8.4.4, 9.9.9.9")
	assert.Equal(t, "8.8.4.4", getClientRealIP(req))
}

func TestGetIPFromRemoteAddr_Extra(t *testing.T) {
	assert.Equal(t, "10.0.0.1", getIPFromRemoteAddr("10.0.0.1:8080"))
	assert.Equal(t, "10.0.0.2", getIPFromRemoteAddr("10.0.0.2"))
	assert.Equal(t, "", getIPFromRemoteAddr("not-an-ip"))
	assert.Equal(t, "::1", getIPFromRemoteAddr("[::1]:8080"))
}
