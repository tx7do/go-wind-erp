package service

import (
	"context"
	"strings"

	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/tx7do/go-utils/captcha"
	"github.com/tx7do/go-utils/netutil"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/protobuf/types/known/emptypb"

	adminV1 "go-wind-erp/api/gen/go/admin/service/v1"
	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"

	"go-wind-erp/app/admin/service/internal/data"
	"go-wind-erp/pkg/middleware/auth"
)

// 验证码相关请求头（H5：登录验证码，通过 header 传递以避免改动 proto 与前端生成代码）。
const (
	headerCaptchaID    = "X-Captcha-Id"
	headerCaptchaValue = "X-Captcha-Value"
)

// CaptchaEnabled 控制登录是否启用验证码校验（渐进式闸门的总开关）。
const CaptchaEnabled = true

// captchaRequiredThreshold 渐进式验证码阈值（自 go-wind-admin 基座同步）：
// 同一 ip+用户名 的登录失败计数达到该值后，后续登录强制验证码。
const captchaRequiredThreshold = 1

type AuthenticationService struct {
	adminV1.AuthenticationServiceHTTPServer

	log *log.Helper

	authenticationServiceClient authenticationV1.AuthenticationServiceClient

	captchaClient *captcha.Captcha

	rateLimiter *data.LoginRateLimiter
}

func NewAuthenticationService(
	ctx *bootstrap.Context,
	authenticationServiceClient authenticationV1.AuthenticationServiceClient,
	captchaClient *captcha.Captcha,
	rateLimiter *data.LoginRateLimiter,
) *AuthenticationService {
	return &AuthenticationService{
		log:                         log.NewHelper(log.With(ctx.GetLogger(), "module", "user/service/admin-service")),
		authenticationServiceClient: authenticationServiceClient,
		captchaClient:               captchaClient,
		rateLimiter:                 rateLimiter,
	}
}

// verifyLoginCaptcha 渐进式校验登录请求携带的验证码。
// 仅当同一 ip+用户名的登录失败计数达到 captchaRequiredThreshold 时强制；
// 未达阈值时不校验也不消费验证码。
func (s *AuthenticationService) verifyLoginCaptcha(ctx context.Context, clientIP, username string) error {
	if !CaptchaEnabled {
		return nil
	}
	if s.captchaClient == nil {
		return nil
	}
	if s.rateLimiter == nil || s.rateLimiter.FailureAttempts(ctx, clientIP, username) < captchaRequiredThreshold {
		return nil
	}
	header := netutil.HeaderFromContext(ctx)
	if header == nil {
		return errors.BadRequest("CAPTCHA_REQUIRED", "captcha required")
	}
	captchaID := strings.TrimSpace(header.Get(headerCaptchaID))
	captchaValue := strings.TrimSpace(header.Get(headerCaptchaValue))
	if captchaID == "" || captchaValue == "" {
		return errors.BadRequest("CAPTCHA_REQUIRED", "captcha required")
	}
	ok, err := s.captchaClient.Verify(ctx, captchaID, captchaValue)
	if err != nil {
		s.log.Errorf("verify captcha failed: %s", err.Error())
		_ = s.captchaClient.Delete(ctx, captchaID)
		return errors.BadRequest("CAPTCHA_INVALID", "invalid captcha")
	}
	if !ok {
		_ = s.captchaClient.Delete(ctx, captchaID)
		return errors.BadRequest("CAPTCHA_INVALID", "invalid captcha")
	}
	return nil
}

func (s *AuthenticationService) GenerateCaptcha(ctx context.Context, _ *emptypb.Empty) (*authenticationV1.GenerateCaptchaResponse, error) {
	captchaId, captchaImage, answer, err := s.captchaClient.Generate()
	if err != nil {
		s.log.Errorf("generate captcha failed: %s", err.Error())
		return nil, authenticationV1.ErrorInternalServerError("generate captcha failed")
	}

	// Generate() 只生成验证码但不落盘，必须手动 Save 到 Redis，否则 Verify 时查不到。
	if err = s.captchaClient.Save(ctx, captchaId, answer); err != nil {
		s.log.Errorf("save captcha failed: %s", err.Error())
		return nil, authenticationV1.ErrorInternalServerError("save captcha failed")
	}

	return &authenticationV1.GenerateCaptchaResponse{
		CaptchaId:   captchaId,
		ImageBase64: captchaImage,
	}, nil
}

func (s *AuthenticationService) VerifyCaptcha(ctx context.Context, req *authenticationV1.VerifyCaptchaRequest) (*authenticationV1.VerifyCaptchaResponse, error) {
	ok, err := s.captchaClient.Verify(ctx, req.GetCaptchaId(), req.GetUserInput())
	if err != nil {
		s.log.Errorf("verify captcha failed: %s", err.Error())
		return nil, authenticationV1.ErrorInternalServerError("verify captcha failed")
	}

	return &authenticationV1.VerifyCaptchaResponse{
		Valid: ok,
	}, nil
}

func normalizeLimiterUsername(tenantCode, username string) string {
	username = strings.NewReplacer("\r", "", "\n", "").Replace(username)
	tenant := strings.ToLower(strings.TrimSpace(tenantCode))
	if tenant == "" {
		tenant = "0"
	}
	return tenant + ":" + strings.ToLower(strings.TrimSpace(username))
}

// Login 登录
func (s *AuthenticationService) Login(ctx context.Context, req *authenticationV1.LoginRequest) (*authenticationV1.LoginResponse, error) {
	if req == nil {
		return nil, authenticationV1.ErrorBadRequest("invalid request")
	}

	req.ClientType = trans.Ptr(authenticationV1.ClientType_admin)

	if req.GetGrantType() == authenticationV1.GrantType_refresh_token {
		operator, err := auth.FromContext(ctx)
		if err != nil {
			return nil, err
		}

		req.Jti = operator.Jti
		req.UserId = trans.Ptr(operator.GetUserId())

		return s.authenticationServiceClient.Login(ctx, req)
	}

	if req.GetGrantType() != authenticationV1.GrantType_password {
		return s.authenticationServiceClient.Login(ctx, req)
	}

	clientIP := netutil.ClientIPFromContext(ctx)
	limiterUsername := normalizeLimiterUsername(req.GetTenantCode(), req.GetUsername())

	if s.rateLimiter != nil {
		if locked, lerr := s.rateLimiter.IsLocked(ctx, clientIP, limiterUsername); lerr != nil {
			s.log.Errorf("login rate limiter pre-check failed: %s", lerr.Error())
		} else if locked {
			s.log.Warnf("login blocked by rate limiter: ip=%s, username=%s", clientIP, limiterUsername)
			return nil, errors.New(429, "TOO_MANY_ATTEMPTS", "too many login failures, please try again later")
		}
	}

	if err := s.verifyLoginCaptcha(ctx, clientIP, limiterUsername); err != nil {
		return nil, err
	}

	resp, err := s.authenticationServiceClient.Login(ctx, req)
	if err != nil {
		if authenticationV1.IsInvalidPassword(err) && s.rateLimiter != nil {
			if _, _, _, cerr := s.rateLimiter.CheckAndIncr(ctx, clientIP, limiterUsername); cerr != nil {
				s.log.Errorf("login rate limiter incr failed: %s", cerr.Error())
			}
		}
		if authenticationV1.IsBadRequest(err) && strings.Contains(strings.ToLower(err.Error()), "invalid tenant") {
			return nil, errors.BadRequest("INVALID_TENANT", "invalid tenant")
		}
		return nil, err
	}

	if s.rateLimiter != nil {
		s.rateLimiter.Reset(ctx, clientIP, limiterUsername)
	}

	return resp, nil
}

// Logout 登出
func (s *AuthenticationService) Logout(ctx context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	return s.authenticationServiceClient.Logout(ctx, &authenticationV1.LogoutRequest{
		ClientType: authenticationV1.ClientType_admin,
		UserId:     operator.GetUserId(),
	})
}

// RefreshToken 刷新令牌
func (s *AuthenticationService) RefreshToken(ctx context.Context, req *authenticationV1.LoginRequest) (*authenticationV1.LoginResponse, error) {
	if req == nil {
		return nil, authenticationV1.ErrorBadRequest("invalid request")
	}

	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	req.ClientType = trans.Ptr(authenticationV1.ClientType_admin)
	req.UserId = trans.Ptr(operator.GetUserId())
	req.Jti = operator.Jti

	return s.authenticationServiceClient.RefreshToken(ctx, req)
}

func (s *AuthenticationService) WhoAmI(ctx context.Context, _ *emptypb.Empty) (*authenticationV1.WhoAmIResponse, error) {
	// 获取操作人信息
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	return &authenticationV1.WhoAmIResponse{
		UserId:   operator.GetUserId(),
		Username: operator.GetUsername(),
	}, nil
}
