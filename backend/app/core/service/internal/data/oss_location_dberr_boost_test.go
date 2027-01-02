package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"

	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	inventoryV1 "go-wind-erp/api/gen/go/inventory/service/v1"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

// 关闭底层连接后调用 LocationRepo，覆盖各方法的 DB 错误分支。
func TestOSS_LocationRepo_DBErrors_Boost(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))
	repo := NewLocationRepo(bctx, ec)

	// 无租户上下文的守卫分支（走 system ctx）
	assert.Error(t, repo.CreateSupplierLocation(ctx))
	assert.Error(t, repo.CreateCustomerLocation(ctx))
	assert.Error(t, repo.CreateInventoryLossLocation(ctx))

	require.NoError(t, ec.Client().Close())

	_, err := repo.Count(tCtx, nil)
	assert.Error(t, err)
	_, err = repo.IsExist(tCtx, 1)
	assert.Error(t, err)
	_, err = repo.Create(tCtx, &inventoryV1.CreateLocationRequest{
		Data: &inventoryV1.StockLocation{Name: trans.Ptr("x")},
	})
	assert.Error(t, err)
	assert.Error(t, repo.Delete(tCtx, &inventoryV1.DeleteLocationRequest{}))
	_, err = repo.GetLocationID(tCtx, "WH1")
	assert.Error(t, err)
	_, err = repo.GetSupplierLocationID(tCtx)
	assert.Error(t, err)
	_, err = repo.GetCustomerLocationID(tCtx)
	assert.Error(t, err)
	_, err = repo.GetInventoryLossLocationID(tCtx)
	assert.Error(t, err)
	_, err = repo.CreateInternalLocation(tCtx, "WH1")
	assert.Error(t, err)
	assert.Error(t, repo.CreateSupplierLocation(tCtx))
	assert.Error(t, repo.CreateCustomerLocation(tCtx))
	assert.Error(t, repo.CreateInventoryLossLocation(tCtx))
}
