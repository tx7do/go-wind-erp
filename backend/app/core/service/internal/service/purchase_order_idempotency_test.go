package service

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	entCrud "github.com/tx7do/go-crud/entgo"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	"go-wind-erp/app/core/service/internal/data"
	"go-wind-erp/app/core/service/internal/data/ent"
	"go-wind-erp/app/core/service/internal/data/ent/payable"
	"go-wind-erp/app/core/service/internal/data/ent/stockpicking"
	appViewer "go-wind-erp/pkg/entgo/viewer"

	approvalV1 "go-wind-erp/api/gen/go/approval/service/v1"
	financeV1 "go-wind-erp/api/gen/go/finance/service/v1"
	inventoryV1 "go-wind-erp/api/gen/go/inventory/service/v1"
	procurementV1 "go-wind-erp/api/gen/go/procurement/service/v1"
)

type poTestFixture struct {
	tCtx        context.Context
	creatorCtx  context.Context
	approverCtx context.Context
	ec          *entCrud.EntClient[*ent.Client]
	poRepo      *data.PurchaseOrderRepo
	apRepo      *data.PayableRepo
	spRepo      *data.StockPickingRepo
	aprRepo     *data.ApprovalRequestRepo
	locRepo     *data.LocationRepo
	poSvc       *PurchaseOrderService
	aprSvc      *ApprovalRequestService
}

func newPOTestFixture(t *testing.T) *poTestFixture {
	t.Helper()
	ctx, bctx, ec := newCoreTestEnv(t)
	return buildPOTestFixture(t, ctx, bctx, ec)
}

func buildPOTestFixture(t *testing.T, ctx context.Context, bctx *bootstrap.Context, ec *entCrud.EntClient[*ent.Client]) *poTestFixture {
	t.Helper()
	tCtx := appViewer.NewAnonymousTenantViewerContext(ctx, 1, "t1")
	creatorCtx := viewer.WithContext(tCtx, appViewer.NewUserViewer(1, 1, 0, "", 0))
	approverCtx := viewer.WithContext(tCtx, appViewer.NewUserViewer(2, 1, 0, "", 0))

	locRepo := data.NewLocationRepo(bctx, ec)
	require.NoError(t, locRepo.CreateSupplierLocation(tCtx))
	require.NoError(t, locRepo.CreateCustomerLocation(tCtx))
	require.NoError(t, locRepo.CreateInventoryLossLocation(tCtx))

	whRepo := data.NewWarehouseRepo(bctx, ec)
	whSvc := NewWarehouseService(bctx, whRepo, locRepo)
	_, err := whSvc.Create(tCtx, &inventoryV1.CreateWarehouseRequest{
		Data: &inventoryV1.Warehouse{Code: trans.Ptr("WH-IDEM"), Name: trans.Ptr("Idempotency WH")},
	})
	require.NoError(t, err)

	poRepo := data.NewPurchaseOrderRepo(bctx, ec)
	soRepo := data.NewSalesOrderRepo(bctx, ec)
	aprRepo := data.NewApprovalRequestRepo(bctx, ec)
	afRepo := data.NewApprovalFlowRepo(bctx, ec)
	apRepo := data.NewPayableRepo(bctx, ec)
	arRepo := data.NewReceivableRepo(bctx, ec)
	custRepo := data.NewCustomerRepo(bctx, ec)
	sqRepo := data.NewStockQuantRepo(bctx, ec)
	spRepo := data.NewStockPickingRepo(bctx, ec, data.NewStockMoveRepo(bctx, ec))
	recRepo := data.NewInternalMessageRecipientRepo(bctx, ec)
	msgRepo := data.NewInternalMessageRepo(bctx, ec, recRepo)
	accRepo := data.NewAccountRepo(bctx, ec)
	accRepo.SeedIfEmpty(tCtx)
	jRepo := data.NewJournalRepo(bctx, ec, accRepo)
	jp := newJournalPoster(jRepo, log.NewHelper(log.DefaultLogger))
	bg := NewBillingGuard(bctx, data.NewSubscriptionRepo(bctx, ec), data.NewPlanRepo(bctx, ec), nil, poRepo, soRepo)

	poSvc := NewPurchaseOrderService(bctx, poRepo, aprRepo, apRepo, bg, sqRepo, locRepo, spRepo)
	soSvc := NewSalesOrderService(bctx, soRepo, aprRepo, arRepo, custRepo, bg, locRepo, spRepo, jp)
	pmSvc := NewPaymentService(bctx, data.NewPaymentRepo(bctx, ec), apRepo, aprRepo, jp)
	rcSvc := NewReceiptService(bctx, data.NewReceiptRepo(bctx, ec), arRepo, aprRepo, jp)
	aprSvc := NewApprovalRequestService(bctx, aprRepo, afRepo, poSvc, soSvc, pmSvc, rcSvc, msgRepo, recRepo)

	return &poTestFixture{
		tCtx:        tCtx,
		creatorCtx:  creatorCtx,
		approverCtx: approverCtx,
		ec:          ec,
		poRepo:      poRepo,
		apRepo:      apRepo,
		spRepo:      spRepo,
		aprRepo:     aprRepo,
		locRepo:     locRepo,
		poSvc:       poSvc,
		aprSvc:      aprSvc,
	}
}

func (f *poTestFixture) createAndSubmitPO(t *testing.T) int64 {
	t.Helper()
	_, err := f.poSvc.Create(f.creatorCtx, &procurementV1.CreatePurchaseOrderRequest{
		Data: &procurementV1.PurchaseOrder{
			SupplierCode:  trans.Ptr("SUP-IDEM"),
			WarehouseCode: trans.Ptr("WH-IDEM"),
			Items: []*procurementV1.PurchaseOrderItem{
				{SkuCode: trans.Ptr("SKU-IDEM"), Quantity: trans.Ptr(int64(10)), UnitPrice: trans.Ptr(int64(100))},
			},
		},
	})
	require.NoError(t, err)

	list, err := f.poSvc.List(f.tCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.NotEmpty(t, list.Items)
	poID := list.Items[len(list.Items)-1].GetId()

	_, err = f.poSvc.Submit(f.creatorCtx, &procurementV1.SubmitPurchaseOrderRequest{Id: poID})
	require.NoError(t, err)
	return poID
}

func (f *poTestFixture) countPayablesForPO(t *testing.T, poID int64) int {
	t.Helper()
	n, err := f.ec.Client().Payable.Query().
		Where(payable.PoRefEQ(fmt.Sprintf(poApprovalBizRef, poID))).
		Count(f.tCtx)
	require.NoError(t, err)
	return n
}

func (f *poTestFixture) countPickingsForPO(t *testing.T, poID int64) int {
	t.Helper()
	n, err := f.ec.Client().StockPicking.Query().
		Where(stockpicking.PurchaseOrderIDEQ(poID)).
		Count(f.tCtx)
	require.NoError(t, err)
	return n
}

// TestPurchaseOrderApprove_SequentialAndConcurrentRetry_NoDuplicates
// 验证状态机 + 条件 UPDATE 是否能阻止顺序重试和并发重试产生重复记录。
func TestPurchaseOrderApprove_SequentialAndConcurrentRetry_NoDuplicates(t *testing.T) {
	t.Run("sequential retry rejected with no duplicate downstream records", func(t *testing.T) {
		f := newPOTestFixture(t)
		poID := f.createAndSubmitPO(t)

		_, err := f.poSvc.Approve(f.approverCtx, &procurementV1.ApprovePurchaseOrderRequest{Id: poID})
		require.NoError(t, err)

		// 重试 Approve 应被状态机/条件 UPDATE 拒绝
		_, err = f.poSvc.Approve(f.approverCtx, &procurementV1.ApprovePurchaseOrderRequest{Id: poID})
		require.Error(t, err)
		t.Logf("second Approve returned error: %v", err)

		assert.Equal(t, 1, f.countPayablesForPO(t, poID))
		assert.Equal(t, 1, f.countPickingsForPO(t, poID))
	})

	t.Run("concurrent retry allows only one approve with no duplicates", func(t *testing.T) {
		f := newPOTestFixture(t)
		poID := f.createAndSubmitPO(t)

		const workers = 5
		var okCount, errCount atomic.Int32
		var wg sync.WaitGroup
		start := make(chan struct{})

		for i := 0; i < workers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				_, err := f.poSvc.Approve(f.approverCtx, &procurementV1.ApprovePurchaseOrderRequest{Id: poID})
				if err == nil {
					okCount.Add(1)
				} else {
					errCount.Add(1)
				}
			}()
		}
		close(start)
		wg.Wait()

		t.Logf("concurrent Approve: ok=%d err=%d payables=%d pickings=%d",
			okCount.Load(), errCount.Load(), f.countPayablesForPO(t, poID), f.countPickingsForPO(t, poID))
		assert.Equal(t, int32(1), okCount.Load())
		assert.Equal(t, int32(workers-1), errCount.Load())
		assert.Equal(t, 1, f.countPayablesForPO(t, poID))
		assert.Equal(t, 1, f.countPickingsForPO(t, poID))
	})
}

// TestPurchaseOrderApprove_MidFlowTimeout_AtomicRollbackAndSafeRetry
// 模拟在 PO 状态迁移后，创建应付单或入库拣货单时发生超时（context.DeadlineExceeded）。
// 验证修复后的原子事务语义：
// 1. 首次 Approve 返回错误（不再静默吞掉）；
// 2. 事务整体回滚，PO 仍为 SUBMITTED，应付单和入库拣货单均为 0（无部分成功）；
// 3. 随后重试 Approve 成功，PO 变为 APPROVED，应付单和入库拣货单恰好各 1 条。
func TestPurchaseOrderApprove_MidFlowTimeout_AtomicRollbackAndSafeRetry(t *testing.T) {
	t.Run("timeout on payable creation rolls back cleanly and retry succeeds", func(t *testing.T) {
		f := newPOTestFixture(t)
		poID := f.createAndSubmitPO(t)

		var injected atomic.Bool
		f.ec.Client().Payable.Use(func(next ent.Mutator) ent.Mutator {
			return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
				if m.Op().Is(ent.OpCreate) && injected.CompareAndSwap(false, true) {
					return nil, context.DeadlineExceeded
				}
				return next.Mutate(ctx, m)
			})
		})

		firstErr := f.callApprove(poID)
		poAfterFail, err := f.poSvc.Get(f.tCtx, &procurementV1.GetPurchaseOrderRequest{
			QueryBy: &procurementV1.GetPurchaseOrderRequest_Id{Id: poID},
		})
		require.NoError(t, err)
		payablesAfterFail := f.countPayablesForPO(t, poID)
		pickingsAfterFail := f.countPickingsForPO(t, poID)

		assert.Error(t, firstErr, "payable creation timeout must be returned to caller")
		assert.Equal(t, procurementV1.PurchaseOrder_SUBMITTED, poAfterFail.GetStatus(), "PO status must roll back")
		assert.Equal(t, 0, payablesAfterFail, "no payable after rollback")
		assert.Equal(t, 0, pickingsAfterFail, "no inbound picking after rollback")

		// 安全重试：应完整成功且各生成 1 条记录
		retryErr := f.callApprove(poID)
		require.NoError(t, retryErr)
		poAfterRetry, err := f.poSvc.Get(f.tCtx, &procurementV1.GetPurchaseOrderRequest{
			QueryBy: &procurementV1.GetPurchaseOrderRequest_Id{Id: poID},
		})
		require.NoError(t, err)

		assert.Equal(t, procurementV1.PurchaseOrder_APPROVED, poAfterRetry.GetStatus())
		assert.Equal(t, 1, f.countPayablesForPO(t, poID))
		assert.Equal(t, 1, f.countPickingsForPO(t, poID))
	})

	t.Run("timeout on inbound picking creation rolls back cleanly and retry succeeds", func(t *testing.T) {
		f := newPOTestFixture(t)
		poID := f.createAndSubmitPO(t)

		var injected atomic.Bool
		f.ec.Client().StockPicking.Use(func(next ent.Mutator) ent.Mutator {
			return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
				if m.Op().Is(ent.OpCreate) && injected.CompareAndSwap(false, true) {
					return nil, context.DeadlineExceeded
				}
				return next.Mutate(ctx, m)
			})
		})

		firstErr := f.callApprove(poID)
		poAfterFail, err := f.poSvc.Get(f.tCtx, &procurementV1.GetPurchaseOrderRequest{
			QueryBy: &procurementV1.GetPurchaseOrderRequest_Id{Id: poID},
		})
		require.NoError(t, err)
		payablesAfterFail := f.countPayablesForPO(t, poID)
		pickingsAfterFail := f.countPickingsForPO(t, poID)

		assert.Error(t, firstErr, "picking creation timeout must be returned to caller")
		assert.Equal(t, procurementV1.PurchaseOrder_SUBMITTED, poAfterFail.GetStatus(), "PO status must roll back")
		assert.Equal(t, 0, payablesAfterFail, "payable must roll back when picking fails")
		assert.Equal(t, 0, pickingsAfterFail, "no inbound picking after rollback")

		// 安全重试：应完整成功且各生成 1 条记录
		retryErr := f.callApprove(poID)
		require.NoError(t, retryErr)
		poAfterRetry, err := f.poSvc.Get(f.tCtx, &procurementV1.GetPurchaseOrderRequest{
			QueryBy: &procurementV1.GetPurchaseOrderRequest_Id{Id: poID},
		})
		require.NoError(t, err)

		assert.Equal(t, procurementV1.PurchaseOrder_APPROVED, poAfterRetry.GetStatus())
		assert.Equal(t, 1, f.countPayablesForPO(t, poID))
		assert.Equal(t, 1, f.countPickingsForPO(t, poID))
	})
}

// TestPurchaseOrderApprove_DownstreamRetry_PreventDuplicates
// 验证下游创建若被重试/人工补建，幂等防重检查会返回 Conflict 且不产生重复记录。
func TestPurchaseOrderApprove_DownstreamRetry_PreventDuplicates(t *testing.T) {
	f := newPOTestFixture(t)
	poID := f.createAndSubmitPO(t)
	poRef := fmt.Sprintf(poApprovalBizRef, poID)

	// 首次审批正常生成 1 条应付单 + 1 条入库拣货单
	require.NoError(t, f.callApprove(poID))
	require.Equal(t, 1, f.countPayablesForPO(t, poID))
	require.Equal(t, 1, f.countPickingsForPO(t, poID))

	// 模拟补偿/人工补建重复创建应付单 -> 应被拦截
	_, apErr := f.apRepo.Create(f.approverCtx, &financeV1.CreatePayableRequest{
		Data: &financeV1.Payable{
			PoRef:        trans.Ptr(poRef),
			SupplierCode: trans.Ptr("SUP-IDEM"),
			Amount:       trans.Ptr(int64(1000)),
		},
	})
	require.Error(t, apErr, "duplicate payable for same po_ref must be rejected")

	// 模拟补偿/人工补建重复创建入库拣货单 -> 应被拦截
	sourceLocID, err := f.locRepo.GetSupplierLocationID(f.approverCtx)
	require.NoError(t, err)
	destLocID, err := f.locRepo.GetLocationID(f.approverCtx, "WH-IDEM")
	require.NoError(t, err)
	_, spErr := f.spRepo.Create(f.approverCtx, &inventoryV1.CreateStockPickingRequest{
		Data: &inventoryV1.StockPicking{
			PickingType:           inventoryV1.StockPicking_INCOMING.Enum(),
			SourceLocationId:      trans.Ptr(sourceLocID),
			DestinationLocationId: trans.Ptr(destLocID),
			PurchaseOrderId:       trans.Ptr(poID),
			PartnerCode:           trans.Ptr("SUP-IDEM"),
		},
	})
	require.Error(t, spErr, "duplicate incoming picking for same po_id must be rejected")

	assert.Equal(t, 1, f.countPayablesForPO(t, poID), "no duplicate payable allowed")
	assert.Equal(t, 1, f.countPickingsForPO(t, poID), "no duplicate inbound picking allowed")
}

func (f *poTestFixture) findApprovalIDForPO(t *testing.T, poID int64) int64 {
	t.Helper()
	list, err := f.aprRepo.List(f.tCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	wantRef := fmt.Sprintf(poApprovalBizRef, poID)
	for _, it := range list.Items {
		if it.GetBizType() == poApprovalBizType && it.GetBizRef() == wantRef {
			return it.GetId()
		}
	}
	t.Fatalf("approval request not found for po %d", poID)
	return 0
}

// TestApprovalCenterApprove_MidFlowTimeout_RollbackAndSafeRetry
// 验证经审批中心审批采购单时，下游创建超时不会留下脏状态，且重试可完整成功。
func TestApprovalCenterApprove_MidFlowTimeout_RollbackAndSafeRetry(t *testing.T) {
	f := newPOTestFixture(t)
	poID := f.createAndSubmitPO(t)
	aprID := f.findApprovalIDForPO(t, poID)

	var injected atomic.Bool
	f.ec.Client().StockPicking.Use(func(next ent.Mutator) ent.Mutator {
		return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
			if m.Op().Is(ent.OpCreate) && injected.CompareAndSwap(false, true) {
				return nil, context.DeadlineExceeded
			}
			return next.Mutate(ctx, m)
		})
	})

	// 首次审批中心通过：拣货单超时 -> PO 回滚，审批单也保持 PENDING
	firstErr := f.callApprovalApprove(aprID)
	require.Error(t, firstErr)

	poAfterFail, err := f.poSvc.Get(f.tCtx, &procurementV1.GetPurchaseOrderRequest{
		QueryBy: &procurementV1.GetPurchaseOrderRequest_Id{Id: poID},
	})
	require.NoError(t, err)
	assert.Equal(t, procurementV1.PurchaseOrder_SUBMITTED, poAfterFail.GetStatus())
	assert.Equal(t, 0, f.countPayablesForPO(t, poID))
	assert.Equal(t, 0, f.countPickingsForPO(t, poID))

	// 重试审批中心通过：全部成功且无重复
	require.NoError(t, f.callApprovalApprove(aprID))

	poAfterRetry, err := f.poSvc.Get(f.tCtx, &procurementV1.GetPurchaseOrderRequest{
		QueryBy: &procurementV1.GetPurchaseOrderRequest_Id{Id: poID},
	})
	require.NoError(t, err)
	assert.Equal(t, procurementV1.PurchaseOrder_APPROVED, poAfterRetry.GetStatus())
	assert.Equal(t, 1, f.countPayablesForPO(t, poID))
	assert.Equal(t, 1, f.countPickingsForPO(t, poID))
}

// TestApprovalCenterAndDirectApprove_ConcurrentRace_NoDuplicates
// 验证管理端直审与审批中心并发触发时，PO 只批准一次且下游各仅 1 条记录。
func TestApprovalCenterAndDirectApprove_ConcurrentRace_NoDuplicates(t *testing.T) {
	f := newPOTestFixture(t)
	poID := f.createAndSubmitPO(t)
	aprID := f.findApprovalIDForPO(t, poID)

	var okCount, errCount atomic.Int32
	var wg sync.WaitGroup
	start := make(chan struct{})

	wg.Add(2)
	go func() {
		defer wg.Done()
		<-start
		if f.callApprove(poID) == nil {
			okCount.Add(1)
		} else {
			errCount.Add(1)
		}
	}()
	go func() {
		defer wg.Done()
		<-start
		if f.callApprovalApprove(aprID) == nil {
			okCount.Add(1)
		} else {
			errCount.Add(1)
		}
	}()
	close(start)
	wg.Wait()

	assert.Equal(t, int32(1), okCount.Load())
	assert.Equal(t, int32(1), errCount.Load())
	assert.Equal(t, 1, f.countPayablesForPO(t, poID))
	assert.Equal(t, 1, f.countPickingsForPO(t, poID))
}

func (f *poTestFixture) callApprove(poID int64) error {
	_, err := f.poSvc.Approve(f.approverCtx, &procurementV1.ApprovePurchaseOrderRequest{Id: poID})
	return err
}

func (f *poTestFixture) callApprovalApprove(aprID int64) error {
	_, err := f.aprSvc.Approve(f.approverCtx, &approvalV1.ApproveApprovalRequestRequest{Id: aprID})
	return err
}
