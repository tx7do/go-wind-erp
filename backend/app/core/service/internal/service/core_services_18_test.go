package service

import (
	"bytes"
	"testing"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/password"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"go-wind-erp/app/core/service/internal/data"
	appViewer "go-wind-erp/pkg/entgo/viewer"
	"go-wind-erp/pkg/oss"

	approvalV1 "go-wind-erp/api/gen/go/approval/service/v1"
	financeV1 "go-wind-erp/api/gen/go/finance/service/v1"
	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	internalMessageV1 "go-wind-erp/api/gen/go/internal_message/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
	procurementV1 "go-wind-erp/api/gen/go/procurement/service/v1"
	salesV1 "go-wind-erp/api/gen/go/sales/service/v1"
	storageV1 "go-wind-erp/api/gen/go/storage/service/v1"
	taskV1 "go-wind-erp/api/gen/go/task/service/v1"
)

func TestCoreServices_Batch18_UserRoleTaskFTPermApprovalIM(t *testing.T) {
	ctx, bctx, ec := newCoreTestEnv(t)
	userCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 0, 0, "", 0))
	tCtx := appViewer.NewAnonymousTenantViewerContext(ctx, 1, "t1")
	creatorCtx := viewer.WithContext(tCtx, appViewer.NewUserViewer(1, 1, 0, "", 0))
	approverCtx := viewer.WithContext(tCtx, appViewer.NewUserViewer(2, 1, 0, "", 0))

	// --- 1. UserService Delete/Exists/EditPassword + RoleService Unassign ---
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
	apiRepo := data.NewApiRepo(bctx, ec)
	menuRepo := data.NewMenuRepo(bctx, ec)
	pgRepo := data.NewPermissionGroupRepo(bctx, ec)

	permSvc := NewPermissionService(bctx, permRepo, pgRepo, menuRepo, apiRepo, roleRepo)
	roleSvc := NewRoleService(bctx, roleRepo, tenantRepo, userRoleRepo, userRepo)
	userSvc := NewUserService(bctx, userRepo, roleRepo, credRepo, data.NewPositionRepo(bctx, ec), data.NewOrgUnitRepo(bctx, ec), tenantRepo, memRepo, nil, data.NewFileRepo(bctx, ec), nil, nil)

	// Cannot delete without operator or admin (id=1)
	_, err = userSvc.Delete(ctx, &identityV1.DeleteUserRequest{QueryBy: &identityV1.DeleteUserRequest_Id{Id: 1}})
	require.Error(t, err)
	_, err = userSvc.Delete(userCtx, &identityV1.DeleteUserRequest{QueryBy: &identityV1.DeleteUserRequest_Id{Id: 1}})
	require.Error(t, err)

	// Create normal user -> UserExists -> EditUserPassword -> Assign/Unassign role -> Delete
	_, err = userSvc.Create(userCtx, &identityV1.CreateUserRequest{
		Data:     &identityV1.User{Username: trans.Ptr("u18"), Nickname: trans.Ptr("U18"), Status: identityV1.User_NORMAL.Enum()},
		Password: trans.Ptr("Pass12345!"),
	})
	require.NoError(t, err)
	_, err = userSvc.UserExists(userCtx, &identityV1.UserExistsRequest{QueryBy: &identityV1.UserExistsRequest_Username{Username: "u18"}})
	require.Error(t, err) // platform context has no tenant scope
	exResp, err := userSvc.UserExists(creatorCtx, &identityV1.UserExistsRequest{QueryBy: &identityV1.UserExistsRequest_Username{Username: "u18"}})
	require.NoError(t, err)
	assert.False(t, exResp.GetExist())

	uList, err := userSvc.List(userCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	var u18ID int64
	for _, u := range uList.Items {
		if u.GetUsername() == "u18" {
			u18ID = u.GetId()
		}
	}
	require.NotZero(t, u18ID)
	_, err = userSvc.EditUserPassword(userCtx, &identityV1.EditUserPasswordRequest{UserId: u18ID, NewPassword: "NewPass12345!"})
	require.NoError(t, err)

	_, err = roleSvc.AssignRolesToUser(userCtx, &permissionV1.AssignRolesToUserRequest{UserId: u18ID, RoleIds: []int64{1}})
	require.NoError(t, err)
	_, err = roleSvc.UnassignRolesFromUser(userCtx, &permissionV1.UnassignRolesFromUserRequest{UserId: u18ID, RoleIds: []int64{1}})
	require.NoError(t, err)
	_, err = roleSvc.UnassignRolesFromUser(userCtx, nil)
	require.Error(t, err)

	// Self-delete blocked
	u18Ctx := viewer.WithContext(ctx, appViewer.NewUserViewer(u18ID, 0, 0, "", 0))
	_, err = userSvc.Delete(u18Ctx, &identityV1.DeleteUserRequest{QueryBy: &identityV1.DeleteUserRequest_Id{Id: u18ID}})
	require.Error(t, err)
	// Delete by admin succeeds
	_, err = userSvc.Delete(userCtx, &identityV1.DeleteUserRequest{QueryBy: &identityV1.DeleteUserRequest_Id{Id: u18ID}})
	require.NoError(t, err)

	// --- 2. TaskService convertTaskOption & startTask variants ---
	taskSvc := NewTaskService(bctx, data.NewTaskRepo(bctx, ec), nil)
	taskSvc.RegisterTaskScheduler(&fakeTaskScheduler{types: []string{"backup"}})
	opts, _ := taskSvc.convertTaskOption(&taskV1.Task{
		TaskOptions: &taskV1.TaskOption{
			MaxRetry:  trans.Ptr(uint32(3)),
			Timeout:   durationpb.New(30 * time.Second),
			Deadline:  timestamppb.New(time.Now().Add(time.Minute)),
			ProcessIn: durationpb.New(10 * time.Second),
			ProcessAt: timestamppb.New(time.Now().Add(2 * time.Minute)),
			Retention: durationpb.New(time.Hour),
			UniqueTtl: durationpb.New(time.Minute),
			Group:     trans.Ptr("default"),
		},
	})
	assert.NotEmpty(t, opts)
	require.NoError(t, taskSvc.startTask(&taskV1.Task{
		Type:     taskV1.Task_PERIODIC.Enum(),
		TypeName: trans.Ptr("backup"),
		CronSpec: trans.Ptr("0 * * * *"),
		Enable:   trans.Ptr(true),
	}))
	require.NoError(t, taskSvc.startTask(&taskV1.Task{
		Type:     taskV1.Task_WAIT_RESULT.Enum(),
		TypeName: trans.Ptr("backup"),
		Enable:   trans.Ptr(true),
	}))
	require.NoError(t, taskSvc.startTask(&taskV1.Task{
		Type:     taskV1.Task_DELAY.Enum(),
		TypeName: trans.Ptr("backup"),
		Enable:   trans.Ptr(true),
	}))
	require.Error(t, taskSvc.startTask(nil))
	require.Error(t, taskSvc.startTask(&taskV1.Task{Enable: trans.Ptr(false)}))

	// --- 3. FileTransferService directUploadFile validation branches ---
	ftSvc := NewFileTransferService(bctx, nil, data.NewFileRepo(bctx, ec))
	uploadCtx := oss.WithUploadReader(userCtx, bytes.NewReader([]byte("hello")), 5)
	_, err = ftSvc.directUploadFile(uploadCtx, &storageV1.UploadFileRequest{StorageObject: &storageV1.StorageObject{}})
	require.Error(t, err) // missing mime
	_, err = ftSvc.directUploadFile(uploadCtx, &storageV1.UploadFileRequest{
		StorageObject: &storageV1.StorageObject{},
		Mime:          trans.Ptr("text/plain"),
	})
	require.Error(t, err) // missing source file name
	_, err = ftSvc.downloadFileFromURL(userCtx, "http://[::1]:1/bad")
	require.Error(t, err)

	// --- 4. PermissionService SyncPermissions + appendAPis ---
	require.NoError(t, apiRepo.Create(userCtx, &permissionV1.CreateApiRequest{
		Data: &permissionV1.Api{Path: trans.Ptr("/api/v1/users"), Method: trans.Ptr("GET"), Module: trans.Ptr("sys"), Operation: trans.Ptr("UserService.List")},
	}))
	_, _ = permSvc.SyncPermissions(userCtx, &permissionV1.SyncPermissionsRequest{})

	// --- 5. ApprovalRequestService reject paths for PO/SO/Payment/Receipt ---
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
	accRepo := data.NewAccountRepo(bctx, ec)
	jRepo := data.NewJournalRepo(bctx, ec, accRepo)
	jp := newJournalPoster(jRepo, log.NewHelper(log.DefaultLogger))
	bg := NewBillingGuard(bctx, data.NewSubscriptionRepo(bctx, ec), data.NewPlanRepo(bctx, ec), nil, poRepo, soRepo)
	poSvc := NewPurchaseOrderService(bctx, poRepo, aprRepo, apRepo, bg, sqRepo, locRepo, spRepo)
	soSvc := NewSalesOrderService(bctx, soRepo, aprRepo, arRepo, data.NewCustomerRepo(bctx, ec), bg, locRepo, spRepo, jp)
	pmSvc := NewPaymentService(bctx, data.NewPaymentRepo(bctx, ec), apRepo, aprRepo, jp)
	rcSvc := NewReceiptService(bctx, data.NewReceiptRepo(bctx, ec), arRepo, aprRepo, jp)
	aprSvc := NewApprovalRequestService(bctx, aprRepo, afRepo, poSvc, soSvc, pmSvc, rcSvc, msgRepo, recRepo)

	_, err = poSvc.Create(creatorCtx, &procurementV1.CreatePurchaseOrderRequest{
		Data: &procurementV1.PurchaseOrder{SupplierCode: trans.Ptr("SR"), WarehouseCode: trans.Ptr("WR"), Items: []*procurementV1.PurchaseOrderItem{{SkuCode: trans.Ptr("S"), Quantity: trans.Ptr(int64(1)), UnitPrice: trans.Ptr(int64(1))}}},
	})
	require.NoError(t, err)
	poL, err := poSvc.List(tCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = poSvc.Submit(creatorCtx, &procurementV1.SubmitPurchaseOrderRequest{Id: poL.Items[0].GetId()})
	require.NoError(t, err)

	_, err = soSvc.Create(creatorCtx, &salesV1.CreateSalesOrderRequest{
		Data: &salesV1.SalesOrder{CustomerCode: trans.Ptr("CR"), WarehouseCode: trans.Ptr("WR"), Items: []*salesV1.SalesOrderItem{{SkuCode: trans.Ptr("S"), Quantity: trans.Ptr(int64(1)), UnitPrice: trans.Ptr(int64(1))}}},
	})
	require.NoError(t, err)
	soL, err := soSvc.List(tCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = soSvc.Submit(creatorCtx, &salesV1.SubmitSalesOrderRequest{Id: soL.Items[0].GetId()})
	require.NoError(t, err)

	due := timestamppb.New(time.Now().Add(7 * 24 * time.Hour))
	apRow, err := apRepo.Create(tCtx, &financeV1.CreatePayableRequest{Data: &financeV1.Payable{SupplierCode: trans.Ptr("SR"), Amount: trans.Ptr(int64(10)), DueDate: due}})
	require.NoError(t, err)
	_, err = pmSvc.Create(creatorCtx, &financeV1.CreatePaymentRequest{Data: &financeV1.Payment{PayableId: trans.Ptr(apRow.GetId()), Amount: trans.Ptr(int64(5)), Method: financeV1.Payment_BANK_TRANSFER.Enum()}})
	require.NoError(t, err)
	arRow, err := arRepo.Create(tCtx, &financeV1.CreateReceivableRequest{Data: &financeV1.Receivable{CustomerCode: trans.Ptr("CR"), Amount: trans.Ptr(int64(10)), DueDate: due}})
	require.NoError(t, err)
	_, err = rcSvc.Create(creatorCtx, &financeV1.CreateReceiptRequest{Data: &financeV1.Receipt{ReceivableId: trans.Ptr(arRow.GetId()), Amount: trans.Ptr(int64(5)), Method: financeV1.Receipt_BANK_TRANSFER.Enum()}})
	require.NoError(t, err)

	aprs, err := aprSvc.List(tCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	for _, a := range aprs.Items {
		_, _ = aprSvc.Reject(approverCtx, &approvalV1.RejectApprovalRequestRequest{Id: a.GetId(), Comment: trans.Ptr("no")})
	}

	// --- 6. InternalMessageService SendMessage/RevokeMessage ---
	imSvc := NewInternalMessageService(bctx, msgRepo, data.NewInternalMessageCategoryRepo(bctx, ec), recRepo, userRepo)
	sendResp, err := imSvc.SendMessage(userCtx, &internalMessageV1.SendMessageRequest{
		Title:           trans.Ptr("RevokeMe"),
		Content:         "Hi",
		Type:            internalMessageV1.InternalMessage_PRIVATE,
		RecipientUserId: trans.Ptr(int64(1)),
	})
	require.NoError(t, err)
	_, err = imSvc.RevokeMessage(userCtx, &internalMessageV1.RevokeMessageRequest{MessageId: sendResp.GetMessageId()})
	require.NoError(t, err)
}
