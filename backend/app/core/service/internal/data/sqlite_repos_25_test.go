package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"

	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
	procurementV1 "go-wind-erp/api/gen/go/procurement/service/v1"
	salesV1 "go-wind-erp/api/gen/go/sales/service/v1"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestCoreRepos_Batch25_PO_SO_Permission(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))

	// 1. PurchaseOrderRepo
	poRepo := NewPurchaseOrderRepo(bctx, ec)
	po, err := poRepo.Create(tCtx, &procurementV1.CreatePurchaseOrderRequest{
		Data: &procurementV1.PurchaseOrder{
			SupplierCode:  trans.Ptr("SUP-25"),
			WarehouseCode: trans.Ptr("WH-25"),
			Items: []*procurementV1.PurchaseOrderItem{
				{SkuCode: trans.Ptr("SKU-25"), Quantity: trans.Ptr(int64(10)), UnitPrice: trans.Ptr(int64(100))},
			},
		},
	})
	require.NoError(t, err)
	poID := po.GetId()

	_, err = poRepo.Update(tCtx, &procurementV1.UpdatePurchaseOrderRequest{
		Id: poID,
		Data: &procurementV1.PurchaseOrder{
			Remark: trans.Ptr("updated-po"),
			Items: []*procurementV1.PurchaseOrderItem{
				{SkuCode: trans.Ptr("SKU-25"), Quantity: trans.Ptr(int64(10)), UnitPrice: trans.Ptr(int64(120))},
			},
		},
	})
	require.NoError(t, err)

	wh, err := poRepo.GetWarehouseCode(tCtx, poID)
	require.NoError(t, err)
	assert.Equal(t, "WH-25", wh)

	require.NoError(t, poRepo.TransitionStatus(tCtx, poID, procurementV1.PurchaseOrder_DRAFT, procurementV1.PurchaseOrder_APPROVED))
	assert.Error(t, poRepo.TransitionStatus(tCtx, poID, procurementV1.PurchaseOrder_DRAFT, procurementV1.PurchaseOrder_APPROVED))

	inFlight, err := poRepo.HasInFlightReplenishment(tCtx, "SKU-25")
	require.NoError(t, err)
	assert.True(t, inFlight)

	lastSup, err := poRepo.LastSupplierForSku(tCtx, "SKU-25")
	require.NoError(t, err)
	assert.Equal(t, "SUP-25", lastSup)

	tx, err := ec.Client().Tx(tCtx)
	require.NoError(t, err)
	items, err := poRepo.GetItemsTx(tCtx, tx, poID)
	require.NoError(t, err)
	require.Len(t, items, 1)
	poItemID := items[0].GetId()
	price := poRepo.GetUnitPriceTx(tCtx, tx, poItemID)
	assert.Equal(t, int64(120), price)
	_, err = poRepo.ApplyReceiptTx(tCtx, tx, poItemID, 4)
	require.NoError(t, err)
	_, _, err = poRepo.ApplyReceiptReturnTx(tCtx, tx, poItemID, 2)
	require.NoError(t, err)
	require.NoError(t, tx.Commit())

	rec, ord, autoDone, err := poRepo.ApplyReceipt(tCtx, poID, "SKU-25", 8)
	require.NoError(t, err)
	assert.Equal(t, int64(10), rec)
	assert.Equal(t, int64(10), ord)
	assert.True(t, autoDone)

	assert.Error(t, poRepo.Delete(tCtx, nil))
	require.NoError(t, poRepo.Delete(tCtx, &procurementV1.DeletePurchaseOrderRequest{
		QueryBy: &procurementV1.DeletePurchaseOrderRequest_Id{Id: poID},
	}))

	// 2. SalesOrderRepo
	soRepo := NewSalesOrderRepo(bctx, ec)
	so, err := soRepo.Create(tCtx, &salesV1.CreateSalesOrderRequest{
		Data: &salesV1.SalesOrder{
			CustomerCode:  trans.Ptr("CUST-25"),
			WarehouseCode: trans.Ptr("WH-25"),
			Items: []*salesV1.SalesOrderItem{
				{SkuCode: trans.Ptr("SKU-25"), Quantity: trans.Ptr(int64(5)), UnitPrice: trans.Ptr(int64(200))},
			},
		},
	})
	require.NoError(t, err)
	soID := so.GetId()

	_, err = soRepo.Update(tCtx, &salesV1.UpdateSalesOrderRequest{
		Id: soID,
		Data: &salesV1.SalesOrder{
			Remark: trans.Ptr("updated-so"),
			Items: []*salesV1.SalesOrderItem{
				{SkuCode: trans.Ptr("SKU-25"), Quantity: trans.Ptr(int64(5)), UnitPrice: trans.Ptr(int64(220))},
			},
		},
	})
	require.NoError(t, err)

	require.NoError(t, soRepo.TransitionStatus(tCtx, soID, salesV1.SalesOrder_DRAFT, salesV1.SalesOrder_APPROVED))
	assert.Error(t, soRepo.TransitionStatus(tCtx, soID, salesV1.SalesOrder_DRAFT, salesV1.SalesOrder_APPROVED))

	tx, err = ec.Client().Tx(tCtx)
	require.NoError(t, err)
	soItems, err := soRepo.GetItemsTx(tCtx, tx, soID)
	require.NoError(t, err)
	require.Len(t, soItems, 1)
	soItemID := soItems[0].GetId()
	_, err = soRepo.ApplyFulfillmentTx(tCtx, tx, soItemID, 3)
	require.NoError(t, err)
	_, _, err = soRepo.ApplyFulfillmentReturnTx(tCtx, tx, soItemID, 1)
	require.NoError(t, err)
	require.NoError(t, tx.Commit())

	_, err = soRepo.RevenueByMonth(tCtx)
	require.NoError(t, err)
	_, err = soRepo.SalesRowsForRanking(tCtx)
	require.NoError(t, err)

	assert.Error(t, soRepo.Delete(tCtx, nil))
	require.NoError(t, soRepo.Delete(tCtx, &salesV1.DeleteSalesOrderRequest{
		QueryBy: &salesV1.DeleteSalesOrderRequest_Id{Id: soID},
	}))

	// 3. PermissionRepo
	permApiRepo := NewPermissionApiRepo(bctx, ec)
	permMenuRepo := NewPermissionMenuRepo(bctx, ec)
	rolePermRepo := NewRolePermissionRepo(bctx, ec)
	permRepo := NewPermissionRepo(bctx, ec, permApiRepo, permMenuRepo, rolePermRepo)

	require.NoError(t, permRepo.BatchCreate(tCtx, []*permissionV1.Permission{
		{Id: trans.Ptr(int64(501)), Name: trans.Ptr("P1"), Code: trans.Ptr("api:p1"), Status: trans.Ptr(permissionV1.Permission_ON), ApiIds: []int64{1, 2}},
		{Id: trans.Ptr(int64(502)), Name: trans.Ptr("P2"), Code: trans.Ptr("menu:p2"), Status: trans.Ptr(permissionV1.Permission_ON), MenuIds: []int64{3, 4}},
	}))

	ids, err := permRepo.GetPermissionIDsByCodes(tCtx, []string{"api:p1", "menu:p2"})
	require.NoError(t, err)
	assert.Len(t, ids, 2)

	tx, err = ec.Client().Tx(tCtx)
	require.NoError(t, err)
	txIDs, err := permRepo.GetPermissionIDsByCodesWithTx(tCtx, tx, []string{"api:p1"})
	require.NoError(t, err)
	assert.Len(t, txIDs, 1)
	require.NoError(t, tx.Commit())

	_, err = permRepo.ListPermissionIdsByCodes(tCtx, []string{"api:p1"})
	require.NoError(t, err)
	_, err = permRepo.ListPermissionCodesByIds(tCtx, []int64{501, 502})
	require.NoError(t, err)
	_, err = permRepo.ListApiIDsByPermissionIDs(tCtx, []int64{501})
	require.NoError(t, err)
	_, err = permRepo.ListApiIDsByPermissionCodes(tCtx, []string{"api:p1"})
	require.NoError(t, err)
	_, err = permRepo.ListMenuIDsByPermissionIDs(tCtx, []int64{502})
	require.NoError(t, err)
	_, err = permRepo.ListMenuIDsByPermissionCodes(tCtx, []string{"menu:p2"})
	require.NoError(t, err)

	require.NoError(t, permRepo.Update(tCtx, &permissionV1.UpdatePermissionRequest{
		Id:   501,
		Data: &permissionV1.Permission{Name: trans.Ptr("P1-Up"), ApiIds: []int64{1}},
	}))

	require.NoError(t, permRepo.CleanPermissionsByCodes(tCtx, []string{"api:p1"}))
	require.NoError(t, permRepo.CleanApiPermissions(tCtx))
	require.NoError(t, permRepo.CleanDataPermissions(tCtx))
	require.NoError(t, permRepo.CleanMenuPermissions(tCtx))

	require.NoError(t, permRepo.Delete(tCtx, &permissionV1.DeletePermissionRequest{
		QueryBy: &permissionV1.DeletePermissionRequest_Code{Code: "menu:p2"},
	}))
}
