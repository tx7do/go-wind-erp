package service

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/transport"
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
	"go-wind-erp/app/admin/service/internal/data"
	"go-wind-erp/pkg/middleware/auth"
)

type fakeHeaderCarrier struct{ http.Header }

func (f fakeHeaderCarrier) Get(key string) string        { return f.Header.Get(key) }
func (f fakeHeaderCarrier) Set(key, value string)        { f.Header.Set(key, value) }
func (f fakeHeaderCarrier) Add(key, value string)        { f.Header.Add(key, value) }
func (f fakeHeaderCarrier) Keys() []string               { return nil }
func (f fakeHeaderCarrier) Values(key string) []string   { return f.Header.Values(key) }

type fakeTransporter struct {
	hdr http.Header
}

func (f *fakeTransporter) Kind() transport.Kind            { return transport.KindHTTP }
func (f *fakeTransporter) Endpoint() string                { return "" }
func (f *fakeTransporter) Operation() string               { return "" }
func (f *fakeTransporter) RequestHeader() transport.Header { return fakeHeaderCarrier{f.hdr} }
func (f *fakeTransporter) ReplyHeader() transport.Header   { return fakeHeaderCarrier{http.Header{}} }
func (f *fakeTransporter) PathTemplate() string            { return "" }
func (f *fakeTransporter) Request() *http.Request {
	req, _ := http.NewRequest(http.MethodPost, "/admin/v1/login", nil)
	req.Header = f.hdr.Clone()
	return req
}

func ctxWithHTTPHeader(hdr http.Header) context.Context {
	return transport.NewServerContext(context.Background(), &fakeTransporter{hdr: hdr})
}

type stubAuthClient struct {
	authenticationV1.AuthenticationServiceClient
	loginReq  *authenticationV1.LoginRequest
	loginErr  error
	logoutReq *authenticationV1.LogoutRequest
}

func (s *stubAuthClient) Login(_ context.Context, req *authenticationV1.LoginRequest, _ ...grpc.CallOption) (*authenticationV1.LoginResponse, error) {
	s.loginReq = req
	if s.loginErr != nil {
		return nil, s.loginErr
	}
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

	// Non-password grant passes through
	_, err = svc.Login(context.Background(), &authenticationV1.LoginRequest{
		GrantType: authenticationV1.GrantType_client_credentials,
	})
	require.NoError(t, err)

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

func TestAuthenticationService_ProgressiveCaptchaAndRateLimit(t *testing.T) {
	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()

	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer rdb.Close()

	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	lim := data.NewLoginRateLimiter(bctx, rdb)
	capCli := captcha.NewCaptcha(rdb, captcha.WithDriverType(captcha.DriverString), captcha.WithExpire(time.Minute), captcha.WithStringCount(4))
	ac := &stubAuthClient{}
	svc := NewAuthenticationService(bctx, ac, capCli, lim)

	req := &authenticationV1.LoginRequest{
		GrantType:  authenticationV1.GrantType_password,
		Identifier: &authenticationV1.LoginRequest_Username{Username: "Alice"},
		TenantCode: trans.Ptr("Super"),
	}

	// 1. normalizeLimiterUsername strips CR/LF and lowercases
	assert.Equal(t, "0:admin", normalizeLimiterUsername("", " Admin\r\n"))
	assert.Equal(t, "super:alice", normalizeLimiterUsername("Super", "Alice"))

	// 2. First attempt with invalid password increments limiter and returns error
	ac.loginErr = authenticationV1.ErrorInvalidPassword("bad password")
	_, err = svc.Login(context.Background(), req)
	assert.Error(t, err)

	// 3. Second attempt now requires captcha (missing header -> CAPTCHA_REQUIRED)
	_, err = svc.Login(context.Background(), req)
	require.Error(t, err)
	assert.Equal(t, "CAPTCHA_REQUIRED", errors.FromError(err).GetReason())

	// 4. Empty captcha header values -> CAPTCHA_REQUIRED
	_, err = svc.Login(ctxWithHTTPHeader(http.Header{}), req)
	require.Error(t, err)
	assert.Equal(t, "CAPTCHA_REQUIRED", errors.FromError(err).GetReason())

	// 5. Invalid captcha value -> CAPTCHA_INVALID
	badHdr := http.Header{}
	badHdr.Set(headerCaptchaID, "cid-1")
	badHdr.Set(headerCaptchaValue, "WRONG")
	_, err = svc.Login(ctxWithHTTPHeader(badHdr), req)
	require.Error(t, err)
	assert.Equal(t, "CAPTCHA_INVALID", errors.FromError(err).GetReason())

	// 6. Valid captcha passes gate; invalid tenant error normalized to INVALID_TENANT
	require.NoError(t, capCli.Save(context.Background(), "cid-ok", "1234"))
	okHdr := http.Header{}
	okHdr.Set(headerCaptchaID, "cid-ok")
	okHdr.Set(headerCaptchaValue, "1234")
	ac.loginErr = authenticationV1.ErrorBadRequest("invalid tenant")
	_, err = svc.Login(ctxWithHTTPHeader(okHdr), req)
	require.Error(t, err)
	assert.Equal(t, "INVALID_TENANT", errors.FromError(err).GetReason())

	// 7. Reset clears limiter, login succeeds cleanly
	lim.Reset(context.Background(), "", normalizeLimiterUsername("Super", "Alice"))
	ac.loginErr = nil
	resp, err := svc.Login(context.Background(), req)
	require.NoError(t, err)
	assert.Equal(t, "tok", resp.GetAccessToken())

	// 8. Exhaust attempts -> 429 TOO_MANY_ATTEMPTS
	for i := 0; i < 6; i++ {
		_, _, _, _ = lim.CheckAndIncr(context.Background(), "", normalizeLimiterUsername("Super", "Alice"))
	}
	_, err = svc.Login(context.Background(), req)
	require.Error(t, err)
	assert.Equal(t, "TOO_MANY_ATTEMPTS", errors.FromError(err).GetReason())
}
