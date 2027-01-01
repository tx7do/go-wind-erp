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

	"go-wind-erp/app/core/service/internal/data"
	"go-wind-erp/app/core/service/internal/data/ent"
	"go-wind-erp/app/core/service/internal/data/ent/receivable"
	"go-wind-erp/app/core/service/internal/data/ent/stockpicking"
	appViewer "go-wind-erp/pkg/entgo/viewer"

	approvalV1 "go-wind-erp/api/gen/go/approval/service/v1"
	financeV1 "go-wind-erp/api/gen/go/finance/service/v1"
	inventoryV1 "go-wind-erp/api/gen/go/inventory/service/v1"
	salesV1 "go-wind-erp/api/gen/go/sales/service/v1"
)

type soTestFixture struct {
	tCtx        context.Context
	creatorCtx  context.Context
	approverCtx context.Context
	ec          *entCrud.EntClient[*ent.Client]
	soRepo      *data.SalesOrderRepo
	arRepo      *data.ReceivableRepo
	spRepo      *data.StockPickingRepo
	aprRepo     *data.ApprovalRequestRepo
	soSvc       *SalesOrderService
	aprSvc      *ApprovalRequestService
}

func newSOTestFixture(t *testing.T) *soTestFixture {
	t.Helper()
	ctx, bctx, ec := newCoreTestEnv(t)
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
		Data: &inventoryV1.Warehouse{Code: trans.Ptr("WH-SO"), Name: trans.Ptr("SO WH")},
	})
	require.NoError(t, err)

	custRepo := data.NewCustomerRepo(bctx, ec)
	custSvc := NewCustomerService(bctx, custRepo)
	_, err = custSvc.Create(tCtx, &salesV1.CreateCustomerRequest{
		Data: &salesV1.Customer{Code: trans.Ptr("CUST-SO"), Name: trans.Ptr("SO Cust"), CreditLimit: trans.Ptr(int64(100000))},
	})
	require.NoError(t, err)

	poRepo := data.NewPurchaseOrderRepo(bctx, ec)
	soRepo := data.NewSalesOrderRepo(bctx, ec)
	aprRepo := data.NewApprovalRequestRepo(bctx, ec)
	afRepo := data.NewApprovalFlowRepo(bctx, ec)
	apRepo := data.NewPayableRepo(bctx, ec)
	arRepo := data.NewReceivableRepo(bctx, ec)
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

	return &soTestFixture{
		tCtx:        tCtx,
		creatorCtx:  creatorCtx,
		approverCtx: approverCtx,
		ec:          ec,
		soRepo:      soRepo,
		arRepo:      arRepo,
		spRepo:      spRepo,
		aprRepo:     aprRepo,
		soSvc:       soSvc,
		aprSvc:      aprSvc,
	}
}

func (f *soTestFixture) createAndSubmitSO(t *testing.T) int64 {
	t.Helper()
	_, err := f.soSvc.Create(f.creatorCtx, &salesV1.CreateSalesOrderRequest{
		Data: &salesV1.SalesOrder{
			CustomerCode:  trans.Ptr("CUST-SO"),
			WarehouseCode: trans.Ptr("WH-SO"),
			Items: []*salesV1.SalesOrderItem{
				{SkuCode: trans.Ptr("SKU-SO"), Quantity: trans.Ptr(int64(5)), UnitPrice: trans.Ptr(int64(200))},
			},
		},
	})
	require.NoError(t, err)

	list, err := f.soSvc.List(f.tCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.NotEmpty(t, list.Items)
	soID := list.Items[len(list.Items)-1].GetId()

	_, err = f.soSvc.Submit(f.creatorCtx, &salesV1.SubmitSalesOrderRequest{Id: soID})
	require.NoError(t, err)
	return soID
}

func (f *soTestFixture) countReceivablesForSO(t *testing.T, soID int64) int {
	t.Helper()
	n, err := f.ec.Client().Receivable.Query().
		Where(receivable.SoRefEQ(fmt.Sprintf(soApprovalBizRef, soID))).
		Count(f.tCtx)
	require.NoError(t, err)
	return n
}

func (f *soTestFixture) countOutgoingPickings(t *testing.T) int {
	t.Helper()
	n, err := f.ec.Client().StockPicking.Query().
		Where(stockpicking.PickingTypeEQ(stockpicking.PickingTypeOutgoing)).
		Count(f.tCtx)
	require.NoError(t, err)
	return n
}

func (f *soTestFixture) countJournalEntries(t *testing.T) int {
	t.Helper()
	n, err := f.ec.Client().JournalEntry.Query().Count(f.tCtx)
	require.NoError(t, err)
	return n
}

func (f *soTestFixture) findApprovalIDForSO(t *testing.T, soID int64) int64 {
	t.Helper()
	list, err := f.aprRepo.List(f.tCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	wantRef := fmt.Sprintf(soApprovalBizRef, soID)
	for _, it := range list.Items {
		if it.GetBizType() == soApprovalBizType && it.GetBizRef() == wantRef {
			return it.GetId()
		}
	}
	t.Fatalf("approval request not found for so %d", soID)
	return 0
}

func TestSalesOrderApprove_SequentialAndConcurrentRetry_NoDuplicates(t *testing.T) {
	t.Run("sequential retry rejected", func(t *testing.T) {
		f := newSOTestFixture(t)
		soID := f.createAndSubmitSO(t)

		_, err := f.soSvc.Approve(f.approverCtx, &salesV1.ApproveSalesOrderRequest{Id: soID})
		require.NoError(t, err)

		_, err = f.soSvc.Approve(f.approverCtx, &salesV1.ApproveSalesOrderRequest{Id: soID})
		require.Error(t, err)

		assert.Equal(t, 1, f.countReceivablesForSO(t, soID))
		assert.Equal(t, 1, f.countOutgoingPickings(t))
		assert.Equal(t, 1, f.countJournalEntries(t))
	})

	t.Run("concurrent retry allows only one approve", func(t *testing.T) {
		f := newSOTestFixture(t)
		soID := f.createAndSubmitSO(t)

		const workers = 5
		var okCount, errCount atomic.Int32
		var wg sync.WaitGroup
		start := make(chan struct{})

		for i := 0; i < workers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				_, err := f.soSvc.Approve(f.approverCtx, &salesV1.ApproveSalesOrderRequest{Id: soID})
				if err == nil {
					okCount.Add(1)
				} else {
					errCount.Add(1)
				}
			}()
		}
		close(start)
		wg.Wait()

		assert.Equal(t, int32(1), okCount.Load())
		assert.Equal(t, int32(workers-1), errCount.Load())
		assert.Equal(t, 1, f.countReceivablesForSO(t, soID))
		assert.Equal(t, 1, f.countOutgoingPickings(t))
		assert.Equal(t, 1, f.countJournalEntries(t))
	})
}

func TestSalesOrderApprove_MidFlowTimeout_AtomicRollbackAndSafeRetry(t *testing.T) {
	t.Run("timeout on receivable creation rolls back and skips journal", func(t *testing.T) {
		f := newSOTestFixture(t)
		soID := f.createAndSubmitSO(t)

		var injected atomic.Bool
		f.ec.Client().Receivable.Use(func(next ent.Mutator) ent.Mutator {
			return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
				if m.Op().Is(ent.OpCreate) && injected.CompareAndSwap(false, true) {
					return nil, context.DeadlineExceeded
				}
				return next.Mutate(ctx, m)
			})
		})

		_, firstErr := f.soSvc.Approve(f.approverCtx, &salesV1.ApproveSalesOrderRequest{Id: soID})
		require.Error(t, firstErr)

		soAfterFail, err := f.soSvc.Get(f.tCtx, &salesV1.GetSalesOrderRequest{
			QueryBy: &salesV1.GetSalesOrderRequest_Id{Id: soID},
		})
		require.NoError(t, err)
		assert.Equal(t, salesV1.SalesOrder_SUBMITTED, soAfterFail.GetStatus())
		assert.Equal(t, 0, f.countReceivablesForSO(t, soID))
		assert.Equal(t, 0, f.countOutgoingPickings(t))
		assert.Equal(t, 0, f.countJournalEntries(t))

		_, retryErr := f.soSvc.Approve(f.approverCtx, &salesV1.ApproveSalesOrderRequest{Id: soID})
		require.NoError(t, retryErr)

		soAfterRetry, err := f.soSvc.Get(f.tCtx, &salesV1.GetSalesOrderRequest{
			QueryBy: &salesV1.GetSalesOrderRequest_Id{Id: soID},
		})
		require.NoError(t, err)
		assert.Equal(t, salesV1.SalesOrder_APPROVED, soAfterRetry.GetStatus())
		assert.Equal(t, 1, f.countReceivablesForSO(t, soID))
		assert.Equal(t, 1, f.countOutgoingPickings(t))
		assert.Equal(t, 1, f.countJournalEntries(t))
	})

	t.Run("timeout on outbound picking rolls back receivable and skips journal", func(t *testing.T) {
		f := newSOTestFixture(t)
		soID := f.createAndSubmitSO(t)

		var injected atomic.Bool
		f.ec.Client().StockPicking.Use(func(next ent.Mutator) ent.Mutator {
			return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
				if m.Op().Is(ent.OpCreate) && injected.CompareAndSwap(false, true) {
					return nil, context.DeadlineExceeded
				}
				return next.Mutate(ctx, m)
			})
		})

		_, firstErr := f.soSvc.Approve(f.approverCtx, &salesV1.ApproveSalesOrderRequest{Id: soID})
		require.Error(t, firstErr)

		soAfterFail, err := f.soSvc.Get(f.tCtx, &salesV1.GetSalesOrderRequest{
			QueryBy: &salesV1.GetSalesOrderRequest_Id{Id: soID},
		})
		require.NoError(t, err)
		assert.Equal(t, salesV1.SalesOrder_SUBMITTED, soAfterFail.GetStatus())
		assert.Equal(t, 0, f.countReceivablesForSO(t, soID))
		assert.Equal(t, 0, f.countOutgoingPickings(t))
		assert.Equal(t, 0, f.countJournalEntries(t))

		_, retryErr := f.soSvc.Approve(f.approverCtx, &salesV1.ApproveSalesOrderRequest{Id: soID})
		require.NoError(t, retryErr)

		soAfterRetry, err := f.soSvc.Get(f.tCtx, &salesV1.GetSalesOrderRequest{
			QueryBy: &salesV1.GetSalesOrderRequest_Id{Id: soID},
		})
		require.NoError(t, err)
		assert.Equal(t, salesV1.SalesOrder_APPROVED, soAfterRetry.GetStatus())
		assert.Equal(t, 1, f.countReceivablesForSO(t, soID))
		assert.Equal(t, 1, f.countOutgoingPickings(t))
		assert.Equal(t, 1, f.countJournalEntries(t))
	})
}

func TestSalesOrderApprove_DownstreamReceivableRetry_PreventDuplicates(t *testing.T) {
	f := newSOTestFixture(t)
	soID := f.createAndSubmitSO(t)
	soRef := fmt.Sprintf(soApprovalBizRef, soID)

	_, err := f.soSvc.Approve(f.approverCtx, &salesV1.ApproveSalesOrderRequest{Id: soID})
	require.NoError(t, err)
	require.Equal(t, 1, f.countReceivablesForSO(t, soID))

	_, dupErr := f.arRepo.Create(f.approverCtx, &financeV1.CreateReceivableRequest{
		Data: &financeV1.Receivable{
			SoRef:        trans.Ptr(soRef),
			CustomerCode: trans.Ptr("CUST-SO"),
			Amount:       trans.Ptr(int64(1000)),
		},
	})
	require.Error(t, dupErr, "duplicate receivable for same so_ref must be rejected")
	assert.Equal(t, 1, f.countReceivablesForSO(t, soID))
}

func TestApprovalCenterSalesOrder_MidFlowTimeout_RollbackAndSafeRetry(t *testing.T) {
	f := newSOTestFixture(t)
	soID := f.createAndSubmitSO(t)
	aprID := f.findApprovalIDForSO(t, soID)

	var injected atomic.Bool
	f.ec.Client().StockPicking.Use(func(next ent.Mutator) ent.Mutator {
		return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
			if m.Op().Is(ent.OpCreate) && injected.CompareAndSwap(false, true) {
				return nil, context.DeadlineExceeded
			}
			return next.Mutate(ctx, m)
		})
	})

	_, firstErr := f.aprSvc.Approve(f.approverCtx, &approvalV1.ApproveApprovalRequestRequest{Id: aprID})
	require.Error(t, firstErr)

	soAfterFail, err := f.soSvc.Get(f.tCtx, &salesV1.GetSalesOrderRequest{
		QueryBy: &salesV1.GetSalesOrderRequest_Id{Id: soID},
	})
	require.NoError(t, err)
	assert.Equal(t, salesV1.SalesOrder_SUBMITTED, soAfterFail.GetStatus())
	assert.Equal(t, 0, f.countReceivablesForSO(t, soID))
	assert.Equal(t, 0, f.countOutgoingPickings(t))
	assert.Equal(t, 0, f.countJournalEntries(t))

	_, retryErr := f.aprSvc.Approve(f.approverCtx, &approvalV1.ApproveApprovalRequestRequest{Id: aprID})
	require.NoError(t, retryErr)

	soAfterRetry, err := f.soSvc.Get(f.tCtx, &salesV1.GetSalesOrderRequest{
		QueryBy: &salesV1.GetSalesOrderRequest_Id{Id: soID},
	})
	require.NoError(t, err)
	assert.Equal(t, salesV1.SalesOrder_APPROVED, soAfterRetry.GetStatus())
	assert.Equal(t, 1, f.countReceivablesForSO(t, soID))
	assert.Equal(t, 1, f.countOutgoingPickings(t))
	assert.Equal(t, 1, f.countJournalEntries(t))
}
