package logging

import (
	"bytes"
	"context"
	"math/big"
	stdhttp "net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/transport"
	"github.com/go-kratos/kratos/v2/transport/http"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/timestamppb"

	auditV1 "go-wind-erp/api/gen/go/audit/service/v1"
	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
)

func TestUtils_Helpers(t *testing.T) {
	// getRequestId
	assert.Equal(t, "", getRequestId(nil))
	r := httptest.NewRequest(stdhttp.MethodGet, "/test", nil)
	assert.NotEmpty(t, getRequestId(r))
	r.Header.Set(HeaderKeyXFcRequestID, "fc-1")
	assert.Equal(t, "fc-1", getRequestId(r))
	r.Header.Set(HeaderKeyXCorrelationID, "corr-1")
	assert.Equal(t, "corr-1", getRequestId(r))
	r.Header.Set(HeaderKeyXRequestID, "req-1")
	assert.Equal(t, "req-1", getRequestId(r))

	// getClientID
	assert.Equal(t, "", getClientID(nil, nil))
	r2 := httptest.NewRequest(stdhttp.MethodGet, "/test", nil)
	assert.Equal(t, "", getClientID(r2, nil))
	cid := "tok-client"
	assert.Equal(t, "tok-client", getClientID(r2, &authenticationV1.UserTokenPayload{ClientId: &cid}))
	r2.Header.Set(HeaderKeyXClientIP, "hdr-client")
	assert.Equal(t, "hdr-client", getClientID(r2, nil))

	// getStatusCode
	code, reason, ok := getStatusCode(nil)
	assert.Equal(t, int64(200), code)
	assert.Equal(t, "", reason)
	assert.True(t, ok)

	code, reason, ok = getStatusCode(errors.BadRequest("BAD", "msg"))
	assert.Equal(t, int64(400), code)
	assert.Equal(t, "BAD", reason)
	assert.False(t, ok)

	// parseUsernameFromBytes / extractUsernameFromRequest
	u, err := parseUsernameFromBytes([]byte(`{"username":"alice","password":"123"}`))
	require.NoError(t, err)
	assert.Equal(t, "alice", u)
	u, err = parseUsernameFromBytes([]byte(`username=bob&password=123`))
	require.NoError(t, err)
	assert.Equal(t, "bob", u)
	_, err = parseUsernameFromBytes([]byte(`{}`))
	require.Error(t, err)

	_, err = extractUsernameFromRequest(nil)
	require.Error(t, err)
	reqBody := httptest.NewRequest(stdhttp.MethodPost, "/login", bytes.NewBufferString(`{"username":"charlie"}`))
	u, err = extractUsernameFromRequest(reqBody)
	require.NoError(t, err)
	assert.Equal(t, "charlie", u)

	// tokenHash
	assert.Len(t, tokenHash("my-secret-token"), 64)

	// isPrivateIP
	assert.True(t, isPrivateIP("10.0.0.1"))
	assert.True(t, isPrivateIP("172.16.1.1"))
	assert.True(t, isPrivateIP("192.168.1.10"))
	assert.True(t, isPrivateIP("127.0.0.1"))
	assert.True(t, isPrivateIP("169.254.1.1"))
	assert.True(t, isPrivateIP("::1"))
	assert.False(t, isPrivateIP("8.8.8.8"))
	assert.False(t, isPrivateIP("not-an-ip"))

	// detectPlatformFromUA
	assert.Equal(t, PlatformOther, detectPlatformFromUA(""))
	assert.Equal(t, PlatformAndroidApp, detectPlatformFromUA("okhttp/4.9.0"))
	assert.Equal(t, PlatformAndroidApp, detectPlatformFromUA("Mozilla/5.0 Android com.example.app"))
	assert.Equal(t, PlatformiOSApp, detectPlatformFromUA("Mozilla/5.0 (iPhone; CPU iPhone OS 16_0 like Mac OS X)"))
	assert.Equal(t, PlatformDesktopWindows, detectPlatformFromUA("Electron/22.0 Windows NT 10.0"))
	assert.Equal(t, PlatformDesktopMac, detectPlatformFromUA("Electron/22.0 Macintosh"))
	assert.Equal(t, PlatformDesktopLinux, detectPlatformFromUA("Electron/22.0 X11 Linux"))
	assert.Equal(t, PlatformDesktopWindows, detectPlatformFromUA("desktop win"))
	assert.Equal(t, PlatformDesktopMac, detectPlatformFromUA("desktop mac"))
	assert.Equal(t, PlatformDesktopLinux, detectPlatformFromUA("desktop linux"))
	assert.Equal(t, PlatformOther, detectPlatformFromUA("desktop unknown"))
	assert.Equal(t, PlatformWeb, detectPlatformFromUA("Mozilla/5.0 (Windows NT 10.0; Win64; x64) Chrome/120.0"))
	assert.Equal(t, PlatformOther, detectPlatformFromUA("curl/8.0"))

	// encodeDER + ECDSA key pair
	priv, pub, err := generateECDSAKeyPair()
	require.NoError(t, err)
	assert.NotNil(t, priv)
	assert.NotNil(t, pub)
	der, err := encodeDER(big.NewInt(0x80ff), big.NewInt(0x8001))
	require.NoError(t, err)
	assert.Equal(t, byte(0x30), der[0])
}

func TestLoginAndApiAuditLogMiddleware_DirectAndServer(t *testing.T) {
	priv, pub, err := generateECDSAKeyPair()
	require.NoError(t, err)

	op := &options{
		ecPrivateKey:    priv,
		ecPublicKey:     pub,
		loginOperation:  "/auth/Login",
		logoutOperation: "/auth/Logout",
	}

	lmw := NewLoginAuditLogMiddleware(op)
	assert.Equal(t, "LoginAuditLogMiddleware", lmw.Name())
	assert.Equal(t, "", lmw.hashLog(nil))
	assert.Nil(t, lmw.signature(nil))
	assert.Equal(t, int64(0), lmw.computeRiskScore(nil))
	assert.Nil(t, lmw.computeRiskFactors(nil))

	// Nil guards on Handle
	lmw.Handle(context.Background(), nil, nil)
	NewLoginAuditLogMiddleware(nil).Handle(context.Background(), nil, nil)

	la := &auditV1.LoginAuditLog{
		Status:        trans.Ptr(auditV1.LoginAuditLog_FAILED),
		Username:      trans.Ptr("alice"),
		IpAddress:     trans.Ptr("8.8.8.8"),
		MfaStatus:     trans.Ptr("FAILED UNVERIFIED"),
		FailureReason: trans.Ptr("incorrect password and mfa"),
		CreatedAt:     timestamppb.Now(),
	}
	score := lmw.computeRiskScore(la)
	assert.Greater(t, score, int64(50))
	assert.Equal(t, auditV1.LoginAuditLog_LOW, lmw.levelFromScore(10))
	assert.Equal(t, auditV1.LoginAuditLog_MEDIUM, lmw.levelFromScore(50))
	assert.Equal(t, auditV1.LoginAuditLog_HIGH, lmw.levelFromScore(80))

	la.RiskScore = trans.Ptr(uint32(80))
	factors := lmw.computeRiskFactors(la)
	assert.Contains(t, factors, RiskFactorFailedLogin)
	assert.Contains(t, factors, RiskFactorUnknownUser)
	assert.Contains(t, factors, RiskFactorExternalIP)
	assert.Contains(t, factors, RiskFactorPasswordFailure)
	assert.Contains(t, factors, RiskFactorMfaFailed)
	assert.Contains(t, factors, RiskFactorMfaUnverified)
	assert.Contains(t, factors, RiskFactorHighRiskScore)

	la2 := &auditV1.LoginAuditLog{
		Status:    trans.Ptr(auditV1.LoginAuditLog_SUCCESS),
		IpAddress: trans.Ptr("10.0.0.1"),
		RiskScore: trans.Ptr(uint32(10)),
	}
	factors2 := lmw.computeRiskFactors(la2)
	assert.Contains(t, factors2, RiskFactorAnonymousLogin)
	assert.Contains(t, factors2, RiskFactorInternalIP)
	assert.Contains(t, factors2, RiskFactorLowRiskScore)

	la3 := &auditV1.LoginAuditLog{
		RiskScore: trans.Ptr(uint32(40)),
	}
	assert.Contains(t, lmw.computeRiskFactors(la3), RiskFactorMediumRiskScore)
	assert.Contains(t, lmw.computeRiskFactors(la3), RiskFactorIpMissing)

	h := lmw.hashLog(la)
	assert.Len(t, h, 64)
	la.LogHash = trans.Ptr(h)
	assert.NotEmpty(t, lmw.signature(la))

	// ApiAuditLogMiddleware signature
	amw := NewApiAuditLogMiddleware(op)
	assert.Nil(t, amw.signature(nil))
	apiLog := &auditV1.ApiAuditLog{
		HttpMethod: trans.Ptr("POST"),
		Path:       trans.Ptr("/v1/items"),
		CreatedAt:  timestamppb.Now(),
	}
	apiLog.LogHash = trans.Ptr(amw.hashLog(apiLog))
	assert.NotEmpty(t, amw.signature(apiLog))

	// Test Server middleware end-to-end with Kratos http server
	var apiLogged, loginLogged bool
	srvMW := Server(
		WithLoginOperation("/auth/Login"),
		WithLogoutOperation("/auth/Logout"),
		WithWriteApiLogFunc(func(_ context.Context, _ *auditV1.ApiAuditLog) error {
			apiLogged = true
			return nil
		}),
		WithWriteLoginLogFunc(func(_ context.Context, _ *auditV1.LoginAuditLog) error {
			loginLogged = true
			return nil
		}),
	)

	srv := http.NewServer(http.Middleware(srvMW))
	r := srv.Route("/")
	r.POST("/auth/Login", func(c http.Context) error {
		http.SetOperation(c, "/auth/Login")
		h := c.Middleware(func(ctx context.Context, req interface{}) (interface{}, error) {
			return "ok", nil
		})
		_, err := h(c, nil)
		return err
	})
	r.GET("/v1/ping", func(c http.Context) error {
		http.SetOperation(c, "/v1/ping")
		h := c.Middleware(func(ctx context.Context, req interface{}) (interface{}, error) {
			return "pong", nil
		})
		_, err := h(c, nil)
		return err
	})

	reqLogin := httptest.NewRequest(stdhttp.MethodPost, "/auth/Login", bytes.NewBufferString(`{"username":"admin"}`))
	reqLogin.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Chrome/120.0")
	reqLogin.Header.Set("Authorization", "Bearer invalid.jwt.token")
	srv.ServeHTTP(httptest.NewRecorder(), reqLogin)
	assert.True(t, loginLogged)

	reqPing := httptest.NewRequest(stdhttp.MethodGet, "/v1/ping", nil)
	reqPing.Header.Set("User-Agent", "Mozilla/5.0 (iPhone; CPU iPhone OS 16_0)")
	srv.ServeHTTP(httptest.NewRecorder(), reqPing)
	assert.True(t, apiLogged)

	// Non-HTTP transport context should still pass through
	handler := srvMW(func(ctx context.Context, req interface{}) (interface{}, error) {
		return "raw", nil
	})
	out, err := handler(transport.NewServerContext(context.Background(), nil), "in")
	require.NoError(t, err)
	assert.Equal(t, "raw", out)
}
