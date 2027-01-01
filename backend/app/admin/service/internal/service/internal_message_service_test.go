package service

import (
	"context"
	"net/http"
	"net/url"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"

	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
)

type stubAuthValidateClient struct {
	authenticationV1.AuthenticationServiceClient
	resp *authenticationV1.ValidateTokenResponse
	err  error
}

func (s *stubAuthValidateClient) ValidateToken(_ context.Context, _ *authenticationV1.ValidateTokenRequest, _ ...grpc.CallOption) (*authenticationV1.ValidateTokenResponse, error) {
	return s.resp, s.err
}

func TestInternalMessageService_HandleAuthorize(t *testing.T) {
	t.Run("blocked token rejected", func(t *testing.T) {
		svc := &InternalMessageService{
			log:                         log.NewHelper(log.DefaultLogger),
			authenticationServiceClient: &stubAuthValidateClient{resp: &authenticationV1.ValidateTokenResponse{IsBlocked: true}},
		}
		assert.Error(t, svc.HandleAuthorize(&http.Request{URL: &url.URL{RawQuery: "stream=tok"}}, "tok"))
	})

	t.Run("invalid token rejected", func(t *testing.T) {
		svc := &InternalMessageService{
			log:                         log.NewHelper(log.DefaultLogger),
			authenticationServiceClient: &stubAuthValidateClient{resp: &authenticationV1.ValidateTokenResponse{IsValid: false}},
		}
		assert.Error(t, svc.HandleAuthorize(&http.Request{URL: &url.URL{RawQuery: "stream=tok"}}, "tok"))
	})

	t.Run("stream token mismatch rejected", func(t *testing.T) {
		svc := &InternalMessageService{
			log:                         log.NewHelper(log.DefaultLogger),
			authenticationServiceClient: &stubAuthValidateClient{resp: &authenticationV1.ValidateTokenResponse{IsValid: true}},
		}
		assert.Error(t, svc.HandleAuthorize(nil, "tok"))
		assert.Error(t, svc.HandleAuthorize(&http.Request{URL: &url.URL{RawQuery: "stream=other"}}, "tok"))
	})

	t.Run("matching stream and valid token allowed", func(t *testing.T) {
		svc := &InternalMessageService{
			log:                         log.NewHelper(log.DefaultLogger),
			authenticationServiceClient: &stubAuthValidateClient{resp: &authenticationV1.ValidateTokenResponse{IsValid: true, Payload: &authenticationV1.UserTokenPayload{UserId: 9}}},
		}
		require.NoError(t, svc.HandleAuthorize(&http.Request{URL: &url.URL{RawQuery: "stream=tok123"}}, "tok123"))
	})
}

func TestHashToken(t *testing.T) {
	h := hashToken("secret-token")
	assert.Len(t, h, 16)
	assert.Equal(t, h, hashToken("secret-token"))
	assert.NotEqual(t, h, hashToken("other-token"))
}
