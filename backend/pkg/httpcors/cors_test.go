package httpcors

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
)

func TestWrap(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	// nil config returns next unchanged
	h := Wrap(nil, next)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/test", nil))
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Empty(t, rec.Header().Get("Access-Control-Allow-Origin"))

	// configured CORS wraps handler and sets headers
	cfg := &conf.Bootstrap{
		Server: &conf.Server{
			Rest: &conf.Server_REST{
				Cors: &conf.Server_REST_CORS{
					Headers:          []string{"Content-Type", "Authorization"},
					Methods:          []string{"GET", "POST", "OPTIONS"},
					Origins:          []string{"https://example.com"},
					AllowCredentials: true,
				},
			},
		},
	}
	wrapped := Wrap(cfg, next)
	req := httptest.NewRequest(http.MethodOptions, "/test", nil)
	req.Header.Set("Origin", "https://example.com")
	req.Header.Set("Access-Control-Request-Method", "POST")
	rec2 := httptest.NewRecorder()
	wrapped.ServeHTTP(rec2, req)
	assert.Equal(t, "https://example.com", rec2.Header().Get("Access-Control-Allow-Origin"))
	assert.Equal(t, "true", rec2.Header().Get("Access-Control-Allow-Credentials"))
}
