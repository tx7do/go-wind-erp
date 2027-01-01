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
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/protobuf/types/known/durationpb"

	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestCoreRepos_Batch27_AuthenticatorExt_StockLot(t *testing.T) {
	// 1. Authenticator extended paths with miniredis
	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer rdb.Close()

	ctx := context.Background()
	bctx := bootstrap.NewContextWithParam(ctx, &conf.AppInfo{}, &conf.Bootstrap{
		Data: &conf.Data{Redis: &conf.Data_Redis{Addr: mr.Addr()}},
	}, log.DefaultLogger)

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

	assert.Equal(t, DefaultAccessTokenExpires, a.GetAccessTokenExpires(authenticationV1.ClientType(99)))
	assert.Equal(t, DefaultRefreshTokenExpires, a.GetRefreshTokenExpires(authenticationV1.ClientType(99)))

	payload := &authenticationV1.UserTokenPayload{
		UserId:   77,
		TenantId: trans.Ptr(int64(1)),
		Username: trans.Ptr("auth-ext"),
	}
	access, refresh, err := a.CreateUserToken(ctx, authenticationV1.ClientType_app, payload)
	require.NoError(t, err)
	assert.NotEmpty(t, access)
	assert.NotEmpty(t, refresh)

	tokens := a.GetAccessTokens(ctx, authenticationV1.ClientType_app, 77)
	assert.NotEmpty(t, tokens)

	assert.NoError(t, a.VerifyRefreshToken(ctx, authenticationV1.ClientType_app, 77, payload.GetJti(), refresh))

	_ = a.BlockToken(ctx, &authenticationV1.BlockTokenRequest{
		UserId:   77,
		Duration: durationpb.New(time.Minute),
	})
	_ = a.UnblockToken(ctx, &authenticationV1.UnblockTokenRequest{UserId: 77})

	ct := authenticationV1.ClientType_app
	require.NoError(t, a.RevokeTokenByJti(ctx, &ct, 77, payload.GetJti()))
	require.NoError(t, a.RevokeUserToken(ctx, authenticationV1.ClientType_app, 77))

	// 2. StockLotRepo extended paths
	sqlCtx, sqlBctx, ec := newTestSQLiteEnv(t)
	tCtx := viewer.WithContext(sqlCtx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))
	lotRepo := NewStockLotRepo(sqlBctx, ec)

	tx, err := ec.Client().Tx(tCtx)
	require.NoError(t, err)
	future := time.Now().AddDate(0, 2, 0)
	lotID, err := lotRepo.GetOrCreateTx(tCtx, tx, "SKU-LOT-27", "LOT-A", &future)
	require.NoError(t, err)
	lotID2, err := lotRepo.GetOrCreateTx(tCtx, tx, "SKU-LOT-27", "LOT-A", &future)
	require.NoError(t, err)
	assert.Equal(t, lotID, lotID2)

	foundID, err := lotRepo.FindIdTx(tCtx, tx, "SKU-LOT-27", "LOT-A")
	require.NoError(t, err)
	assert.Equal(t, lotID, foundID)
	missID, err := lotRepo.FindIdTx(tCtx, tx, "SKU-LOT-27", "LOT-MISSING")
	require.NoError(t, err)
	assert.Equal(t, int64(0), missID)

	_, err = lotRepo.LotRemainingTx(tCtx, tx, lotID)
	require.NoError(t, err)
	_, err = lotRepo.ListFefoTx(tCtx, tx, "SKU-LOT-27")
	require.NoError(t, err)
	require.NoError(t, tx.Commit())

	rems, err := lotRepo.LotRemaining(tCtx, []int64{lotID})
	require.NoError(t, err)
	assert.NotNil(t, rems)
	rems, err = lotRepo.LotRemaining(tCtx, nil)
	require.NoError(t, err)
	assert.Empty(t, rems)

	list, err := lotRepo.List(tCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	assert.Len(t, list.GetItems(), 1)

	now := time.Now()
	past := now.AddDate(0, 0, -1)
	soon := now.AddDate(0, 0, 5)
	far := now.AddDate(0, 2, 0)
	_ = DeriveLotStatus(nil, now)
	_ = DeriveLotStatus(&past, now)
	_ = DeriveLotStatus(&soon, now)
	_ = DeriveLotStatus(&far, now)
}
