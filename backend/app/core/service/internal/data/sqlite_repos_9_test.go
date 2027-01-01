package data

import (
	"testing"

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

func TestCoreRepos_LocationQuantPOSOAndIAM(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))

	// 1. Warehouse + LocationRepo
	whRepo := NewWarehouseRepo(bctx, ec)
	_, err := whRepo.Create(tCtx, &inventoryV1.CreateWarehouseRequest{
		Data: &inventoryV1.Warehouse{Code: trans.Ptr("WH-D9"), Name: trans.Ptr("仓库D9")},
	})
	require.NoError(t, err)
	locRepo := NewLocationRepo(bctx, ec)
	intID, err := locRepo.CreateInternalLocation(tCtx, "WH-D9")
	require.NoError(t, err)
	require.NoError(t, locRepo.CreateSupplierLocation(tCtx))
	require.NoError(t, locRepo.CreateCustomerLocation(tCtx))
	locs, err := locRepo.List(tCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(20))})
	require.NoError(t, err)
	assert.GreaterOrEqual(t, len(locs.GetItems()), 3)
	gotLoc, err := locRepo.Get(tCtx, &inventoryV1.GetLocationRequest{QueryBy: &inventoryV1.GetLocationRequest_Id{Id: intID}})
	require.NoError(t, err)
	assert.Contains(t, gotLoc.GetName(), "WH-D9")
	_, err = locRepo.Update(tCtx, &inventoryV1.UpdateLocationRequest{
		Id:   intID,
		Data: &inventoryV1.StockLocation{Name: trans.Ptr("内仓位-改")},
	})
	require.NoError(t, err)
	_, err = locRepo.GetSupplierLocationID(tCtx)
	require.NoError(t, err)
	_, err = locRepo.GetCustomerLocationID(tCtx)
	require.NoError(t, err)
	_, err = locRepo.Count(tCtx, nil)
	require.NoError(t, err)

	// 2. StockQuantRepo
	qRepo := NewStockQuantRepo(bctx, ec)
	require.NoError(t, qRepo.EnsureForLocation(tCtx, intID, "SKU-D9"))
	ql, err := qRepo.List(tCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.Len(t, ql.GetItems(), 1)
	quantID := ql.GetItems()[0].GetId()
	_, err = qRepo.ApplyDelta(tCtx, quantID, 50)
	require.NoError(t, err)

	gotQ, err := qRepo.Get(tCtx, &inventoryV1.GetStockQuantRequest{QueryBy: &inventoryV1.GetStockQuantRequest_Id{Id: quantID}})
	require.NoError(t, err)
	assert.Equal(t, int64(50), gotQ.GetQuantity())
	sum, err := qRepo.SumQuantity(tCtx)
	require.NoError(t, err)
	assert.Equal(t, int64(50), sum)
	distinct, err := qRepo.CountDistinctSku(tCtx)
	require.NoError(t, err)
	assert.Equal(t, 1, distinct)
	_, err = qRepo.ListLowStock(tCtx, 100, 10)
	require.NoError(t, err)
	_, err = qRepo.Count(tCtx, nil)
	require.NoError(t, err)
	ok, err := qRepo.IsExist(tCtx, quantID)
	require.NoError(t, err)
	assert.True(t, ok)

	// 3. PurchaseOrderRepo
	poRepo := NewPurchaseOrderRepo(bctx, ec)
	po, err := poRepo.Create(tCtx, &procurementV1.CreatePurchaseOrderRequest{
		Data: &procurementV1.PurchaseOrder{
			SupplierCode:  trans.Ptr("SUP-D9"),
			WarehouseCode: trans.Ptr("WH-D9"),
			Items: []*procurementV1.PurchaseOrderItem{
				{SkuCode: trans.Ptr("SKU-D9"), Quantity: trans.Ptr(int64(10)), UnitPrice: trans.Ptr(int64(100))},
			},
		},
	})
	require.NoError(t, err)
	poID := po.GetId()
	pol, err := poRepo.List(tCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.Len(t, pol.GetItems(), 1)
	gotPO, err := poRepo.Get(tCtx, &procurementV1.GetPurchaseOrderRequest{QueryBy: &procurementV1.GetPurchaseOrderRequest_Id{Id: poID}})
	require.NoError(t, err)
	assert.Equal(t, "SUP-D9", gotPO.GetSupplierCode())
	_, err = poRepo.Count(tCtx, nil)
	require.NoError(t, err)
	_, err = poRepo.Update(tCtx, &procurementV1.UpdatePurchaseOrderRequest{
		Id: poID,
		Data: &procurementV1.PurchaseOrder{
			SupplierCode:  trans.Ptr("SUP-D9"),
			WarehouseCode: trans.Ptr("WH-D9"),
			Remark:        trans.Ptr("updated"),
			Items: []*procurementV1.PurchaseOrderItem{
				{SkuCode: trans.Ptr("SKU-D9"), Quantity: trans.Ptr(int64(12)), UnitPrice: trans.Ptr(int64(100))},
			},
		},
	})
	require.NoError(t, err)
	whCode, err := poRepo.GetWarehouseCode(tCtx, poID)
	require.NoError(t, err)
	assert.Equal(t, "WH-D9", whCode)
	_, err = poRepo.HasInFlightReplenishment(tCtx, "SKU-D9")
	require.NoError(t, err)
	_, err = poRepo.LastSupplierForSku(tCtx, "SKU-D9")
	require.NoError(t, err)
	ok, err = poRepo.IsExist(tCtx, poID)
	require.NoError(t, err)
	assert.True(t, ok)
	require.NoError(t, poRepo.Delete(tCtx, &procurementV1.DeletePurchaseOrderRequest{QueryBy: &procurementV1.DeletePurchaseOrderRequest_Id{Id: poID}}))

	// 4. SalesOrderRepo
	soRepo := NewSalesOrderRepo(bctx, ec)
	so, err := soRepo.Create(tCtx, &salesV1.CreateSalesOrderRequest{
		Data: &salesV1.SalesOrder{
			CustomerCode:  trans.Ptr("CUST-D9"),
			WarehouseCode: trans.Ptr("WH-D9"),
			Items: []*salesV1.SalesOrderItem{
				{SkuCode: trans.Ptr("SKU-D9"), Quantity: trans.Ptr(int64(5)), UnitPrice: trans.Ptr(int64(200))},
			},
		},
	})
	require.NoError(t, err)
	soID := so.GetId()
	sol, err := soRepo.List(tCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.Len(t, sol.GetItems(), 1)
	gotSO, err := soRepo.Get(tCtx, &salesV1.GetSalesOrderRequest{QueryBy: &salesV1.GetSalesOrderRequest_Id{Id: soID}})
	require.NoError(t, err)
	assert.Equal(t, "CUST-D9", gotSO.GetCustomerCode())
	_, err = soRepo.Count(tCtx, nil)
	require.NoError(t, err)
	_, err = soRepo.Update(tCtx, &salesV1.UpdateSalesOrderRequest{
		Id: soID,
		Data: &salesV1.SalesOrder{
			CustomerCode:  trans.Ptr("CUST-D9"),
			WarehouseCode: trans.Ptr("WH-D9"),
			Remark:        trans.Ptr("updated"),
			Items: []*salesV1.SalesOrderItem{
				{SkuCode: trans.Ptr("SKU-D9"), Quantity: trans.Ptr(int64(6)), UnitPrice: trans.Ptr(int64(200))},
			},
		},
	})
	require.NoError(t, err)
	_, err = soRepo.RevenueByMonth(tCtx)
	require.NoError(t, err)
	_, err = soRepo.SalesRowsForRanking(tCtx)
	require.NoError(t, err)
	ok, err = soRepo.IsExist(tCtx, soID)
	require.NoError(t, err)
	assert.True(t, ok)
	require.NoError(t, soRepo.Delete(tCtx, &salesV1.DeleteSalesOrderRequest{QueryBy: &salesV1.DeleteSalesOrderRequest_Id{Id: soID}}))

	// 5. PermissionRepo, RoleRepo, UserRepo
	permApiRepo := NewPermissionApiRepo(bctx, ec)
	permMenuRepo := NewPermissionMenuRepo(bctx, ec)
	rolePermRepo := NewRolePermissionRepo(bctx, ec)
	permRepo := NewPermissionRepo(bctx, ec, permApiRepo, permMenuRepo, rolePermRepo)
	roleMetaRepo := NewRoleMetadataRepo(bctx, ec)
	userRoleRepo := NewUserRoleRepo(bctx, ec)
	roleRepo := NewRoleRepo(bctx, ec, rolePermRepo, permRepo, roleMetaRepo, userRoleRepo)
	userOrgRepo := NewUserOrgUnitRepo(bctx, ec)
	userPosRepo := NewUserPositionRepo(bctx, ec)
	memberRepo := NewMembershipRepo(bctx, ec, nil, nil, nil)
	userRepo := NewUserRepo(bctx, ec, userRoleRepo, userOrgRepo, userPosRepo, memberRepo)

	require.NoError(t, permRepo.Create(tCtx, &permissionV1.CreatePermissionRequest{
		Data: &permissionV1.Permission{
			Name:   trans.Ptr("PermD9"),
			Code:   trans.Ptr("perm:d9"),
			Status: trans.Ptr(permissionV1.Permission_ON),
		},
	}))
	pl, err := permRepo.List(tCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))}, nil)
	require.NoError(t, err)
	require.Len(t, pl.GetItems(), 1)
	permID := pl.GetItems()[0].GetId()
	_, err = permRepo.Get(tCtx, &permissionV1.GetPermissionRequest{QueryBy: &permissionV1.GetPermissionRequest_Id{Id: permID}})
	require.NoError(t, err)
	codes, err := permRepo.ListPermissionCodesByIds(tCtx, []int64{permID})
	require.NoError(t, err)
	assert.Contains(t, codes, "perm:d9")
	require.NoError(t, permRepo.Update(tCtx, &permissionV1.UpdatePermissionRequest{
		Id:   permID,
		Data: &permissionV1.Permission{Name: trans.Ptr("PermD9-Up")},
	}))
	_, err = permRepo.Count(tCtx, nil)
	require.NoError(t, err)

	require.NoError(t, roleRepo.Create(tCtx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{
			Name:   trans.Ptr("RoleD9"),
			Code:   trans.Ptr("role_d9"),
			Status: trans.Ptr(permissionV1.Role_ON),
		},
	}))
	rl, err := roleRepo.List(tCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.Len(t, rl.GetItems(), 1)
	roleID := rl.GetItems()[0].GetId()
	_, err = roleRepo.Get(tCtx, &permissionV1.GetRoleRequest{QueryBy: &permissionV1.GetRoleRequest_Id{Id: roleID}})
	require.NoError(t, err)
	rIDs, err := roleRepo.ListRoleIDsByRoleCodes(tCtx, []string{"role_d9"})
	require.NoError(t, err)
	assert.Contains(t, rIDs, roleID)
	rCodes, err := roleRepo.ListRoleCodesByRoleIds(tCtx, []int64{roleID})
	require.NoError(t, err)
	assert.Contains(t, rCodes, "role_d9")
	_, err = roleRepo.ListPermissionIDsByRoleIDs(tCtx, []int64{roleID})
	require.NoError(t, err)
	_, err = roleRepo.Count(tCtx, nil)
	require.NoError(t, err)

	u, err := userRepo.Create(tCtx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{
			Username: trans.Ptr("user_d9"),
			Nickname: trans.Ptr("User D9"),
			Email:    trans.Ptr("d9@example.com"),
			Status:   trans.Ptr(identityV1.User_NORMAL),
			RoleIds:  []int64{roleID},
		},
	})
	require.NoError(t, err)
	require.NotNil(t, u)
	_, err = userRepo.List(tCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	_, err = userRepo.Get(tCtx, &identityV1.GetUserRequest{QueryBy: &identityV1.GetUserRequest_Id{Id: u.GetId()}})
	require.NoError(t, err)
	exists, err := userRepo.UserExists(tCtx, &identityV1.UserExistsRequest{QueryBy: &identityV1.UserExistsRequest_Username{Username: "user_d9"}})
	require.NoError(t, err)
	assert.True(t, exists.GetExist())
	_, err = userRepo.Count(tCtx, nil)
	require.NoError(t, err)
	require.NoError(t, userRepo.Update(tCtx, &identityV1.UpdateUserRequest{
		Id:   u.GetId(),
		Data: &identityV1.User{Nickname: trans.Ptr("User D9 Up")},
	}))
}
