package server

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
)

type stubTokenChecker struct{ valid bool }

func (c stubTokenChecker) IsValidAccessToken(_ context.Context, _ string, _ bool) (bool, *authenticationV1.UserTokenPayload) {
	return c.valid, nil
}
func (c stubTokenChecker) IsBlockedAccessToken(_ context.Context, _ string) bool { return false }

func TestRequestBodyGuard_AndUploadGuard(t *testing.T) {
	okHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, err := io.ReadAll(r.Body)
		if isMaxBytesError(err) {
			http.Error(w, "too large", http.StatusRequestEntityTooLarge)
			return
		}
		w.WriteHeader(http.StatusOK)
	})

	// uploadBodyGuard rejects oversized Content-Length for multipart and JSON
	h := uploadBodyGuard()(okHandler)
	req := httptest.NewRequest(http.MethodPost, "/upload", nil)
	req.Header.Set("Content-Type", "multipart/form-data; boundary=x")
	req.ContentLength = maxUploadBody + 1
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusRequestEntityTooLarge, rec.Code)

	req = httptest.NewRequest(http.MethodPost, "/upload", bytes.NewReader([]byte("ok")))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)

	// uploadBodyGuardWith enforces small limit on chunked read
	small := uploadBodyGuardWith(func(_ *http.Request) int64 { return 4 })(okHandler)
	req = httptest.NewRequest(http.MethodPost, "/upload", bytes.NewReader([]byte("0123456789")))
	req.ContentLength = -1
	rec = httptest.NewRecorder()
	small.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusRequestEntityTooLarge, rec.Code)

	// requestBodyGuard with nil checker
	h = requestBodyGuard(nil)(okHandler)
	req = httptest.NewRequest(http.MethodPost, "/wh", bytes.NewReader([]byte("hi")))
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)

	// requestBodyGuard with checker: > maxRequestBody -> 413
	h = requestBodyGuard(stubTokenChecker{valid: true})(okHandler)
	req = httptest.NewRequest(http.MethodPost, "/api", nil)
	req.ContentLength = maxRequestBody + 1
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusRequestEntityTooLarge, rec.Code)

	// > maxUnauthenticatedBody without valid token -> 401
	req = httptest.NewRequest(http.MethodPost, "/api", nil)
	req.ContentLength = maxUnauthenticatedBody + 1
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusUnauthorized, rec.Code)

	// > maxUnauthenticatedBody with valid Bearer token -> 200
	req = httptest.NewRequest(http.MethodPost, "/api", bytes.NewReader([]byte("ok")))
	req.ContentLength = maxUnauthenticatedBody + 1
	req.Header.Set("Authorization", "Bearer valid-token")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)

	// Chunked with valid Bearer token -> 200
	req = httptest.NewRequest(http.MethodPost, "/api", bytes.NewReader([]byte("ok")))
	req.ContentLength = -1
	req.Header.Set("Authorization", "bearer valid-token")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)

	// Helper coverage
	assert.False(t, hasValidAccessToken(httptest.NewRequest(http.MethodGet, "/", nil), nil))
	assert.False(t, hasValidAccessToken(httptest.NewRequest(http.MethodGet, "/", nil), stubTokenChecker{valid: true}))
	assert.Equal(t, "", bearerToken(httptest.NewRequest(http.MethodGet, "/", nil)))
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Basic abc")
	assert.Equal(t, "", bearerToken(req))
	require.False(t, isMaxBytesError(nil))
}
