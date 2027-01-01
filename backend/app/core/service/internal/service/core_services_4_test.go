package service

import (
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/emptypb"

	"go-wind-erp/app/core/service/internal/data"

	financeV1 "go-wind-erp/api/gen/go/finance/service/v1"
	procurementV1 "go-wind-erp/api/gen/go/procurement/service/v1"
	salesV1 "go-wind-erp/api/gen/go/sales/service/v1"
)

func TestCoreServices_Batch4_OrdersBillingReports(t *testing.T) {
	ctx, bctx, ec := newCoreTestEnv(t)

	poRepo := data.NewPurchaseOrderRepo(bctx, ec)
	soRepo := data.NewSalesOrderRepo(bctx, ec)
	aprRepo := data.NewApprovalRequestRepo(bctx, ec)
	apRepo := data.NewPayableRepo(bctx, ec)
	arRepo := data.NewReceivableRepo(bctx, ec)
	custRepo := data.NewCustomerRepo(bctx, ec)
	prodRepo := data.NewProductRepo(bctx, ec)
	sqRepo := data.NewStockQuantRepo(bctx, ec)
	locRepo := data.NewLocationRepo(bctx, ec)
	spRepo := data.NewStockPickingRepo(bctx, ec, data.NewStockMoveRepo(bctx, ec))
	smlRepo := data.NewStockMoveLineRepo(bctx, ec)
	accRepo := data.NewAccountRepo(bctx, ec)
	accRepo.SeedIfEmpty(ctx)
	jRepo := data.NewJournalRepo(bctx, ec, accRepo)
	rcRepo := data.NewReceiptRepo(bctx, ec)
	pmRepo := data.NewPaymentRepo(bctx, ec)
	planRepo := data.NewPlanRepo(bctx, ec)
	subRepo := data.NewSubscriptionRepo(bctx, ec)

	bg := NewBillingGuard(bctx, subRepo, planRepo, nil, poRepo, soRepo)
	jp := newJournalPoster(jRepo, log.NewHelper(log.DefaultLogger))

	// PurchaseOrderService full lifecycle: Create -> List -> Count -> Get -> Submit -> Approve
	poSvc := NewPurchaseOrderService(bctx, poRepo, aprRepo, apRepo, bg, sqRepo, locRepo, spRepo)
	_, err := poSvc.Create(ctx, &procurementV1.CreatePurchaseOrderRequest{
		Data: &procurementV1.PurchaseOrder{
			SupplierCode:  trans.Ptr("S1"),
			WarehouseCode: trans.Ptr("WH1"),
			Items: []*procurementV1.PurchaseOrderItem{
				{SkuCode: trans.Ptr("SKU-1"), Quantity: trans.Ptr(int64(10)), UnitPrice: trans.Ptr(int64(100))},
			},
		},
	})
	require.NoError(t, err)
	poList, err := poSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, poList.Items, 1)
	poID := poList.Items[0].GetId()
	poCnt, err := poSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, int64(1), poCnt.GetCount())
	_, err = poSvc.Get(ctx, &procurementV1.GetPurchaseOrderRequest{QueryBy: &procurementV1.GetPurchaseOrderRequest_Id{Id: poID}})
	require.NoError(t, err)
	_, err = poSvc.Submit(ctx, &procurementV1.SubmitPurchaseOrderRequest{Id: poID})
	require.NoError(t, err)
	_, err = poSvc.Approve(ctx, &procurementV1.ApprovePurchaseOrderRequest{Id: poID})
	require.NoError(t, err)

	// Second PO: Create -> Cancel
	_, err = poSvc.Create(ctx, &procurementV1.CreatePurchaseOrderRequest{
		Data: &procurementV1.PurchaseOrder{
			SupplierCode:  trans.Ptr("S2"),
			WarehouseCode: trans.Ptr("WH1"),
			Items: []*procurementV1.PurchaseOrderItem{
				{SkuCode: trans.Ptr("SKU-2"), Quantity: trans.Ptr(int64(5)), UnitPrice: trans.Ptr(int64(50))},
			},
		},
	})
	require.NoError(t, err)
	poList2, err := poSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	var po2ID int64
	for _, it := range poList2.Items {
		if it.GetId() != poID {
			po2ID = it.GetId()
		}
	}
	_, err = poSvc.Cancel(ctx, &procurementV1.CancelPurchaseOrderRequest{Id: po2ID})
	require.Error(t, err)

	// SalesOrderService full lifecycle: Create -> List -> Count -> Get -> Submit -> Approve
	soSvc := NewSalesOrderService(bctx, soRepo, aprRepo, arRepo, custRepo, bg, locRepo, spRepo, jp)
	_, err = soSvc.Create(ctx, &salesV1.CreateSalesOrderRequest{
		Data: &salesV1.SalesOrder{
			CustomerCode:  trans.Ptr("C1"),
			WarehouseCode: trans.Ptr("WH1"),
			Items: []*salesV1.SalesOrderItem{
				{SkuCode: trans.Ptr("SKU-1"), Quantity: trans.Ptr(int64(2)), UnitPrice: trans.Ptr(int64(200))},
			},
		},
	})
	require.NoError(t, err)
	soList, err := soSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, soList.Items, 1)
	soID := soList.Items[0].GetId()
	soCnt, err := soSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, int64(1), soCnt.GetCount())
	_, err = soSvc.Get(ctx, &salesV1.GetSalesOrderRequest{QueryBy: &salesV1.GetSalesOrderRequest_Id{Id: soID}})
	require.NoError(t, err)
	_, err = soSvc.Submit(ctx, &salesV1.SubmitSalesOrderRequest{Id: soID})
	require.NoError(t, err)
	_, err = soSvc.Approve(ctx, &salesV1.ApproveSalesOrderRequest{Id: soID})
	require.NoError(t, err)

	// BillingService + PlanAdminService
	billSvc := NewBillingService(bctx, planRepo, subRepo, nil, poRepo, soRepo)
	plans, err := billSvc.ListPlans(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.NotEmpty(t, plans.Items)

	paSvc := NewPlanAdminService(bctx, planRepo)
	paList, err := paSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.NotEmpty(t, paList.Items)

	// FinanceReportService
	frSvc := NewFinanceReportService(bctx, soRepo, spRepo, smlRepo, jRepo, arRepo, apRepo, rcRepo, pmRepo, prodRepo, custRepo)
	_, err = frSvc.ProfitReport(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	_, err = frSvc.GetFinanceSummary(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	_, err = frSvc.GetSalesRanking(ctx, &financeV1.GetSalesRankingRequest{})
	require.NoError(t, err)
}
