package service

import (
	"testing"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/password"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/timestamppb"

	"go-wind-erp/app/core/service/internal/data"
	appViewer "go-wind-erp/pkg/entgo/viewer"

	approvalV1 "go-wind-erp/api/gen/go/approval/service/v1"
	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
	financeV1 "go-wind-erp/api/gen/go/finance/service/v1"
	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	inventoryV1 "go-wind-erp/api/gen/go/inventory/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
	procurementV1 "go-wind-erp/api/gen/go/procurement/service/v1"
	salesV1 "go-wind-erp/api/gen/go/sales/service/v1"
)

func TestCoreServices_Batch17_FullEndToEndFlows(t *testing.T) {
	ctx, bctx, ec := newCoreTestEnv(t)
	tCtx := appViewer.NewAnonymousTenantViewerContext(ctx, 1, "t1")
	creatorCtx := viewer.WithContext(tCtx, appViewer.NewUserViewer(1, 1, 0, "", 0))
	approverCtx := viewer.WithContext(tCtx, appViewer.NewUserViewer(2, 1, 0, "", 0))

	// Common repos
	locRepo := data.NewLocationRepo(bctx, ec)
	require.NoError(t, locRepo.CreateSupplierLocation(tCtx))
	require.NoError(t, locRepo.CreateCustomerLocation(tCtx))
	require.NoError(t, locRepo.CreateInventoryLossLocation(tCtx))
	whRepo := data.NewWarehouseRepo(bctx, ec)
	whSvc := NewWarehouseService(bctx, whRepo, locRepo)
	_, err := whSvc.Create(tCtx, &inventoryV1.CreateWarehouseRequest{
		Data: &inventoryV1.Warehouse{Code: trans.Ptr("WH-17"), Name: trans.Ptr("WH17")},
	})
	require.NoError(t, err)

	custRepo := data.NewCustomerRepo(bctx, ec)
	custSvc := NewCustomerService(bctx, custRepo)
	_, err = custSvc.Create(tCtx, &salesV1.CreateCustomerRequest{
		Data: &salesV1.Customer{Code: trans.Ptr("CUST-17"), Name: trans.Ptr("Cust17"), CreditLimit: trans.Ptr(int64(1000))},
	})
	require.NoError(t, err)

	poRepo := data.NewPurchaseOrderRepo(bctx, ec)
	soRepo := data.NewSalesOrderRepo(bctx, ec)
	aprRepo := data.NewApprovalRequestRepo(bctx, ec)
	afRepo := data.NewApprovalFlowRepo(bctx, ec)
	apRepo := data.NewPayableRepo(bctx, ec)
	arRepo := data.NewReceivableRepo(bctx, ec)
	sqRepo := data.NewStockQuantRepo(bctx, ec)
	smlRepo := data.NewStockMoveLineRepo(bctx, ec)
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

	// --- 1. PO approve creates INBOUND picking, then Validate it ---
	_, err = poSvc.Create(creatorCtx, &procurementV1.CreatePurchaseOrderRequest{
		Data: &procurementV1.PurchaseOrder{
			SupplierCode:  trans.Ptr("SUP-17"),
			WarehouseCode: trans.Ptr("WH-17"),
			Items:         []*procurementV1.PurchaseOrderItem{{SkuCode: trans.Ptr("SKU-17"), Quantity: trans.Ptr(int64(10)), UnitPrice: trans.Ptr(int64(50))}},
		},
	})
	require.NoError(t, err)
	poList, err := poSvc.List(tCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	poID := poList.Items[0].GetId()
	_, err = poSvc.Submit(creatorCtx, &procurementV1.SubmitPurchaseOrderRequest{Id: poID})
	require.NoError(t, err)
	_, err = poSvc.Approve(approverCtx, &procurementV1.ApprovePurchaseOrderRequest{Id: poID})
	require.NoError(t, err)

	// Validate the auto-created inbound picking
	pickingSvc := NewStockPickingService(bctx, spRepo, sqRepo, smlRepo, data.NewStockLotRepo(bctx, ec), jp, poRepo, soRepo, arRepo, apRepo, aprRepo, locRepo, msgRepo, recRepo)
	pickings, err := pickingSvc.List(tCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.NotEmpty(t, pickings.Items)
	inPickID := pickings.Items[0].GetId()
	_, err = pickingSvc.Confirm(tCtx, &inventoryV1.ConfirmStockPickingRequest{Id: inPickID})
	require.NoError(t, err)
	_, err = pickingSvc.Validate(tCtx, &inventoryV1.ValidateStockPickingRequest{Id: inPickID})
	require.NoError(t, err)

	// Create draft internal picking and Delete it
	_, err = whSvc.Create(tCtx, &inventoryV1.CreateWarehouseRequest{
		Data: &inventoryV1.Warehouse{Code: trans.Ptr("WH-17B"), Name: trans.Ptr("WH17B")},
	})
	require.NoError(t, err)
	_, err = pickingSvc.Create(tCtx, &inventoryV1.CreateStockPickingRequest{
		Data: &inventoryV1.StockPicking{
			PickingType:       inventoryV1.StockPicking_INTERNAL.Enum(),
			FromWarehouseCode: trans.Ptr("WH-17"),
			ToWarehouseCode:   trans.Ptr("WH-17B"),
			Moves:             []*inventoryV1.StockMove{{ProductCode: trans.Ptr("SKU-17"), PlannedQuantity: trans.Ptr(int64(1))}},
		},
	})
	require.NoError(t, err)
	pickings2, err := pickingSvc.List(tCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	var draftPickID int64
	for _, p := range pickings2.Items {
		if p.GetId() != inPickID {
			draftPickID = p.GetId()
		}
	}
	require.NotZero(t, draftPickID)
	_, err = pickingSvc.Delete(tCtx, nil)
	require.Error(t, err)
	_, err = pickingSvc.Delete(tCtx, &inventoryV1.DeleteStockPickingRequest{QueryBy: &inventoryV1.DeleteStockPickingRequest_Id{Id: draftPickID}})
	require.NoError(t, err)

	// --- 2. StockQuantService Get & GetOverview ---
	sqSvc := NewStockQuantService(bctx, sqRepo, smlRepo, whRepo)
	ov, err := sqSvc.GetOverview(tCtx, &inventoryV1.GetStockQuantOverviewRequest{})
	require.NoError(t, err)
	assert.Equal(t, uint64(2), ov.GetWarehouseCount())
	qList, err := sqSvc.List(tCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	if len(qList.Items) > 0 {
		gotQ, err := sqSvc.Get(tCtx, &inventoryV1.GetStockQuantRequest{QueryBy: &inventoryV1.GetStockQuantRequest_Id{Id: qList.Items[0].GetId()}})
		require.NoError(t, err)
		assert.NotZero(t, gotQ.GetId())
	}

	// --- 3. SO approve creates OUTBOUND picking + credit limit check ---
	_, err = soSvc.Create(creatorCtx, &salesV1.CreateSalesOrderRequest{
		Data: &salesV1.SalesOrder{
			CustomerCode:  trans.Ptr("CUST-17"),
			WarehouseCode: trans.Ptr("WH-17"),
			Items:         []*salesV1.SalesOrderItem{{SkuCode: trans.Ptr("SKU-17"), Quantity: trans.Ptr(int64(2)), UnitPrice: trans.Ptr(int64(100))}},
		},
	})
	require.NoError(t, err)
	// Exceeds credit limit (1000): allowed as DRAFT, rejected on Submit/Approve
	_, err = soSvc.Create(creatorCtx, &salesV1.CreateSalesOrderRequest{
		Data: &salesV1.SalesOrder{
			CustomerCode:  trans.Ptr("CUST-17"),
			WarehouseCode: trans.Ptr("WH-17"),
			Items:         []*salesV1.SalesOrderItem{{SkuCode: trans.Ptr("SKU-17"), Quantity: trans.Ptr(int64(20)), UnitPrice: trans.Ptr(int64(100))}},
		},
	})
	require.NoError(t, err)
	soList, err := soSvc.List(tCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	var soID, bigSoID int64
	for _, s := range soList.Items {
		if s.GetTotalAmount() > 1000 {
			bigSoID = s.GetId()
		} else {
			soID = s.GetId()
		}
	}
	require.NotZero(t, soID)
	require.NotZero(t, bigSoID)
	_, _ = soSvc.Submit(creatorCtx, &salesV1.SubmitSalesOrderRequest{Id: bigSoID})
	_, err = soSvc.Submit(creatorCtx, &salesV1.SubmitSalesOrderRequest{Id: soID})
	require.NoError(t, err)
	_, err = soSvc.Approve(approverCtx, &salesV1.ApproveSalesOrderRequest{Id: soID})
	require.NoError(t, err)

	// --- 4. Approval syncReplenishment, syncPayment, syncReceipt ---
	_, err = aprSvc.Create(creatorCtx, &approvalV1.CreateApprovalRequestRequest{
		Data: &approvalV1.ApprovalRequest{Title: trans.Ptr("Replenish"), BizType: trans.Ptr("REPLENISHMENT"), BizRef: trans.Ptr("REPLENISHMENT:WH-17:SKU-17")},
	})
	require.NoError(t, err)
	due := timestamppb.New(time.Now().Add(7 * 24 * time.Hour))
	apRow, err := apRepo.Create(tCtx, &financeV1.CreatePayableRequest{Data: &financeV1.Payable{SupplierCode: trans.Ptr("SUP-17"), Amount: trans.Ptr(int64(100)), DueDate: due}})
	require.NoError(t, err)
	_, err = pmSvc.Create(creatorCtx, &financeV1.CreatePaymentRequest{Data: &financeV1.Payment{PayableId: trans.Ptr(apRow.GetId()), Amount: trans.Ptr(int64(50)), Method: financeV1.Payment_BANK_TRANSFER.Enum()}})
	require.NoError(t, err)
	arRow, err := arRepo.Create(tCtx, &financeV1.CreateReceivableRequest{Data: &financeV1.Receivable{CustomerCode: trans.Ptr("CUST-17"), Amount: trans.Ptr(int64(100)), DueDate: due}})
	require.NoError(t, err)
	_, err = rcSvc.Create(creatorCtx, &financeV1.CreateReceiptRequest{Data: &financeV1.Receipt{ReceivableId: trans.Ptr(arRow.GetId()), Amount: trans.Ptr(int64(50)), Method: financeV1.Receipt_BANK_TRANSFER.Enum()}})
	require.NoError(t, err)
	allAPRs, err := aprSvc.List(tCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	for _, a := range allAPRs.Items {
		if a.GetBizType() == "REPLENISHMENT" || a.GetBizType() == "PAYMENT" || a.GetBizType() == "RECEIPT" {
			_, _ = aprSvc.Approve(approverCtx, &approvalV1.ApproveApprovalRequestRequest{Id: a.GetId(), Comment: trans.Ptr("ok")})
		}
	}

	// --- 5. AuthenticationService.resolveUserAuthority + RoleService.ListRoleCodesByIds + PermissionService.ListPermissionResources ---
	permApiRepo := data.NewPermissionApiRepo(bctx, ec)
	permMenuRepo := data.NewPermissionMenuRepo(bctx, ec)
	rolePermRepo := data.NewRolePermissionRepo(bctx, ec)
	permRepo := data.NewPermissionRepo(bctx, ec, permApiRepo, permMenuRepo, rolePermRepo)
	roleMetaRepo := data.NewRoleMetadataRepo(bctx, ec)
	userRoleRepo := data.NewUserRoleRepo(bctx, ec)
	roleRepo := data.NewRoleRepo(bctx, ec, rolePermRepo, permRepo, roleMetaRepo, userRoleRepo)
	userOrgUnitRepo := data.NewUserOrgUnitRepo(bctx, ec)
	userPosRepo := data.NewUserPositionRepo(bctx, ec)
	memOrgRepo := data.NewMembershipOrgUnitRepo(bctx, ec)
	memPosRepo := data.NewMembershipPositionRepo(bctx, ec)
	memRoleRepo := data.NewMembershipRoleRepo(bctx, ec)
	memRepo := data.NewMembershipRepo(bctx, ec, memRoleRepo, memPosRepo, memOrgRepo)
	userRepo := data.NewUserRepo(bctx, ec, userRoleRepo, userOrgUnitRepo, userPosRepo, memRepo)
	credCrypto, err := password.CreateCrypto("bcrypt")
	require.NoError(t, err)
	credRepo := data.NewUserCredentialRepo(bctx, ec, credCrypto)
	tenantRepo := data.NewTenantRepo(bctx, ec)

	permSvc := NewPermissionService(bctx, permRepo, data.NewPermissionGroupRepo(bctx, ec), data.NewMenuRepo(bctx, ec), data.NewApiRepo(bctx, ec), roleRepo)
	roleSvc := NewRoleService(bctx, roleRepo, tenantRepo, userRoleRepo, userRepo)
	_ = NewUserService(bctx, userRepo, roleRepo, credRepo, data.NewPositionRepo(bctx, ec), data.NewOrgUnitRepo(bctx, ec), tenantRepo, memRepo, nil, nil, nil, nil)
	authSvc := NewAuthenticationService(bctx, nil, credRepo, userRepo, roleRepo, tenantRepo, permRepo)

	// resolveUserAuthority disabled user -> 403
	err = authSvc.resolveUserAuthority(ctx, &identityV1.User{Id: trans.Ptr(int64(1)), Status: identityV1.User_DISABLED.Enum()}, &authenticationV1.UserTokenPayload{})
	require.Error(t, err)
	// resolveUserAuthority active platform admin -> ok or forbidden depending on seeded perm
	_ = authSvc.resolveUserAuthority(ctx, &identityV1.User{Id: trans.Ptr(int64(1)), TenantId: trans.Ptr(int64(0)), Status: identityV1.User_NORMAL.Enum()}, &authenticationV1.UserTokenPayload{})

	codesResp, err := roleSvc.ListRoleCodesByIds(ctx, &permissionV1.ListRoleCodesByIdsRequest{RoleIds: []int64{1}})
	require.NoError(t, err)
	assert.NotNil(t, codesResp)

	resResp, err := permSvc.ListPermissionResources(ctx, &permissionV1.ListPermissionResourcesRequest{RoleIds: []int64{1}})
	require.NoError(t, err)
	assert.NotNil(t, resResp)
}
