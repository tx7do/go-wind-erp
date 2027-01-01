package service

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"

	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
	"go-wind-erp/pkg/middleware/auth"
)

type stubAuthClient struct {
	authenticationV1.AuthenticationServiceClient
	loginReq  *authenticationV1.LoginRequest
	logoutReq *authenticationV1.LogoutRequest
}

func (s *stubAuthClient) Login(_ context.Context, req *authenticationV1.LoginRequest, _ ...grpc.CallOption) (*authenticationV1.LoginResponse, error) {
	s.loginReq = req
	return &authenticationV1.LoginResponse{AccessToken: "tok"}, nil
}
func (s *stubAuthClient) Logout(_ context.Context, req *authenticationV1.LogoutRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	s.logoutReq = req
	return &emptypb.Empty{}, nil
}
func (s *stubAuthClient) RefreshToken(_ context.Context, req *authenticationV1.LoginRequest, _ ...grpc.CallOption) (*authenticationV1.LoginResponse, error) {
	s.loginReq = req
	return &authenticationV1.LoginResponse{AccessToken: "new-tok"}, nil
}

func TestAuthenticationService(t *testing.T) {
	ac := &stubAuthClient{}
	svc := &AuthenticationService{
		log:                         log.NewHelper(log.DefaultLogger),
		authenticationServiceClient: ac,
	}

	// Nil rejected
	_, err := svc.Login(context.Background(), nil)
	assert.Error(t, err)
	_, err = svc.RefreshToken(context.Background(), nil)
	assert.Error(t, err)

	// Password login with nil captchaClient fails open and sets clientType=admin
	resp, err := svc.Login(context.Background(), &authenticationV1.LoginRequest{
		GrantType: authenticationV1.GrantType_password,
	})
	require.NoError(t, err)
	assert.Equal(t, "tok", resp.GetAccessToken())
	assert.Equal(t, authenticationV1.ClientType_admin, ac.loginReq.GetClientType())

	// Refresh token login requires auth context and copies jti + user_id
	_, err = svc.Login(context.Background(), &authenticationV1.LoginRequest{
		GrantType: authenticationV1.GrantType_refresh_token,
	})
	assert.Error(t, err)

	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId: 7,
		Jti:    trans.Ptr("jti-123"),
	})
	_, err = svc.Login(ctx, &authenticationV1.LoginRequest{
		GrantType: authenticationV1.GrantType_refresh_token,
	})
	require.NoError(t, err)
	assert.Equal(t, int64(7), ac.loginReq.GetUserId())
	assert.Equal(t, "jti-123", ac.loginReq.GetJti())

	// Logout
	_, err = svc.Logout(context.Background(), &emptypb.Empty{})
	assert.Error(t, err)
	_, err = svc.Logout(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	assert.Equal(t, int64(7), ac.logoutReq.GetUserId())
	assert.Equal(t, authenticationV1.ClientType_admin, ac.logoutReq.GetClientType())

	// RefreshToken endpoint
	_, err = svc.RefreshToken(context.Background(), &authenticationV1.LoginRequest{})
	assert.Error(t, err)
	resp, err = svc.RefreshToken(ctx, &authenticationV1.LoginRequest{})
	require.NoError(t, err)
	assert.Equal(t, "new-tok", resp.GetAccessToken())
}
