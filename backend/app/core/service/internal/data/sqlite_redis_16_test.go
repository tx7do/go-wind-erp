package data

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/protobuf/types/known/durationpb"

	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
)

func TestAuthenticatorAndContactCodeCache(t *testing.T) {
	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()

	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer rdb.Close()

	ctx := context.Background()
	cfg := &conf.Bootstrap{
		Data: &conf.Data{Redis: &conf.Data_Redis{Addr: mr.Addr()}},
	}
	bctx := bootstrap.NewContextWithParam(ctx, &conf.AppInfo{}, cfg, log.DefaultLogger)

	// 1. ContactCodeCache
	cc := NewContactCodeCache(bctx, rdb)
	require.NoError(t, cc.Store(ctx, "a@b.com", "123456"))
	assert.True(t, cc.Verify(ctx, "a@b.com", "123456"))
	assert.False(t, cc.Verify(ctx, "a@b.com", "123456"))
	require.NoError(t, cc.Store(ctx, "bad@b.com", "123456"))
	assert.False(t, cc.Verify(ctx, "bad@b.com", "000000"))

	// 2. Authenticator config guards
	assert.Nil(t, NewAuthenticatorConfig(bctx))
	assert.Nil(t, NewAuthenticator(bctx, nil, nil))

	authOpt := &authenticationV1.AuthenticatorOption{
		Admin: &authenticationV1.AuthenticatorOption_Auth{
			Method:              "HS256",
			Key:                 "admin-secret-key-for-authenticator-1234567890",
			AccessTokenExpires:  durationpb.New(time.Hour),
			RefreshTokenExpires: durationpb.New(24 * time.Hour),
		},
		App: &authenticationV1.AuthenticatorOption_Auth{
			Method:              "HS256",
			Key:                 "app-secret-key-for-authenticator-1234567890",
			AccessTokenExpires:  durationpb.New(time.Hour),
			RefreshTokenExpires: durationpb.New(24 * time.Hour),
		},
	}
	tokenCache := NewUserTokenCache(bctx, rdb)
	a := NewAuthenticator(bctx, authOpt, tokenCache)
	require.NotNil(t, a)
	assert.Equal(t, time.Hour, a.GetAccessTokenExpires(authenticationV1.ClientType_admin))
	assert.Equal(t, time.Hour, a.GetAccessTokenExpires(authenticationV1.ClientType_app))
	assert.Equal(t, 24*time.Hour, a.GetRefreshTokenExpires(authenticationV1.ClientType_admin))
	assert.Equal(t, 24*time.Hour, a.GetRefreshTokenExpires(authenticationV1.ClientType_app))

	_, err = a.Authenticate(ctx, nil)
	assert.Error(t, err)
	_, err = a.getAuthenticator(authenticationV1.ClientType(99))
	assert.Error(t, err)

	payload := &authenticationV1.UserTokenPayload{
		UserId:   10,
		TenantId: trans.Ptr(int64(1)),
		Username: trans.Ptr("auth-tester"),
	}
	access, refresh, err := a.CreateUserToken(ctx, authenticationV1.ClientType_admin, payload)
	require.NoError(t, err)
	assert.NotEmpty(t, access)
	assert.NotEmpty(t, refresh)

	resp, err := a.Authenticate(ctx, &authenticationV1.ValidateTokenRequest{
		Token:         access,
		ClientType:    authenticationV1.ClientType_admin,
		TokenCategory: authenticationV1.TokenCategory_ACCESS,
	})
	require.NoError(t, err)
	assert.Equal(t, int64(10), resp.GetPayload().GetUserId())

	ct := authenticationV1.ClientType_admin
	require.NoError(t, a.RevokeTokenByJti(ctx, &ct, 10, resp.GetPayload().GetJti()))
	require.NoError(t, a.RevokeUserToken(ctx, authenticationV1.ClientType_admin, 10))
}
