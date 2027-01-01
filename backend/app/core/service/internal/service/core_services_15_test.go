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
	"google.golang.org/protobuf/types/known/fieldmaskpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"go-wind-erp/app/core/service/internal/data"
	appViewer "go-wind-erp/pkg/entgo/viewer"

	approvalV1 "go-wind-erp/api/gen/go/approval/service/v1"
	financeV1 "go-wind-erp/api/gen/go/finance/service/v1"
	internalMessageV1 "go-wind-erp/api/gen/go/internal_message/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
	procurementV1 "go-wind-erp/api/gen/go/procurement/service/v1"
	salesV1 "go-wind-erp/api/gen/go/sales/service/v1"
)

func TestCoreServices_Batch15_OrdersApprovalInboxRoles(t *testing.T) {
	ctx, bctx, ec := newCoreTestEnv(t)
	userCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 0, 0, "", 0))
	approverCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(2, 0, 0, "", 0))

	poRepo := data.NewPurchaseOrderRepo(bctx, ec)
	soRepo := data.NewSalesOrderRepo(bctx, ec)
	aprRepo := data.NewApprovalRequestRepo(bctx, ec)
	afRepo := data.NewApprovalFlowRepo(bctx, ec)
	apRepo := data.NewPayableRepo(bctx, ec)
	arRepo := data.NewReceivableRepo(bctx, ec)
	sqRepo := data.NewStockQuantRepo(bctx, ec)
	locRepo := data.NewLocationRepo(bctx, ec)
	spRepo := data.NewStockPickingRepo(bctx, ec, data.NewStockMoveRepo(bctx, ec))
	recRepo := data.NewInternalMessageRecipientRepo(bctx, ec)
	msgRepo := data.NewInternalMessageRepo(bctx, ec, recRepo)
	bg := NewBillingGuard(bctx, data.NewSubscriptionRepo(bctx, ec), data.NewPlanRepo(bctx, ec), nil, poRepo, soRepo)

	accRepo := data.NewAccountRepo(bctx, ec)
	jRepo := data.NewJournalRepo(bctx, ec, accRepo)
	jp := newJournalPoster(jRepo, log.NewHelper(log.DefaultLogger))
	poSvc := NewPurchaseOrderService(bctx, poRepo, aprRepo, apRepo, bg, sqRepo, locRepo, spRepo)
	soSvc := NewSalesOrderService(bctx, soRepo, aprRepo, arRepo, data.NewCustomerRepo(bctx, ec), bg, locRepo, spRepo, jp)

	// --- 1. SalesOrderService full lifecycle ---
	_, err := soSvc.Create(userCtx, &salesV1.CreateSalesOrderRequest{
		Data: &salesV1.SalesOrder{
			CustomerCode:  trans.Ptr("C15"),
			WarehouseCode: trans.Ptr("W15"),
			Items:         []*salesV1.SalesOrderItem{{SkuCode: trans.Ptr("S15"), Quantity: trans.Ptr(int64(2)), UnitPrice: trans.Ptr(int64(100))}},
		},
	})
	require.NoError(t, err)
	soList, err := soSvc.List(userCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, soList.Items, 1)
	soID := soList.Items[0].GetId()

	_, err = soSvc.Update(userCtx, nil)
	require.Error(t, err)
	_, err = soSvc.Update(userCtx, &salesV1.UpdateSalesOrderRequest{
		Id: soID,
		Data: &salesV1.SalesOrder{
			Id:            trans.Ptr(soID),
			CustomerCode:  trans.Ptr("C15"),
			WarehouseCode: trans.Ptr("W15"),
			Remark:        trans.Ptr("so-upd"),
			Items:         []*salesV1.SalesOrderItem{{SkuCode: trans.Ptr("S15"), Quantity: trans.Ptr(int64(2)), UnitPrice: trans.Ptr(int64(100))}},
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"remark"}},
	})
	require.NoError(t, err)
	_, err = soSvc.Submit(userCtx, nil)
	require.Error(t, err)
	_, err = soSvc.Submit(userCtx, &salesV1.SubmitSalesOrderRequest{Id: soID})
	require.NoError(t, err)
	_, err = soSvc.Reject(userCtx, nil)
	require.Error(t, err)
	_, err = soSvc.Reject(userCtx, &salesV1.RejectSalesOrderRequest{Id: soID})
	require.Error(t, err) // creator cannot reject own SO
	_, err = soSvc.Reject(approverCtx, &salesV1.RejectSalesOrderRequest{Id: soID})
	require.NoError(t, err)
	_, err = soSvc.Submit(userCtx, &salesV1.SubmitSalesOrderRequest{Id: soID})
	require.NoError(t, err)
	_, err = soSvc.Approve(userCtx, nil)
	require.Error(t, err)
	_, err = soSvc.Approve(approverCtx, &salesV1.ApproveSalesOrderRequest{Id: soID})
	require.NoError(t, err)
	_, err = soSvc.Complete(userCtx, nil)
	require.Error(t, err)
	_, err = soSvc.Complete(approverCtx, &salesV1.CompleteSalesOrderRequest{Id: soID})
	require.NoError(t, err)

	// Cancel + Delete another SO
	_, err = soSvc.Create(userCtx, &salesV1.CreateSalesOrderRequest{
		Data: &salesV1.SalesOrder{
			CustomerCode:  trans.Ptr("C15B"),
			WarehouseCode: trans.Ptr("W15"),
			Items:         []*salesV1.SalesOrderItem{{SkuCode: trans.Ptr("S15"), Quantity: trans.Ptr(int64(1)), UnitPrice: trans.Ptr(int64(50))}},
		},
	})
	require.NoError(t, err)
	soList2, err := soSvc.List(userCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	var soDelID int64
	for _, it := range soList2.Items {
		if it.GetId() != soID {
			soDelID = it.GetId()
		}
	}
	require.NotZero(t, soDelID)
	_, err = soSvc.Cancel(userCtx, nil)
	require.Error(t, err)
	_, err = soSvc.Cancel(userCtx, &salesV1.CancelSalesOrderRequest{Id: soDelID})
	require.NoError(t, err)
	_, err = soSvc.Delete(userCtx, nil)
	require.Error(t, err)
	_, err = soSvc.Delete(userCtx, &salesV1.DeleteSalesOrderRequest{QueryBy: &salesV1.DeleteSalesOrderRequest_Id{Id: soDelID}})
	require.NoError(t, err)

	// --- 2. PurchaseOrderService Reject/Complete/Cancel ---
	_, err = poSvc.Create(userCtx, &procurementV1.CreatePurchaseOrderRequest{
		Data: &procurementV1.PurchaseOrder{
			SupplierCode:  trans.Ptr("S15"),
			WarehouseCode: trans.Ptr("W15"),
			Items:         []*procurementV1.PurchaseOrderItem{{SkuCode: trans.Ptr("P15"), Quantity: trans.Ptr(int64(2)), UnitPrice: trans.Ptr(int64(10))}},
		},
	})
	require.NoError(t, err)
	poList, err := poSvc.List(userCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	poID := poList.Items[0].GetId()
	_, err = poSvc.Submit(userCtx, &procurementV1.SubmitPurchaseOrderRequest{Id: poID})
	require.NoError(t, err)
	_, err = poSvc.Reject(userCtx, nil)
	require.Error(t, err)
	_, err = poSvc.Reject(userCtx, &procurementV1.RejectPurchaseOrderRequest{Id: poID})
	require.Error(t, err) // creator cannot reject own PO
	_, err = poSvc.Reject(approverCtx, &procurementV1.RejectPurchaseOrderRequest{Id: poID})
	require.NoError(t, err)
	_, err = poSvc.Submit(userCtx, &procurementV1.SubmitPurchaseOrderRequest{Id: poID})
	require.NoError(t, err)
	_, err = poSvc.Approve(approverCtx, &procurementV1.ApprovePurchaseOrderRequest{Id: poID})
	require.NoError(t, err)
	_, err = poSvc.Complete(userCtx, nil)
	require.Error(t, err)
	_, err = poSvc.Complete(approverCtx, &procurementV1.CompletePurchaseOrderRequest{Id: poID})
	require.NoError(t, err)

	_, err = poSvc.Create(userCtx, &procurementV1.CreatePurchaseOrderRequest{
		Data: &procurementV1.PurchaseOrder{
			SupplierCode:  trans.Ptr("S15C"),
			WarehouseCode: trans.Ptr("W15"),
			Items:         []*procurementV1.PurchaseOrderItem{{SkuCode: trans.Ptr("P15"), Quantity: trans.Ptr(int64(1)), UnitPrice: trans.Ptr(int64(10))}},
		},
	})
	require.NoError(t, err)
	poList2, err := poSvc.List(userCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	var poCxlID int64
	for _, it := range poList2.Items {
		if it.GetId() != poID {
			poCxlID = it.GetId()
		}
	}
	require.NotZero(t, poCxlID)
	_, err = poSvc.Cancel(userCtx, nil)
	require.Error(t, err)
	_, err = poSvc.Cancel(userCtx, &procurementV1.CancelPurchaseOrderRequest{Id: poCxlID})
	require.NoError(t, err)

	// --- 3. ApprovalRequestService Create/Delete/Count + notifier ---
	pmSvc := NewPaymentService(bctx, data.NewPaymentRepo(bctx, ec), apRepo, aprRepo, jp)
	rcSvc := NewReceiptService(bctx, data.NewReceiptRepo(bctx, ec), arRepo, aprRepo, jp)
	aprSvc := NewApprovalRequestService(bctx, aprRepo, afRepo, poSvc, soSvc, pmSvc, rcSvc, msgRepo, recRepo)

	_, err = aprSvc.Create(userCtx, nil)
	require.Error(t, err)
	_, err = aprSvc.Create(userCtx, &approvalV1.CreateApprovalRequestRequest{Data: &approvalV1.ApprovalRequest{}})
	require.Error(t, err)
	_, err = aprSvc.Create(userCtx, &approvalV1.CreateApprovalRequestRequest{
		Data: &approvalV1.ApprovalRequest{Title: trans.Ptr("Manual Req"), BizType: trans.Ptr("OTHER")},
	})
	require.NoError(t, err)
	cntResp, err := aprSvc.Count(userCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Greater(t, cntResp.GetCount(), int64(0))
	aList, err := aprSvc.List(userCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	var manualID int64
	for _, it := range aList.Items {
		if it.GetTitle() == "Manual Req" {
			manualID = it.GetId()
		}
	}
	require.NotZero(t, manualID)
	_, err = aprSvc.Delete(userCtx, nil)
	require.Error(t, err)
	_, err = aprSvc.Delete(userCtx, &approvalV1.DeleteApprovalRequestRequest{QueryBy: &approvalV1.DeleteApprovalRequestRequest_Id{Id: manualID}})
	require.Error(t, err) // only cancelled approval requests can be deleted
	_, err = aprSvc.Cancel(userCtx, &approvalV1.CancelApprovalRequestRequest{Id: manualID})
	require.NoError(t, err)
	_, err = aprSvc.Delete(userCtx, &approvalV1.DeleteApprovalRequestRequest{QueryBy: &approvalV1.DeleteApprovalRequestRequest_Id{Id: manualID}})
	require.NoError(t, err)

	// --- 4. ReceivableService.Delete ---
	arSvc := NewReceivableService(bctx, arRepo)
	due := timestamppb.New(time.Now().Add(7 * 24 * time.Hour))
	_, err = arSvc.Create(userCtx, &financeV1.CreateReceivableRequest{
		Data: &financeV1.Receivable{CustomerCode: trans.Ptr("C-DEL"), Amount: trans.Ptr(int64(30)), DueDate: due},
	})
	require.NoError(t, err)
	arList, err := arSvc.List(userCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.NotEmpty(t, arList.Items)
	_, err = arSvc.Delete(userCtx, nil)
	require.Error(t, err)
	_, err = arSvc.Delete(userCtx, &financeV1.DeleteReceivableRequest{QueryBy: &financeV1.DeleteReceivableRequest_Id{Id: arList.Items[0].GetId()}})
	require.NoError(t, err)

	// --- 5. InternalMessageRecipientService MarkNotificationsStatus & DeleteNotificationFromInbox ---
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

	roleSvc := NewRoleService(bctx, roleRepo, tenantRepo, userRoleRepo, userRepo)
	_ = NewUserService(bctx, userRepo, roleRepo, credRepo, data.NewPositionRepo(bctx, ec), data.NewOrgUnitRepo(bctx, ec), tenantRepo, memRepo, nil, nil, nil, nil)

	imSvc := NewInternalMessageService(bctx, msgRepo, data.NewInternalMessageCategoryRepo(bctx, ec), recRepo, userRepo)
	imrSvc := NewInternalMessageRecipientService(bctx, msgRepo, recRepo)
	sendResp, err := imSvc.SendMessage(userCtx, &internalMessageV1.SendMessageRequest{
		Title:           trans.Ptr("Inbox15"),
		Content:         "Body",
		Type:            internalMessageV1.InternalMessage_PRIVATE,
		RecipientUserId: trans.Ptr(int64(1)),
	})
	require.NoError(t, err)
	assert.NotZero(t, sendResp.GetMessageId())
	inbox, err := imrSvc.ListUserInbox(userCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.NotEmpty(t, inbox.Items)
	recID := inbox.Items[0].GetId()
	_, err = imrSvc.MarkNotificationsStatus(userCtx, &internalMessageV1.MarkNotificationsStatusRequest{
		UserId:       1,
		RecipientIds: []int64{recID},
		NewStatus:    internalMessageV1.InternalMessageRecipient_READ,
	})
	require.NoError(t, err)
	_, err = imrSvc.DeleteNotificationFromInbox(userCtx, &internalMessageV1.DeleteNotificationFromInboxRequest{
		UserId:       1,
		RecipientIds: []int64{recID},
	})
	require.NoError(t, err)

	// --- 6. RoleService.GetUserRoles ---
	urResp, err := roleSvc.GetUserRoles(userCtx, &permissionV1.GetUserRolesRequest{UserId: 1})
	require.NoError(t, err)
	assert.NotNil(t, urResp)
}
