package data

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"

	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	inventoryV1 "go-wind-erp/api/gen/go/inventory/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
	procurementV1 "go-wind-erp/api/gen/go/procurement/service/v1"
	salesV1 "go-wind-erp/api/gen/go/sales/service/v1"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestCoreRepos_Batch19_RoleLocSOAndCounts(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))

	// 1. RoleRepo uncovered methods
	permApiRepo := NewPermissionApiRepo(bctx, ec)
	permMenuRepo := NewPermissionMenuRepo(bctx, ec)
	rolePermRepo := NewRolePermissionRepo(bctx, ec)
	permRepo := NewPermissionRepo(bctx, ec, permApiRepo, permMenuRepo, rolePermRepo)
	roleMetaRepo := NewRoleMetadataRepo(bctx, ec)
	userRoleRepo := NewUserRoleRepo(bctx, ec)
	roleRepo := NewRoleRepo(bctx, ec, rolePermRepo, permRepo, roleMetaRepo, userRoleRepo)

	require.NoError(t, roleRepo.Create(tCtx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{
			Name:   trans.Ptr("Mgr19"),
			Code:   trans.Ptr("role_mgr_19"),
			Status: trans.Ptr(permissionV1.Role_ON),
		},
	}))
	rl, err := roleRepo.List(tCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.Len(t, rl.GetItems(), 1)
	rid := rl.GetItems()[0].GetId()

	ok, err := roleRepo.IsExist(tCtx, rid)
	require.NoError(t, err)
	assert.True(t, ok)
	_, err = roleRepo.ListRoleCodesByIds(tCtx, []int64{rid})
	require.NoError(t, err)
	_, err = roleRepo.ListRolesByRoleCodes(tCtx, []string{"role_mgr_19"})
	require.NoError(t, err)
	_, err = roleRepo.ListRolesByRoleIds(tCtx, []int64{rid})
	require.NoError(t, err)
	_, err = roleRepo.GetTenantRoleByCode(tCtx, 1, "role_mgr_19")
	require.NoError(t, err)
	_, err = roleRepo.ListPermissionIDsByRoleCodes(tCtx, []string{"role_mgr_19"})
	require.NoError(t, err)
	_, err = roleRepo.ListPermissionIDsByUserID(tCtx, 1)
	require.NoError(t, err)
	_, err = roleRepo.GetRolePermissionApiIDs(tCtx, rid)
	require.NoError(t, err)
	_, err = roleRepo.GetRolePermissionMenuIDs(tCtx, rid)
	require.NoError(t, err)
	_, err = roleRepo.GetRolesPermissionMenuIDs(tCtx, []int64{rid})
	require.NoError(t, err)
	_, err = roleRepo.CanAssignRole(tCtx, rid)
	require.NoError(t, err)

	require.NoError(t, roleRepo.Update(tCtx, &permissionV1.UpdateRoleRequest{
		Id:   rid,
		Data: &permissionV1.Role{Name: trans.Ptr("Mgr19-Up")},
	}))
	require.NoError(t, roleRepo.Delete(tCtx, &permissionV1.DeleteRoleRequest{
		QueryBy: &permissionV1.DeleteRoleRequest_Id{Id: rid},
	}))

	// 2. LocationRepo uncovered methods
	whRepo := NewWarehouseRepo(bctx, ec)
	_, err = whRepo.Create(tCtx, &inventoryV1.CreateWarehouseRequest{
		Data: &inventoryV1.Warehouse{Code: trans.Ptr("WH-19"), Name: trans.Ptr("19号仓")},
	})
	require.NoError(t, err)
	locRepo := NewLocationRepo(bctx, ec)
	intID, err := locRepo.CreateInternalLocation(tCtx, "WH-19")
	require.NoError(t, err)
	require.NoError(t, locRepo.CreateInventoryLossLocation(tCtx))
	lossID, err := locRepo.GetInventoryLossLocationID(tCtx)
	require.NoError(t, err)
	assert.Greater(t, lossID, int64(0))
	ok, err = locRepo.IsExist(tCtx, intID)
	require.NoError(t, err)
	assert.True(t, ok)

	tx, err := ec.Client().Tx(tCtx)
	require.NoError(t, err)
	_, err = locRepo.GetUsageTx(tCtx, tx, intID)
	require.NoError(t, err)
	_, err = locRepo.GetWarehouseCodeTx(tCtx, tx, intID)
	require.NoError(t, err)
	require.NoError(t, tx.Commit())

	_ = locRepo.Delete(tCtx, &inventoryV1.DeleteLocationRequest{QueryBy: &inventoryV1.DeleteLocationRequest_Id{Id: lossID}})

	// 3. SalesOrderRepo, PurchaseOrderRepo, ReceivableRepo uncovered
	since := time.Now().Add(-time.Hour)
	soRepo := NewSalesOrderRepo(bctx, ec)
	_, err = soRepo.CountTenantSince(tCtx, 1, since)
	require.NoError(t, err)
	so, err := soRepo.Create(tCtx, &salesV1.CreateSalesOrderRequest{
		Data: &salesV1.SalesOrder{
			CustomerCode:  trans.Ptr("CUST-19"),
			WarehouseCode: trans.Ptr("WH-19"),
			Items:         []*salesV1.SalesOrderItem{{SkuCode: trans.Ptr("SKU-19"), Quantity: trans.Ptr(int64(2)), UnitPrice: trans.Ptr(int64(100))}},
		},
	})
	require.NoError(t, err)
	tx, err = ec.Client().Tx(tCtx)
	require.NoError(t, err)
	_, err = soRepo.GetItemsTx(tCtx, tx, so.GetId())
	require.NoError(t, err)
	require.NoError(t, tx.Commit())

	poRepo := NewPurchaseOrderRepo(bctx, ec)
	_, err = poRepo.CountTenantSince(tCtx, 1, since)
	require.NoError(t, err)
	_, err = poRepo.Create(tCtx, &procurementV1.CreatePurchaseOrderRequest{
		Data: &procurementV1.PurchaseOrder{
			SupplierCode:  trans.Ptr("SUP-19"),
			WarehouseCode: trans.Ptr("WH-19"),
			Items:         []*procurementV1.PurchaseOrderItem{{SkuCode: trans.Ptr("SKU-19"), Quantity: trans.Ptr(int64(2)), UnitPrice: trans.Ptr(int64(100))}},
		},
	})
	require.NoError(t, err)

	arRepo := NewReceivableRepo(bctx, ec)
	_, err = arRepo.OutstandingByCustomer(tCtx, "CUST-19", "")
	require.NoError(t, err)
}
