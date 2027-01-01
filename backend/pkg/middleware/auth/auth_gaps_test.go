package auth

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	authz "github.com/tx7do/kratos-authz/middleware"

	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
)

func TestFromContext_Missing(t *testing.T) {
	p, err := FromContext(context.Background())
	assert.Nil(t, p)
	assert.ErrorIs(t, err, ErrMissingJwtToken)
}

func TestOptionSettersAndComposedChecker(t *testing.T) {
	var o options
	WithEnableCheckRefreshTokenExpiration(true)(&o)
	WithEnableCheckScopes(true)(&o)
	WithInjectOperatorId(true)(&o)
	WithInjectTenantId(true)(&o)
	WithInjectEnt(false)(&o)
	WithInjectMetadata(false)(&o)
	WithEnableAuthority(true)(&o)
	WithLogger(log.DefaultLogger)(&o)

	assert.True(t, o.enableCheckRefreshTokenExpiration)
	assert.True(t, o.enableCheckScopes)
	assert.True(t, o.injectOperatorId)
	assert.True(t, o.injectTenantId)
	assert.False(t, o.injectEnt)
	assert.False(t, o.injectMetadata)
	assert.True(t, o.enableAuthz)
	assert.NotNil(t, o.log)

	// Default nil funcs on composedChecker
	c := NewAccessTokenCheckerFromFuncs(nil, nil)
	valid, payload := c.IsValidAccessToken(context.Background(), "tok", false)
	assert.True(t, valid)
	assert.Nil(t, payload)
	assert.False(t, c.IsBlockedAccessToken(context.Background(), "tok"))

	// Explicit funcs via option
	var o2 options
	want := &authenticationV1.UserTokenPayload{UserId: 99}
	WithAccessTokenCheckerFromFuncs(
		func(_ context.Context, _ string, _ bool) (bool, *authenticationV1.UserTokenPayload) {
			return true, want
		},
		func(_ context.Context, _ string) bool { return true },
	)(&o2)
	valid, payload = o2.accessTokenChecker.IsValidAccessToken(context.Background(), "tok", true)
	assert.True(t, valid)
	assert.Equal(t, want, payload)
	assert.True(t, o2.accessTokenChecker.IsBlockedAccessToken(context.Background(), "tok"))
}

func TestSetRequestIDsAndProcessAuthz(t *testing.T) {
	payload := &authenticationV1.UserTokenPayload{
		UserId:   77,
		TenantId: trans.Ptr(int64(3)),
		Roles:    []string{"admin"},
	}
	assert.ErrorIs(t, setRequestOperationId(nil, payload), ErrInvalidRequest)
	assert.ErrorIs(t, setRequestTenantId(nil, payload), ErrInvalidRequest)

	req := &struct{ OperatorId *int64 }{}
	require.NoError(t, setRequestOperationId(req, payload))
	require.NotNil(t, req.OperatorId)
	assert.Equal(t, int64(77), *req.OperatorId)

	// Non-matching field is a safe no-op
	require.NoError(t, setRequestTenantId(&struct{}{}, payload))

	ft := &fakeTransporter{hdr: fakeHeader{}, op: "/erp.Test/Run"}
	ctx, err := processAuthz(context.Background(), ft, payload)
	require.NoError(t, err)
	claims, ok := authz.FromContext(ctx)
	require.True(t, ok)
	assert.Equal(t, []string{"admin"}, *claims.Subjects)
	assert.Equal(t, "/erp.Test/Run", string(*claims.Resource))
}

func TestServer_WithAuthzAndInjectOperatorId(t *testing.T) {
	payload := &authenticationV1.UserTokenPayload{
		UserId:   55,
		TenantId: trans.Ptr(int64(2)),
		Roles:    []string{"operator"},
	}
	req := &struct{ OperatorId *int64 }{}
	mw := Server(
		WithEnableAuthority(true),
		WithInjectOperatorId(true),
		WithInjectTenantId(true),
		WithInjectEnt(false),
		WithInjectMetadata(false),
		WithAccessTokenChecker(stubTokenChecker{valid: true, payload: payload}),
	)
	_, err := mw(func(ctx context.Context, _ any) (any, error) {
		claims, ok := authz.FromContext(ctx)
		require.True(t, ok)
		assert.Equal(t, []string{"operator"}, *claims.Subjects)
		return "ok", nil
	})(newTransportCtx("Bearer t"), req)
	require.NoError(t, err)
	require.NotNil(t, req.OperatorId)
	assert.Equal(t, int64(55), *req.OperatorId)
}
