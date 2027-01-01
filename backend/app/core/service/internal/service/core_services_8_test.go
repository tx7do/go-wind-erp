package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/password"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	"go-wind-erp/app/core/service/internal/data"
	appViewer "go-wind-erp/pkg/entgo/viewer"

	billingV1 "go-wind-erp/api/gen/go/billing/service/v1"
	internalMessageV1 "go-wind-erp/api/gen/go/internal_message/service/v1"
)

func TestCoreServices_Batch8_IMAndBilling(t *testing.T) {
	ctx, bctx, ec := newCoreTestEnv(t)

	// Shared user/rbac repos for InternalMessageService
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

	// Seed default admin user (id=1)
	_ = NewUserService(bctx, userRepo, roleRepo, credRepo, data.NewPositionRepo(bctx, ec), data.NewOrgUnitRepo(bctx, ec), tenantRepo, memRepo, nil, nil, nil, nil)

	// InternalMessageService + InternalMessageRecipientService
	catRepo := data.NewInternalMessageCategoryRepo(bctx, ec)
	recRepo := data.NewInternalMessageRecipientRepo(bctx, ec)
	msgRepo := data.NewInternalMessageRepo(bctx, ec, recRepo)
	imSvc := NewInternalMessageService(bctx, msgRepo, catRepo, recRepo, userRepo)
	imrSvc := NewInternalMessageRecipientService(bctx, msgRepo, recRepo)

	createdMsg, err := imSvc.CreateMessage(ctx, &internalMessageV1.CreateInternalMessageRequest{
		Data: &internalMessageV1.InternalMessage{
			Title:   trans.Ptr("Welcome"),
			Content: trans.Ptr("Hello ERP"),
			Status:  internalMessageV1.InternalMessage_PUBLISHED.Enum(),
			Type:    internalMessageV1.InternalMessage_NOTIFICATION.Enum(),
		},
	})
	require.NoError(t, err)
	msgID := createdMsg.GetId()

	msgs, err := imSvc.ListMessage(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, msgs.Items, 1)

	gotMsg, err := imSvc.GetMessage(ctx, &internalMessageV1.GetInternalMessageRequest{QueryBy: &internalMessageV1.GetInternalMessageRequest_Id{Id: msgID}})
	require.NoError(t, err)
	assert.Equal(t, "Welcome", gotMsg.GetTitle())

	_, err = imSvc.UpdateMessage(ctx, &internalMessageV1.UpdateInternalMessageRequest{
		Id:         msgID,
		Data:       &internalMessageV1.InternalMessage{Id: trans.Ptr(msgID), Title: trans.Ptr("Welcome v2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title"}},
	})
	require.NoError(t, err)

	// SendMessage to user 1
	userCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 0, 0, "", 0))
	sendResp, err := imSvc.SendMessage(userCtx, &internalMessageV1.SendMessageRequest{
		Title:           trans.Ptr("Direct"),
		Content:         "Ping",
		Type:            internalMessageV1.InternalMessage_PRIVATE,
		RecipientUserId: trans.Ptr(int64(1)),
	})
	require.NoError(t, err)
	assert.NotZero(t, sendResp.GetMessageId())

	// Inbox list
	inbox, err := imrSvc.ListUserInbox(userCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.NotEmpty(t, inbox.Items)

	_, err = imrSvc.MarkNotificationAsRead(userCtx, &internalMessageV1.MarkNotificationAsReadRequest{
		UserId:       1,
		RecipientIds: []int64{inbox.Items[0].GetId()},
	})
	require.NoError(t, err)

	_, err = imSvc.RevokeMessage(userCtx, &internalMessageV1.RevokeMessageRequest{MessageId: msgID})
	require.NoError(t, err)

	_, err = imSvc.DeleteMessage(ctx, &internalMessageV1.DeleteInternalMessageRequest{QueryBy: &internalMessageV1.DeleteInternalMessageRequest_Id{Id: msgID}})
	require.NoError(t, err)

	// BillingService + PlanAdminService full lifecycle
	planRepo := data.NewPlanRepo(bctx, ec)
	subRepo := data.NewSubscriptionRepo(bctx, ec)
	poRepo := data.NewPurchaseOrderRepo(bctx, ec)
	soRepo := data.NewSalesOrderRepo(bctx, ec)
	billSvc := NewBillingService(bctx, planRepo, subRepo, userRepo, poRepo, soRepo)

	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "", 0))
	sub, err := billSvc.GetMySubscription(tCtx, &emptypb.Empty{})
	require.NoError(t, err)
	assert.NotNil(t, sub)

	_, err = billSvc.ChangePlan(tCtx, &billingV1.ChangePlanRequest{PlanCode: "PRO"})
	require.NoError(t, err)
	_, err = billSvc.Renew(tCtx, &emptypb.Empty{})
	require.NoError(t, err)

	paSvc := NewPlanAdminService(bctx, planRepo)
	pList, err := paSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.NotEmpty(t, pList.Items)
	pCnt, err := paSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Greater(t, pCnt.GetCount(), int64(0))
	_, err = paSvc.Get(ctx, &billingV1.GetPlanRequest{QueryBy: &billingV1.GetPlanRequest_Id{Id: pList.Items[0].GetId()}})
	require.NoError(t, err)
	_, err = paSvc.Create(ctx, &billingV1.CreatePlanRequest{
		Data: &billingV1.Plan{Code: trans.Ptr("ENTERPRISE"), Name: trans.Ptr("Enterprise")},
	})
	require.NoError(t, err)
}
