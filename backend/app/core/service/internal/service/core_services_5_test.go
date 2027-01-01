package service

import (
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"

	"go-wind-erp/app/core/service/internal/data"

	approvalV1 "go-wind-erp/api/gen/go/approval/service/v1"
	dictV1 "go-wind-erp/api/gen/go/dict/service/v1"
	inventoryV1 "go-wind-erp/api/gen/go/inventory/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
	procurementV1 "go-wind-erp/api/gen/go/procurement/service/v1"
	salesV1 "go-wind-erp/api/gen/go/sales/service/v1"
)

func TestCoreServices_Batch5_MenuDictApproval(t *testing.T) {
	ctx, bctx, ec := newCoreTestEnv(t)

	// MenuService (seeds default menus!)
	menuRepo := data.NewMenuRepo(bctx, ec)
	menuSvc := NewMenuService(bctx, menuRepo)
	menus, err := menuSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.NotEmpty(t, menus.Items)
	mCnt, err := menuSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Greater(t, mCnt.GetCount(), int64(0))
	_, err = menuSvc.Get(ctx, &permissionV1.GetMenuRequest{QueryBy: &permissionV1.GetMenuRequest_Id{Id: menus.Items[0].GetId()}})
	require.NoError(t, err)
	_, err = menuSvc.Create(ctx, &permissionV1.CreateMenuRequest{Data: &permissionV1.Menu{Name: trans.Ptr("TestMenu"), Path: trans.Ptr("/test-menu"), Component: trans.Ptr("LAYOUT")}})
	require.NoError(t, err)

	// DictTypeService & DictEntryService
	dtRepo := data.NewDictTypeRepo(bctx, ec, nil)
	dtSvc := NewDictTypeService(bctx, dtRepo)
	_, err = dtSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = dtSvc.Create(ctx, nil)
	require.Error(t, err)
	_, err = dtSvc.Update(ctx, nil)
	require.Error(t, err)
	_, err = dtSvc.Get(ctx, &dictV1.GetDictTypeRequest{QueryBy: &dictV1.GetDictTypeRequest_Id{Id: 999}})
	require.Error(t, err)

	deRepo := data.NewDictEntryRepo(bctx, ec, data.NewDictEntryI18nRepo(bctx, ec))
	deSvc := NewDictEntryService(bctx, deRepo)
	_, err = deSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = deSvc.Create(ctx, nil)
	require.Error(t, err)
	_, err = deSvc.Update(ctx, nil)
	require.Error(t, err)

	// ApprovalRequestService wired with real PO/SO/Payment/Receipt services
	poRepo := data.NewPurchaseOrderRepo(bctx, ec)
	soRepo := data.NewSalesOrderRepo(bctx, ec)
	aprRepo := data.NewApprovalRequestRepo(bctx, ec)
	afRepo := data.NewApprovalFlowRepo(bctx, ec)
	apRepo := data.NewPayableRepo(bctx, ec)
	arRepo := data.NewReceivableRepo(bctx, ec)
	custRepo := data.NewCustomerRepo(bctx, ec)
	sqRepo := data.NewStockQuantRepo(bctx, ec)
	locRepo := data.NewLocationRepo(bctx, ec)
	spRepo := data.NewStockPickingRepo(bctx, ec, data.NewStockMoveRepo(bctx, ec))
	accRepo := data.NewAccountRepo(bctx, ec)
	accRepo.SeedIfEmpty(ctx)
	jRepo := data.NewJournalRepo(bctx, ec, accRepo)
	jp := newJournalPoster(jRepo, log.NewHelper(log.DefaultLogger))
	planRepo := data.NewPlanRepo(bctx, ec)
	subRepo := data.NewSubscriptionRepo(bctx, ec)
	bg := NewBillingGuard(bctx, subRepo, planRepo, nil, poRepo, soRepo)
	rcRepo := data.NewReceiptRepo(bctx, ec)
	pmRepo := data.NewPaymentRepo(bctx, ec)
	recRepo := data.NewInternalMessageRecipientRepo(bctx, ec)
	msgRepo := data.NewInternalMessageRepo(bctx, ec, recRepo)

	poSvc := NewPurchaseOrderService(bctx, poRepo, aprRepo, apRepo, bg, sqRepo, locRepo, spRepo)
	soSvc := NewSalesOrderService(bctx, soRepo, aprRepo, arRepo, custRepo, bg, locRepo, spRepo, jp)
	pmSvc := NewPaymentService(bctx, pmRepo, apRepo, aprRepo, jp)
	rcSvc := NewReceiptService(bctx, rcRepo, arRepo, aprRepo, jp)

	aprSvc := NewApprovalRequestService(bctx, aprRepo, afRepo, poSvc, soSvc, pmSvc, rcSvc, msgRepo, recRepo)
	_, err = aprSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = aprSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)

	// Submit a PO -> creates an approval request -> approve via ApprovalRequestService
	_, err = poSvc.Create(ctx, &procurementV1.CreatePurchaseOrderRequest{
		Data: &procurementV1.PurchaseOrder{
			SupplierCode:  trans.Ptr("SUP-A"),
			WarehouseCode: trans.Ptr("WH-A"),
			Items: []*procurementV1.PurchaseOrderItem{
				{SkuCode: trans.Ptr("SKU-A"), Quantity: trans.Ptr(int64(3)), UnitPrice: trans.Ptr(int64(100))},
			},
		},
	})
	require.NoError(t, err)
	poList, err := poSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	poID := poList.Items[0].GetId()
	_, err = poSvc.Submit(ctx, &procurementV1.SubmitPurchaseOrderRequest{Id: poID})
	require.NoError(t, err)

	aprs, err := aprSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.NotEmpty(t, aprs.Items)
	aprID := aprs.Items[0].GetId()
	_, err = aprSvc.Get(ctx, &approvalV1.GetApprovalRequestRequest{QueryBy: &approvalV1.GetApprovalRequestRequest_Id{Id: aprID}})
	require.NoError(t, err)
	_, err = aprSvc.Approve(ctx, &approvalV1.ApproveApprovalRequestRequest{Id: aprID})
	require.NoError(t, err)

	// Submit a SO -> reject via ApprovalRequestService
	_, err = soSvc.Create(ctx, &salesV1.CreateSalesOrderRequest{
		Data: &salesV1.SalesOrder{
			CustomerCode:  trans.Ptr("CUS-A"),
			WarehouseCode: trans.Ptr("WH-A"),
			Items: []*salesV1.SalesOrderItem{
				{SkuCode: trans.Ptr("SKU-A"), Quantity: trans.Ptr(int64(1)), UnitPrice: trans.Ptr(int64(200))},
			},
		},
	})
	require.NoError(t, err)
	soList, err := soSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	soID := soList.Items[0].GetId()
	_, err = soSvc.Submit(ctx, &salesV1.SubmitSalesOrderRequest{Id: soID})
	require.NoError(t, err)

	aprs2, err := aprSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	var soAprID int64
	for _, it := range aprs2.Items {
		if it.GetId() != aprID {
			soAprID = it.GetId()
		}
	}
	require.NotZero(t, soAprID)
	_, err = aprSvc.Reject(ctx, &approvalV1.RejectApprovalRequestRequest{Id: soAprID, Comment: trans.Ptr("nope")})
	require.NoError(t, err)

	// StockPickingService basic reads
	pickingSvc := NewStockPickingService(
		bctx, spRepo, sqRepo, data.NewStockMoveLineRepo(bctx, ec),
		data.NewStockLotRepo(bctx, ec), jp, poRepo, soRepo, arRepo, apRepo,
		aprRepo, locRepo, msgRepo, recRepo,
	)
	_, err = pickingSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = pickingSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = pickingSvc.Get(ctx, &inventoryV1.GetStockPickingRequest{QueryBy: &inventoryV1.GetStockPickingRequest_Id{Id: 999}})
	require.Error(t, err)
}
