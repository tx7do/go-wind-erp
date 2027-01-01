package auth

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/transport"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"

	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
)

type fakeHeader map[string]string

func (h fakeHeader) Get(key string) string { return h[key] }
func (h fakeHeader) Set(key, value string) { h[key] = value }
func (h fakeHeader) Add(key, value string) { h[key] = value }
func (h fakeHeader) Keys() []string {
	keys := make([]string, 0, len(h))
	for k := range h {
		keys = append(keys, k)
	}
	return keys
}
func (h fakeHeader) Values(key string) []string {
	if v, ok := h[key]; ok {
		return []string{v}
	}
	return nil
}

type fakeTransporter struct {
	hdr fakeHeader
	op  string
}

func (t *fakeTransporter) Kind() transport.Kind            { return transport.KindHTTP }
func (t *fakeTransporter) Endpoint() string                { return "fake://auth-test" }
func (t *fakeTransporter) Operation() string               { return t.op }
func (t *fakeTransporter) RequestHeader() transport.Header { return t.hdr }
func (t *fakeTransporter) ReplyHeader() transport.Header   { return t.hdr }

func newTransportCtx(authHeader string) context.Context {
	ft := &fakeTransporter{hdr: fakeHeader{}, op: "/fake.Test/Op"}
	if authHeader != "" {
		ft.hdr.Set("Authorization", authHeader)
	}
	return transport.NewServerContext(context.Background(), ft)
}

type stubTokenChecker struct {
	valid   bool
	payload *authenticationV1.UserTokenPayload
}

func (s stubTokenChecker) IsValidAccessToken(_ context.Context, _ string, _ bool) (bool, *authenticationV1.UserTokenPayload) {
	return s.valid, s.payload
}

func (s stubTokenChecker) IsBlockedAccessToken(_ context.Context, _ string) bool {
	return false
}

func TestServer_RejectPaths(t *testing.T) {
	noop := func(ctx context.Context, req any) (any, error) { return "ok", nil }

	t.Run("missing transport", func(t *testing.T) {
		_, err := Server(WithEnableAuthority(false))(noop)(context.Background(), nil)
		assert.ErrorIs(t, err, ErrWrongContext)
	})

	t.Run("missing bearer token", func(t *testing.T) {
		_, err := Server(WithEnableAuthority(false))(noop)(newTransportCtx(""), nil)
		assert.ErrorIs(t, err, ErrMissingBearerToken)
	})

	t.Run("checker not configured", func(t *testing.T) {
		_, err := Server(WithEnableAuthority(false))(noop)(newTransportCtx("Bearer abc"), nil)
		assert.ErrorIs(t, err, ErrAccessTokenCheckerNotConfigured)
	})

	t.Run("expired token", func(t *testing.T) {
		_, err := Server(
			WithEnableAuthority(false),
			WithAccessTokenChecker(stubTokenChecker{valid: false}),
		)(noop)(newTransportCtx("Bearer abc"), nil)
		assert.ErrorIs(t, err, ErrAccessTokenExpired)
	})
}

func TestServer_ValidTokenInjectsContextAndViewer(t *testing.T) {
	payload := &authenticationV1.UserTokenPayload{
		UserId:    42,
		TenantId:  trans.Ptr(int64(7)),
		OrgUnitId: trans.Ptr(int64(9)),
	}
	var gotPayload *authenticationV1.UserTokenPayload
	var gotViewer viewer.Context

	mw := Server(
		WithEnableAuthority(false),
		WithInjectEnt(true),
		WithInjectMetadata(true),
		WithAccessTokenChecker(stubTokenChecker{valid: true, payload: payload}),
	)
	resp, err := mw(func(ctx context.Context, req any) (any, error) {
		p, err := FromContext(ctx)
		require.NoError(t, err)
		gotPayload = p
		v, ok := viewer.FromContext(ctx)
		require.True(t, ok)
		gotViewer = v
		return "ok", nil
	})(newTransportCtx("Bearer good-token"), nil)

	require.NoError(t, err)
	assert.Equal(t, "ok", resp)
	assert.Equal(t, int64(42), gotPayload.GetUserId())
	assert.Equal(t, int64(7), gotViewer.TenantID())
	assert.Equal(t, int64(9), gotViewer.OrgUnitID())
}
