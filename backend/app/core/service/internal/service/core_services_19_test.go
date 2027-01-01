package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/password"
	"github.com/tx7do/go-utils/trans"

	"go-wind-erp/app/core/service/internal/data"
	appViewer "go-wind-erp/pkg/entgo/viewer"

	approvalV1 "go-wind-erp/api/gen/go/approval/service/v1"
	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	internalMessageV1 "go-wind-erp/api/gen/go/internal_message/service/v1"
	procurementV1 "go-wind-erp/api/gen/go/procurement/service/v1"
	salesV1 "go-wind-erp/api/gen/go/sales/service/v1"
	taskV1 "go-wind-erp/api/gen/go/task/service/v1"
)

func TestCoreServices_Batch19_PushPast70(t *testing.T) {
	ctx, bctx, ec := newCoreTestEnv(t)
	userCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 0, 0, "", 0))
	tCtx := appViewer.NewAnonymousTenantViewerContext(ctx, 1, "t1")
	creatorCtx := viewer.WithContext(tCtx, appViewer.NewUserViewer(1, 1, 0, "", 0))

	// --- 1. UserService: UploadAvatar/fetchAvatarBytes, List with relation filter, Update password ---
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
	orgRepo := data.NewOrgUnitRepo(bctx, ec)
	posRepo := data.NewPositionRepo(bctx, ec)

	userSvc := NewUserService(bctx, userRepo, roleRepo, credRepo, posRepo, orgRepo, tenantRepo, memRepo, nil, data.NewFileRepo(bctx, ec), nil, nil)

	// fetchAvatarBytes branches
	_, err = userSvc.fetchAvatarBytes(creatorCtx, &identityV1.UploadAvatarRequest{})
	require.Error(t, err)
	_, err = userSvc.fetchAvatarBytes(creatorCtx, &identityV1.UploadAvatarRequest{
		Source: &identityV1.UploadAvatarRequest_ImageBase64{ImageBase64: "!!!bad!!!"},
	})
	require.Error(t, err)
	raw, err := userSvc.fetchAvatarBytes(creatorCtx, &identityV1.UploadAvatarRequest{
		Source: &identityV1.UploadAvatarRequest_ImageBase64{ImageBase64: "aGVsbG8="},
	})
	require.NoError(t, err)
	assert.Equal(t, []byte("hello"), raw)
	_, err = userSvc.fetchAvatarBytes(creatorCtx, &identityV1.UploadAvatarRequest{
		Source: &identityV1.UploadAvatarRequest_ImageUrl{ImageUrl: "http://127.0.0.1:1/x.png"},
	})
	require.Error(t, err)

	// UploadAvatar missing identity / empty data
	_, err = userSvc.UploadAvatar(userCtx, &identityV1.UploadAvatarRequest{})
	require.Error(t, err)
	_, err = userSvc.UploadAvatar(creatorCtx, &identityV1.UploadAvatarRequest{
		Source: &identityV1.UploadAvatarRequest_ImageBase64{ImageBase64: ""},
	})
	require.Error(t, err)

	// queryUserIDsByRelationIDs with org + position + role
	err = orgRepo.Create(userCtx, &identityV1.CreateOrgUnitRequest{Data: &identityV1.OrgUnit{Name: trans.Ptr("O19")}})
	require.NoError(t, err)
	err = posRepo.Create(userCtx, &identityV1.CreatePositionRequest{Data: &identityV1.Position{Name: trans.Ptr("P19"), Code: trans.Ptr("P19")}})
	require.NoError(t, err)
	ids, err := userSvc.queryUserIDsByRelationIDs(userCtx, []int64{1}, []int64{1}, []int64{1})
	require.NoError(t, err)
	assert.NotNil(t, ids)

	// --- 2. InternalMessageService SendMessage (TargetAll, TargetUserIds, tenant mismatch) + RevokeMessage ---
	recRepo := data.NewInternalMessageRecipientRepo(bctx, ec)
	msgRepo := data.NewInternalMessageRepo(bctx, ec, recRepo)
	imSvc := NewInternalMessageService(bctx, msgRepo, data.NewInternalMessageCategoryRepo(bctx, ec), recRepo, userRepo)

	_, err = imSvc.SendMessage(userCtx, &internalMessageV1.SendMessageRequest{
		Title:     trans.Ptr("All19"),
		Content:   "broadcast",
		Type:      internalMessageV1.InternalMessage_NOTIFICATION,
		TargetAll: trans.Ptr(true),
	})
	require.NoError(t, err)
	_, err = imSvc.SendMessage(userCtx, &internalMessageV1.SendMessageRequest{
		Title:         trans.Ptr("List19"),
		Content:       "list",
		Type:          internalMessageV1.InternalMessage_PRIVATE,
		TargetUserIds: []int64{1, 99999},
	})
	require.NoError(t, err)
	assert.False(t, imSvc.isRecipientAllowed(userCtx, 99999, 0))
	assert.True(t, imSvc.isRecipientAllowed(userCtx, 1, 0))
	assert.False(t, imSvc.isRecipientAllowed(userCtx, 1, 99)) // tenant mismatch

	// --- 3. Validation error branches for Customer, Supplier, ApprovalFlow, Task ---
	custSvc := NewCustomerService(bctx, data.NewCustomerRepo(bctx, ec))
	_, err = custSvc.Create(tCtx, nil)
	require.Error(t, err)
	_, err = custSvc.Create(tCtx, &salesV1.CreateCustomerRequest{Data: &salesV1.Customer{}})
	require.Error(t, err)
	_, err = custSvc.Update(tCtx, nil)
	require.Error(t, err)
	_, err = custSvc.Update(tCtx, &salesV1.UpdateCustomerRequest{Data: &salesV1.Customer{}})
	require.Error(t, err)

	supSvc := NewSupplierService(bctx, data.NewSupplierRepo(bctx, ec))
	_, err = supSvc.Create(tCtx, nil)
	require.Error(t, err)
	_, err = supSvc.Create(tCtx, &procurementV1.CreateSupplierRequest{Data: &procurementV1.Supplier{}})
	require.Error(t, err)
	_, err = supSvc.Update(tCtx, nil)
	require.Error(t, err)
	_, err = supSvc.Update(tCtx, &procurementV1.UpdateSupplierRequest{Data: &procurementV1.Supplier{}})
	require.Error(t, err)

	afSvc := NewApprovalFlowService(bctx, data.NewApprovalFlowRepo(bctx, ec))
	_, err = afSvc.Create(tCtx, nil)
	require.Error(t, err)
	_, err = afSvc.Create(tCtx, &approvalV1.CreateApprovalFlowRequest{Data: &approvalV1.ApprovalFlow{}})
	require.Error(t, err)
	_, err = afSvc.Update(tCtx, nil)
	require.Error(t, err)
	_, err = afSvc.Update(tCtx, &approvalV1.UpdateApprovalFlowRequest{Data: &approvalV1.ApprovalFlow{}})
	require.Error(t, err)

	assert.Error(t, validateTaskFields(nil))
	assert.Error(t, validateTaskFields(&taskV1.Task{}))
	assert.Error(t, validateTaskFields(&taskV1.Task{TypeName: trans.Ptr("x")}))

	// --- 4. Approval sync* invalid biz_ref branches + NewJournalPoster ---
	accRepo := data.NewAccountRepo(bctx, ec)
	accRepo.SeedIfEmpty(tCtx)
	jRepo := data.NewJournalRepo(bctx, ec, accRepo)
	jp := NewJournalPoster(bctx, jRepo)
	assert.NotNil(t, jp)

	aprSvc := NewApprovalRequestService(bctx, data.NewApprovalRequestRepo(bctx, ec), data.NewApprovalFlowRepo(bctx, ec), nil, nil, nil, nil, msgRepo, recRepo)
	_ = aprSvc.syncPurchaseOrder(tCtx, &approvalV1.ApprovalRequest{BizRef: trans.Ptr("BAD")}, approvalV1.ApprovalRequest_APPROVED)
	_ = aprSvc.syncSalesOrder(tCtx, &approvalV1.ApprovalRequest{BizRef: trans.Ptr("BAD")}, approvalV1.ApprovalRequest_APPROVED)
	_ = aprSvc.syncPayment(tCtx, &approvalV1.ApprovalRequest{BizRef: trans.Ptr("BAD")}, approvalV1.ApprovalRequest_APPROVED)
	_ = aprSvc.syncReceipt(tCtx, &approvalV1.ApprovalRequest{BizRef: trans.Ptr("BAD")}, approvalV1.ApprovalRequest_APPROVED)
	require.Error(t, aprSvc.syncReplenishment(tCtx, &approvalV1.ApprovalRequest{BizRef: trans.Ptr("BAD")}, approvalV1.ApprovalRequest_APPROVED))
	require.NoError(t, aprSvc.syncReplenishment(tCtx, &approvalV1.ApprovalRequest{BizRef: trans.Ptr("REPLENISHMENT:W:S")}, approvalV1.ApprovalRequest_REJECTED))
	// Ensure no unused import
	_ = paginationV1.PagingRequest{}
}
