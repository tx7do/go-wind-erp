package service

import (
	"context"
	"encoding/base64"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/password"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/durationpb"

	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
	"go-wind-erp/app/core/service/internal/data"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestAuthenticationService_E2E_PasswordAndRefresh(t *testing.T) {
	ctx, bctx, ec := newCoreTestEnv(t)
	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer rdb.Close()

	authOpt := &authenticationV1.AuthenticatorOption{
		Admin: &authenticationV1.AuthenticatorOption_Auth{
			Method:              "HS256",
			Key:                 "admin-secret-key-for-auth-svc-test-1234567890",
			AccessTokenExpires:  durationpb.New(time.Hour),
			RefreshTokenExpires: durationpb.New(24 * time.Hour),
		},
		App: &authenticationV1.AuthenticatorOption_Auth{
			Method:              "HS256",
			Key:                 "app-secret-key-for-auth-svc-test-1234567890",
			AccessTokenExpires:  durationpb.New(time.Hour),
			RefreshTokenExpires: durationpb.New(24 * time.Hour),
		},
	}
	tokenCache := data.NewUserTokenCache(bctx, rdb)
	authenticator := data.NewAuthenticator(bctx, authOpt, tokenCache)

	permRepo := data.NewPermissionRepo(bctx, ec, data.NewPermissionApiRepo(bctx, ec), data.NewPermissionMenuRepo(bctx, ec), data.NewRolePermissionRepo(bctx, ec))
	roleRepo := data.NewRoleRepo(bctx, ec, data.NewRolePermissionRepo(bctx, ec), permRepo, data.NewRoleMetadataRepo(bctx, ec), data.NewUserRoleRepo(bctx, ec))
	tenantRepo := data.NewTenantRepo(bctx, ec)
	memberRepo := data.NewMembershipRepo(bctx, ec, data.NewMembershipRoleRepo(bctx, ec), data.NewMembershipPositionRepo(bctx, ec), data.NewMembershipOrgUnitRepo(bctx, ec))
	userRepo := data.NewUserRepo(bctx, ec, data.NewUserRoleRepo(bctx, ec), data.NewUserOrgUnitRepo(bctx, ec), data.NewUserPositionRepo(bctx, ec), memberRepo)
	pc := data.NewPasswordCrypto()
	ucRepo := data.NewUserCredentialRepo(bctx, ec, pc)

	authSvc := NewAuthenticationService(bctx, authenticator, ucRepo, userRepo, roleRepo, tenantRepo, permRepo)
	require.NotNil(t, authSvc)

	// Pure helpers
	assert.True(t, containsPermission([]string{"a", "b"}, "b"))
	assert.False(t, containsPermission([]string{"a"}, "z"))
	assert.Error(t, normalizeLoginVerifyError(authenticationV1.ErrorUserNotFound("nf")))
	assert.Error(t, normalizeLoginVerifyError(authenticationV1.ErrorUserFreeze("frz")))
	assert.Error(t, normalizeLoginVerifyError(authenticationV1.ErrorInvalidPassword("bad")))

	// Invalid grant types
	_, err = authSvc.Login(ctx, &authenticationV1.LoginRequest{GrantType: authenticationV1.GrantType_client_credentials})
	assert.Error(t, err)
	_, err = authSvc.Login(ctx, &authenticationV1.LoginRequest{GrantType: authenticationV1.GrantType(99)})
	assert.Error(t, err)

	// Seed tenant, role, user, credential
	pCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 0, 0, "sys", identityV1.DataScope_ALL))
	_, err = tenantRepo.Create(pCtx, &identityV1.Tenant{
		Id:     trans.Ptr(int64(1)),
		Name:   trans.Ptr("T1"),
		Code:   trans.Ptr("t1"),
		Status: trans.Ptr(identityV1.Tenant_ON),
	})
	require.NoError(t, err)

	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))
	require.NoError(t, permRepo.Create(tCtx, &permissionV1.CreatePermissionRequest{
		Data: &permissionV1.Permission{
			Id:     trans.Ptr(int64(1)),
			Name:   trans.Ptr("All"),
			Code:   trans.Ptr("sys:access_backend"),
			Status: trans.Ptr(permissionV1.Permission_ON),
		},
	}))
	require.NoError(t, roleRepo.Create(tCtx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{
			Id:          trans.Ptr(int64(1)),
			Name:        trans.Ptr("Admin"),
			Code:        trans.Ptr("super:admin"),
			Status:      trans.Ptr(permissionV1.Role_ON),
			Permissions: []int64{1},
		},
	}))
	u, err := userRepo.Create(tCtx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{
			Username: trans.Ptr("loginuser"),
			Nickname: trans.Ptr("Login User"),
			Status:   trans.Ptr(identityV1.User_NORMAL),
			RoleIds:  []int64{1},
		},
	})
	require.NoError(t, err)
	require.NoError(t, ucRepo.Create(tCtx, &authenticationV1.CreateUserCredentialRequest{
		Data: &authenticationV1.UserCredential{
			UserId:         trans.Ptr(u.GetId()),
			TenantId:       trans.Ptr(int64(1)),
			IdentityType:   trans.Ptr(authenticationV1.UserCredential_USERNAME),
			Identifier:     trans.Ptr("loginuser"),
			CredentialType: trans.Ptr(authenticationV1.UserCredential_PASSWORD_HASH),
			Credential:     trans.Ptr("Pass#1234"),
			Status:         trans.Ptr(authenticationV1.UserCredential_ENABLED),
		},
	}))

	encPass, err := pc.Encrypt("Pass#1234")
	require.NoError(t, err)
	encWrong, err := pc.Encrypt("Wrong#999")
	require.NoError(t, err)
	_ = password.Crypto(pc)
	_ = encPass

	// Wrong password
	_, err = authSvc.Login(context.Background(), &authenticationV1.LoginRequest{
		GrantType:  authenticationV1.GrantType_password,
		Identifier: &authenticationV1.LoginRequest_Username{Username: "loginuser"},
		Password:   trans.Ptr(base64.StdEncoding.EncodeToString([]byte(encWrong))),
		ClientType: trans.Ptr(authenticationV1.ClientType_admin),
	})
	assert.Error(t, err)

	// Direct token lifecycle endpoints (guarantee coverage even if password verify config differs)
	payload := &authenticationV1.UserTokenPayload{
		UserId:   u.GetId(),
		TenantId: trans.Ptr(int64(1)),
		Username: trans.Ptr("loginuser"),
	}
	access, refresh, tokErr := authenticator.CreateUserToken(ctx, authenticationV1.ClientType_admin, payload)
	require.NoError(t, tokErr)

	// ValidateToken
	valResp, valErr := authSvc.ValidateToken(ctx, &authenticationV1.ValidateTokenRequest{
		Token:         access,
		ClientType:    authenticationV1.ClientType_admin,
		TokenCategory: authenticationV1.TokenCategory_ACCESS,
	})
	require.NoError(t, valErr)
	assert.NotNil(t, valResp)

	// GetAccessTokens
	tokList, listErr := authSvc.GetAccessTokens(ctx, &authenticationV1.GetAccessTokensRequest{
		ClientType: authenticationV1.ClientType_admin,
		UserId:     u.GetId(),
	})
	require.NoError(t, listErr)
	assert.NotEmpty(t, tokList.GetAccessTokens())

	// BlockToken + UnblockToken
	blockResp, blockErr := authSvc.BlockToken(ctx, &authenticationV1.BlockTokenRequest{
		ClientType: authenticationV1.ClientType_admin,
		UserId:     u.GetId(),
		Target:     &authenticationV1.BlockTokenRequest_Jti{Jti: payload.GetJti()},
		Reason:     "test",
		Duration:   durationpb.New(time.Minute),
	})
	require.NoError(t, blockErr)
	assert.NotNil(t, blockResp)

	_, unblockErr := authSvc.UnblockToken(ctx, &authenticationV1.UnblockTokenRequest{
		ClientType: authenticationV1.ClientType_admin,
		UserId:     u.GetId(),
		Target:     &authenticationV1.UnblockTokenRequest_Jti{Jti: payload.GetJti()},
	})
	require.NoError(t, unblockErr)

	// RevokeTokenById
	_, revErr := authSvc.RevokeTokenById(ctx, nil)
	assert.Error(t, revErr)
	ctAdmin := authenticationV1.ClientType_admin
	_, revErr = authSvc.RevokeTokenById(ctx, &authenticationV1.RevokeTokenByIdRequest{
		ClientType: &ctAdmin,
		UserId:     trans.Ptr(u.GetId()),
		Jti:        payload.GetJti(),
	})
	require.NoError(t, revErr)

	// RefreshToken (full doGrantTypeRefreshToken path)
	payload2 := &authenticationV1.UserTokenPayload{
		UserId:   u.GetId(),
		TenantId: trans.Ptr(int64(1)),
		Username: trans.Ptr("loginuser"),
	}
	_, refresh2, tokErr := authenticator.CreateUserToken(ctx, authenticationV1.ClientType_admin, payload2)
	require.NoError(t, tokErr)
	refResp, refErr := authSvc.RefreshToken(ctx, &authenticationV1.LoginRequest{
		GrantType:    authenticationV1.GrantType_refresh_token,
		UserId:       trans.Ptr(u.GetId()),
		Jti:          trans.Ptr(payload2.GetJti()),
		RefreshToken: trans.Ptr(refresh2),
		ClientType:   trans.Ptr(authenticationV1.ClientType_admin),
	})
	require.NoError(t, refErr)
	assert.NotEmpty(t, refResp.GetAccessToken())
	_ = refresh

	// Logout
	_, err = authSvc.Logout(ctx, &authenticationV1.LogoutRequest{
		UserId:     u.GetId(),
		ClientType: authenticationV1.ClientType_admin,
	})
	require.NoError(t, err)
	assert.Error(t, func() error {
		_, e := authSvc.Logout(ctx, &authenticationV1.LogoutRequest{UserId: 0, ClientType: authenticationV1.ClientType_admin})
		return e
	}())
}
