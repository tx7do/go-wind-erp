package auth

import (
	"context"
	"errors"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/grpc"

	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
)

type fakeAuthnClient struct {
	authenticationV1.AuthenticationServiceClient
	resp *authenticationV1.ValidateTokenResponse
	err  error
}

func (f *fakeAuthnClient) ValidateToken(context.Context, *authenticationV1.ValidateTokenRequest, ...grpc.CallOption) (*authenticationV1.ValidateTokenResponse, error) {
	return f.resp, f.err
}

func TestTokenChecker(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	fc := &fakeAuthnClient{resp: &authenticationV1.ValidateTokenResponse{
		IsValid: true,
		Payload: &authenticationV1.UserTokenPayload{UserId: 7},
	}}
	tc := NewTokenChecker(bctx, fc, authenticationV1.ClientType_admin)
	require.NotNil(t, tc)

	ok, payload := tc.IsValidAccessToken(context.Background(), "tok", false)
	assert.True(t, ok)
	assert.Equal(t, int64(7), payload.GetUserId())
	assert.False(t, tc.IsBlockedAccessToken(context.Background(), "tok"))

	fc.resp = &authenticationV1.ValidateTokenResponse{IsValid: false}
	ok, payload = tc.IsValidAccessToken(context.Background(), "tok", true)
	assert.False(t, ok)
	assert.Nil(t, payload)
	assert.True(t, tc.IsBlockedAccessToken(context.Background(), "tok"))

	fc.err = errors.New("rpc fail")
	ok, payload = tc.IsValidAccessToken(context.Background(), "tok", false)
	assert.False(t, ok)
	assert.Nil(t, payload)
	assert.True(t, tc.IsBlockedAccessToken(context.Background(), "tok"))
}
