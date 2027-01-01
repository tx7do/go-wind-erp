package service

import (
	"testing"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"

	"go-wind-erp/app/core/service/internal/data"
	appViewer "go-wind-erp/pkg/entgo/viewer"

	inventoryV1 "go-wind-erp/api/gen/go/inventory/service/v1"
)

func TestCoreServices_Batch9_StockPickingAndBillingGuard(t *testing.T) {
	ctx, bctx, ec := newCoreTestEnv(t)
	ctx = appViewer.NewAnonymousTenantViewerContext(ctx, 1, "test-tenant")

	locRepo := data.NewLocationRepo(bctx, ec)
	require.NoError(t, locRepo.CreateSupplierLocation(ctx))
	require.NoError(t, locRepo.CreateCustomerLocation(ctx))
	require.NoError(t, locRepo.CreateInventoryLossLocation(ctx))

	whRepo := data.NewWarehouseRepo(bctx, ec)
	whSvc := NewWarehouseService(bctx, whRepo, locRepo)
	_, err := whSvc.Create(ctx, &inventoryV1.CreateWarehouseRequest{
		Data: &inventoryV1.Warehouse{Code: trans.Ptr("WH-1"), Name: trans.Ptr("Main WH")},
	})
	require.NoError(t, err)
	_, err = whSvc.Create(ctx, &inventoryV1.CreateWarehouseRequest{
		Data: &inventoryV1.Warehouse{Code: trans.Ptr("WH-2"), Name: trans.Ptr("Sub WH")},
	})
	require.NoError(t, err)

	wh1LocID, err := locRepo.GetLocationID(ctx, "WH-1")
	require.NoError(t, err)
	wh2LocID, err := locRepo.GetLocationID(ctx, "WH-2")
	require.NoError(t, err)

	spRepo := data.NewStockPickingRepo(bctx, ec, data.NewStockMoveRepo(bctx, ec))
	sqRepo := data.NewStockQuantRepo(bctx, ec)
	smlRepo := data.NewStockMoveLineRepo(bctx, ec)
	lotRepo := data.NewStockLotRepo(bctx, ec)
	accRepo := data.NewAccountRepo(bctx, ec)
	accRepo.SeedIfEmpty(ctx)
	jRepo := data.NewJournalRepo(bctx, ec, accRepo)
	jp := newJournalPoster(jRepo, log.NewHelper(log.DefaultLogger))
	poRepo := data.NewPurchaseOrderRepo(bctx, ec)
	soRepo := data.NewSalesOrderRepo(bctx, ec)
	arRepo := data.NewReceivableRepo(bctx, ec)
	apRepo := data.NewPayableRepo(bctx, ec)
	aprRepo := data.NewApprovalRequestRepo(bctx, ec)
	recRepo := data.NewInternalMessageRecipientRepo(bctx, ec)
	msgRepo := data.NewInternalMessageRepo(bctx, ec, recRepo)

	pickingSvc := NewStockPickingService(
		bctx, spRepo, sqRepo, smlRepo, lotRepo, jp,
		poRepo, soRepo, arRepo, apRepo, aprRepo, locRepo, msgRepo, recRepo,
	)

	// Guard checks on Create
	_, err = pickingSvc.Create(ctx, nil)
	require.Error(t, err)
	_, err = pickingSvc.Create(ctx, &inventoryV1.CreateStockPickingRequest{
		Data: &inventoryV1.StockPicking{PickingType: inventoryV1.StockPicking_INCOMING.Enum()},
	})
	require.Error(t, err)
	_, err = pickingSvc.Create(ctx, &inventoryV1.CreateStockPickingRequest{
		Data: &inventoryV1.StockPicking{PickingType: inventoryV1.StockPicking_OUTGOING.Enum()},
	})
	require.Error(t, err)
	_, err = pickingSvc.Create(ctx, &inventoryV1.CreateStockPickingRequest{
		Data: &inventoryV1.StockPicking{PickingType: inventoryV1.StockPicking_INTERNAL.Enum(), FromWarehouseCode: trans.Ptr("WH-1"), ToWarehouseCode: trans.Ptr("WH-1")},
	})
	require.Error(t, err)
	// Mixed sign adjustment rejected
	_, err = pickingSvc.Create(ctx, &inventoryV1.CreateStockPickingRequest{
		Data: &inventoryV1.StockPicking{
			PickingType:       inventoryV1.StockPicking_INVENTORY_ADJUSTMENT.Enum(),
			FromWarehouseCode: trans.Ptr("WH-1"),
			Moves: []*inventoryV1.StockMove{
				{ProductCode: trans.Ptr("SKU-INV-1"), PlannedQuantity: trans.Ptr(int64(5))},
				{ProductCode: trans.Ptr("SKU-INV-2"), PlannedQuantity: trans.Ptr(int64(-2))},
			},
		},
	})
	require.Error(t, err)

	// 1) Inventory Adjustment Gain (+10 into WH-1)
	_, err = pickingSvc.Create(ctx, &inventoryV1.CreateStockPickingRequest{
		Data: &inventoryV1.StockPicking{
			PickingType:       inventoryV1.StockPicking_INVENTORY_ADJUSTMENT.Enum(),
			FromWarehouseCode: trans.Ptr("WH-1"),
			Moves: []*inventoryV1.StockMove{
				{ProductCode: trans.Ptr("SKU-INV-1"), PlannedQuantity: trans.Ptr(int64(10))},
			},
		},
	})
	require.NoError(t, err)

	list1, err := pickingSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, list1.Items, 1)
	gainID := list1.Items[0].GetId()
	cnt, err := pickingSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, int64(1), cnt.GetCount())

	_, err = pickingSvc.Confirm(ctx, &inventoryV1.ConfirmStockPickingRequest{Id: gainID})
	require.NoError(t, err)
	_, err = pickingSvc.Validate(ctx, &inventoryV1.ValidateStockPickingRequest{Id: gainID})
	require.NoError(t, err)

	// 2) Inventory Adjustment Loss (-2 from WH-1)
	_, err = pickingSvc.Create(ctx, &inventoryV1.CreateStockPickingRequest{
		Data: &inventoryV1.StockPicking{
			PickingType:       inventoryV1.StockPicking_INVENTORY_ADJUSTMENT.Enum(),
			FromWarehouseCode: trans.Ptr("WH-1"),
			Moves: []*inventoryV1.StockMove{
				{ProductCode: trans.Ptr("SKU-INV-1"), PlannedQuantity: trans.Ptr(int64(-2))},
			},
		},
	})
	require.NoError(t, err)

	list2, err := pickingSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	var lossID int64
	for _, it := range list2.Items {
		if it.GetId() != gainID {
			lossID = it.GetId()
		}
	}
	require.NotZero(t, lossID)
	_, err = pickingSvc.Confirm(ctx, &inventoryV1.ConfirmStockPickingRequest{Id: lossID})
	require.NoError(t, err)
	_, err = pickingSvc.Validate(ctx, &inventoryV1.ValidateStockPickingRequest{Id: lossID})
	require.NoError(t, err)

	// 3) Internal Transfer (3 units from WH-1 -> WH-2)
	_, err = pickingSvc.Create(ctx, &inventoryV1.CreateStockPickingRequest{
		Data: &inventoryV1.StockPicking{
			PickingType:       inventoryV1.StockPicking_INTERNAL.Enum(),
			FromWarehouseCode: trans.Ptr("WH-1"),
			ToWarehouseCode:   trans.Ptr("WH-2"),
			Moves: []*inventoryV1.StockMove{
				{ProductCode: trans.Ptr("SKU-INV-1"), PlannedQuantity: trans.Ptr(int64(3))},
			},
		},
	})
	require.NoError(t, err)

	list3, err := pickingSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	var xferID int64
	for _, it := range list3.Items {
		if it.GetId() != gainID && it.GetId() != lossID {
			xferID = it.GetId()
		}
	}
	require.NotZero(t, xferID)
	_, err = pickingSvc.Confirm(ctx, &inventoryV1.ConfirmStockPickingRequest{Id: xferID})
	require.NoError(t, err)
	_, err = pickingSvc.Validate(ctx, &inventoryV1.ValidateStockPickingRequest{Id: xferID})
	require.NoError(t, err)

	// Verify stock_quant balances: WH-1 = 10 - 2 - 3 = 5, WH-2 = 3
	quants, err := sqRepo.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	var wh1Qty, wh2Qty int64
	for _, q := range quants.Items {
		if q.GetLocationId() == wh1LocID && q.GetProductCode() == "SKU-INV-1" {
			wh1Qty = q.GetQuantity()
		}
		if q.GetLocationId() == wh2LocID && q.GetProductCode() == "SKU-INV-1" {
			wh2Qty = q.GetQuantity()
		}
	}
	assert.Equal(t, int64(5), wh1Qty)
	assert.Equal(t, int64(3), wh2Qty)

	// 4) Cancel a draft picking
	_, err = pickingSvc.Create(ctx, &inventoryV1.CreateStockPickingRequest{
		Data: &inventoryV1.StockPicking{
			PickingType:       inventoryV1.StockPicking_INTERNAL.Enum(),
			FromWarehouseCode: trans.Ptr("WH-1"),
			ToWarehouseCode:   trans.Ptr("WH-2"),
			Moves: []*inventoryV1.StockMove{
				{ProductCode: trans.Ptr("SKU-INV-2"), PlannedQuantity: trans.Ptr(int64(2))},
			},
		},
	})
	require.NoError(t, err)
	list4, err := pickingSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	var draftID int64
	for _, it := range list4.Items {
		if it.GetId() != gainID && it.GetId() != lossID && it.GetId() != xferID {
			draftID = it.GetId()
		}
	}
	require.NotZero(t, draftID)
	_, err = pickingSvc.Cancel(ctx, &inventoryV1.CancelStockPickingRequest{Id: draftID})
	require.NoError(t, err)

	// Return error checks
	_, err = pickingSvc.CreateSalesReturn(ctx, nil)
	require.Error(t, err)
	_, err = pickingSvc.CreatePurchaseReturn(ctx, nil)
	require.Error(t, err)

	// BillingGuard with real tenant viewer
	planRepo := data.NewPlanRepo(bctx, ec)
	subRepo := data.NewSubscriptionRepo(bctx, ec)
	bg := NewBillingGuard(bctx, subRepo, planRepo, nil, poRepo, soRepo)
	tCtx := appViewer.NewAnonymousTenantViewerContext(ctx, 77, "t77")
	require.NoError(t, bg.EnsureCanCreateOrder(tCtx))

	// Expired subscription -> 409 Conflict
	_, err = ec.Client().Subscription.Create().
		SetTenantID(77).
		SetPlanCode("PRO").
		SetPeriodEnd(time.Now().Add(-24 * time.Hour)).
		Save(tCtx)
	require.NoError(t, err)
	require.Error(t, bg.EnsureCanCreateOrder(tCtx))
	require.Error(t, bg.EnsureCanCreateUser(tCtx))
}
