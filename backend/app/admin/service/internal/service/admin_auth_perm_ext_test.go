package service

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/captcha"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"

	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
	"go-wind-erp/pkg/middleware/auth"
)

type fakeAdminAuthnClient struct {
	authenticationV1.AuthenticationServiceClient
}

func (fakeAdminAuthnClient) Login(context.Context, *authenticationV1.LoginRequest, ...grpc.CallOption) (*authenticationV1.LoginResponse, error) {
	return &authenticationV1.LoginResponse{AccessToken: "acc", RefreshToken: trans.Ptr("ref")}, nil
}
func (fakeAdminAuthnClient) Logout(context.Context, *authenticationV1.LogoutRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (fakeAdminAuthnClient) RefreshToken(context.Context, *authenticationV1.LoginRequest, ...grpc.CallOption) (*authenticationV1.LoginResponse, error) {
	return &authenticationV1.LoginResponse{AccessToken: "acc2", RefreshToken: trans.Ptr("ref2")}, nil
}

func TestAdminAuthenticationService_CaptchaAndLogin(t *testing.T) {
	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer rdb.Close()

	capCli := captcha.NewCaptcha(rdb, captcha.WithDriverType(captcha.DriverString), captcha.WithExpire(time.Minute), captcha.WithStringCount(4))
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)

	svc := NewAuthenticationService(bctx, fakeAdminAuthnClient{}, capCli, nil)
	require.NotNil(t, svc)

	// GenerateCaptcha
	gen, err := svc.GenerateCaptcha(context.Background(), &emptypb.Empty{})
	require.NoError(t, err)
	assert.NotEmpty(t, gen.GetCaptchaId())

	// VerifyCaptcha invalid
	vr, err := svc.VerifyCaptcha(context.Background(), &authenticationV1.VerifyCaptchaRequest{
		CaptchaId: gen.GetCaptchaId(),
		UserInput: "WRONG",
	})
	_ = vr
	_ = err

	// verifyLoginCaptcha without rateLimiter fails open (progressive captcha)
	assert.NoError(t, svc.verifyLoginCaptcha(context.Background(), "127.0.0.1", "0:admin"))

	// verifyLoginCaptcha with nil captchaClient fails open
	svcNoCap := NewAuthenticationService(bctx, fakeAdminAuthnClient{}, nil, nil)
	assert.NoError(t, svcNoCap.verifyLoginCaptcha(context.Background(), "127.0.0.1", "0:admin"))

	// Login with nil captchaClient succeeds
	resp, err := svcNoCap.Login(context.Background(), &authenticationV1.LoginRequest{
		GrantType: authenticationV1.GrantType_password,
	})
	require.NoError(t, err)
	assert.Equal(t, "acc", resp.GetAccessToken())

	// RefreshToken
	authCtx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 1, TenantId: trans.Ptr(int64(1))})
	refResp, err := svcNoCap.RefreshToken(authCtx, &authenticationV1.LoginRequest{
		GrantType: authenticationV1.GrantType_refresh_token,
	})
	require.NoError(t, err)
	assert.Equal(t, "acc2", refResp.GetAccessToken())

	// Logout
	_, _ = svcNoCap.Logout(authCtx, &emptypb.Empty{})
}
