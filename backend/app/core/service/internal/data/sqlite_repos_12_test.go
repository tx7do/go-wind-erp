package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"

	approvalV1 "go-wind-erp/api/gen/go/approval/service/v1"
	financeV1 "go-wind-erp/api/gen/go/finance/service/v1"
	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	inventoryV1 "go-wind-erp/api/gen/go/inventory/service/v1"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestCoreRepos_PaymentReceiptPickingAndApproval(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))

	// 1. PaymentRepo
	payRepo := NewPaymentRepo(bctx, ec)
	pay, err := payRepo.Create(tCtx, &financeV1.CreatePaymentRequest{
		Data: &financeV1.Payment{
			PayableId: trans.Ptr(int64(1)),
			Amount:    trans.Ptr(int64(500)),
		},
	})
	require.NoError(t, err)
	_, err = payRepo.List(tCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	_, err = payRepo.Get(tCtx, &financeV1.GetPaymentRequest{QueryBy: &financeV1.GetPaymentRequest_Id{Id: pay.GetId()}})
	require.NoError(t, err)
	_, err = payRepo.Count(tCtx, nil)
	require.NoError(t, err)
	_, err = payRepo.ListApplied(tCtx)
	require.NoError(t, err)

	// 2. ReceiptRepo
	recRepo := NewReceiptRepo(bctx, ec)
	rec, err := recRepo.Create(tCtx, &financeV1.CreateReceiptRequest{
		Data: &financeV1.Receipt{
			ReceivableId: trans.Ptr(int64(1)),
			Amount:       trans.Ptr(int64(700)),
		},
	})
	require.NoError(t, err)
	_, err = recRepo.List(tCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	_, err = recRepo.Get(tCtx, &financeV1.GetReceiptRequest{QueryBy: &financeV1.GetReceiptRequest_Id{Id: rec.GetId()}})
	require.NoError(t, err)
	_, err = recRepo.Count(tCtx, nil)
	require.NoError(t, err)
	_, err = recRepo.ListApplied(tCtx)
	require.NoError(t, err)

	// 3. StockPickingRepo
	whRepo := NewWarehouseRepo(bctx, ec)
	_, err = whRepo.Create(tCtx, &inventoryV1.CreateWarehouseRequest{
		Data: &inventoryV1.Warehouse{Code: trans.Ptr("WH-12"), Name: trans.Ptr("12号仓")},
	})
	require.NoError(t, err)
	locRepo := NewLocationRepo(bctx, ec)
	srcID, err := locRepo.CreateInternalLocation(tCtx, "WH-12")
	require.NoError(t, err)
	dstID, err := locRepo.CreateInternalLocation(tCtx, "WH-12")
	require.NoError(t, err)
	moveRepo := NewStockMoveRepo(bctx, ec)
	pickRepo := NewStockPickingRepo(bctx, ec, moveRepo)

	pick, err := pickRepo.Create(tCtx, &inventoryV1.CreateStockPickingRequest{
		Data: &inventoryV1.StockPicking{
			PickingType:           inventoryV1.StockPicking_INTERNAL.Enum(),
			SourceLocationId:      trans.Ptr(srcID),
			DestinationLocationId: trans.Ptr(dstID),
			Moves: []*inventoryV1.StockMove{
				{ProductCode: trans.Ptr("SKU-12"), PlannedQuantity: trans.Ptr(int64(5))},
			},
		},
	})
	require.NoError(t, err)
	pid := pick.GetId()
	ok, err := pickRepo.IsExist(tCtx, pid)
	require.NoError(t, err)
	assert.True(t, ok)
	_, err = pickRepo.List(tCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	_, err = pickRepo.Get(tCtx, &inventoryV1.GetStockPickingRequest{QueryBy: &inventoryV1.GetStockPickingRequest_Id{Id: pid}})
	require.NoError(t, err)
	_, err = pickRepo.Count(tCtx, nil)
	require.NoError(t, err)
	_, err = pickRepo.GetOutgoingPickingIDs(tCtx)
	require.NoError(t, err)
	require.NoError(t, pickRepo.Delete(tCtx, &inventoryV1.DeleteStockPickingRequest{QueryBy: &inventoryV1.DeleteStockPickingRequest_Id{Id: pid}}))

	// 4. ApprovalRequestRepo
	arRepo := NewApprovalRequestRepo(bctx, ec)
	ar, err := arRepo.Create(tCtx, &approvalV1.CreateApprovalRequestRequest{
		Data: &approvalV1.ApprovalRequest{
			Title:   trans.Ptr("审批12"),
			BizType: trans.Ptr("PURCHASE_ORDER"),
			BizRef:  trans.Ptr("PO:12"),
		},
	})
	require.NoError(t, err)
	aid := ar.GetId()
	ok, err = arRepo.IsExist(tCtx, aid)
	require.NoError(t, err)
	assert.True(t, ok)
	_, err = arRepo.List(tCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	_, err = arRepo.Get(tCtx, &approvalV1.GetApprovalRequestRequest{QueryBy: &approvalV1.GetApprovalRequestRequest_Id{Id: aid}})
	require.NoError(t, err)
	_, err = arRepo.Count(tCtx, nil)
	require.NoError(t, err)
	hasPending, err := arRepo.HasPendingByBizRef(tCtx, "PO:12")
	require.NoError(t, err)
	assert.True(t, hasPending)
	_, _, _, err = arRepo.PendingStepsByBizRef(tCtx, "PO:12")
	require.NoError(t, err)
}
