package service

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	approvalV1 "go-wind-erp/api/gen/go/approval/service/v1"
	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
	financeV1 "go-wind-erp/api/gen/go/finance/service/v1"
	internalMessageV1 "go-wind-erp/api/gen/go/internal_message/service/v1"
	inventoryV1 "go-wind-erp/api/gen/go/inventory/service/v1"
	taskV1 "go-wind-erp/api/gen/go/task/service/v1"
	"go-wind-erp/pkg/middleware/auth"
)

type stubTaskClient struct{ taskV1.TaskServiceClient }

func (s *stubTaskClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*taskV1.ListTaskResponse, error) {
	return &taskV1.ListTaskResponse{}, nil
}
func (s *stubTaskClient) Get(_ context.Context, _ *taskV1.GetTaskRequest, _ ...grpc.CallOption) (*taskV1.Task, error) {
	return &taskV1.Task{}, nil
}
func (s *stubTaskClient) ListTaskTypeName(_ context.Context, _ *emptypb.Empty, _ ...grpc.CallOption) (*taskV1.ListTaskTypeNameResponse, error) {
	return &taskV1.ListTaskTypeNameResponse{}, nil
}
func (s *stubTaskClient) Create(_ context.Context, _ *taskV1.CreateTaskRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubTaskClient) Update(_ context.Context, _ *taskV1.UpdateTaskRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubTaskClient) Delete(_ context.Context, _ *taskV1.DeleteTaskRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubTaskClient) ControlTask(_ context.Context, _ *taskV1.ControlTaskRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubTaskClient) StopAllTask(_ context.Context, _ *emptypb.Empty, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubTaskClient) StartAllTask(_ context.Context, _ *emptypb.Empty, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubTaskClient) RestartAllTask(_ context.Context, _ *emptypb.Empty, _ ...grpc.CallOption) (*taskV1.RestartAllTaskResponse, error) {
	return &taskV1.RestartAllTaskResponse{}, nil
}

type stubPickingClient struct{ inventoryV1.StockPickingServiceClient }

func (s *stubPickingClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*inventoryV1.ListStockPickingResponse, error) {
	return &inventoryV1.ListStockPickingResponse{}, nil
}
func (s *stubPickingClient) Get(_ context.Context, _ *inventoryV1.GetStockPickingRequest, _ ...grpc.CallOption) (*inventoryV1.StockPicking, error) {
	return &inventoryV1.StockPicking{}, nil
}
func (s *stubPickingClient) Create(_ context.Context, _ *inventoryV1.CreateStockPickingRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubPickingClient) CreateSalesReturn(_ context.Context, _ *inventoryV1.CreateSalesReturnRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubPickingClient) CreatePurchaseReturn(_ context.Context, _ *inventoryV1.CreatePurchaseReturnRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubPickingClient) Confirm(_ context.Context, _ *inventoryV1.ConfirmStockPickingRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubPickingClient) Validate(_ context.Context, _ *inventoryV1.ValidateStockPickingRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubPickingClient) Cancel(_ context.Context, _ *inventoryV1.CancelStockPickingRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubPickingClient) Delete(_ context.Context, _ *inventoryV1.DeleteStockPickingRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type stubApprovalReqClient struct{ approvalV1.ApprovalRequestServiceClient }

func (s *stubApprovalReqClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*approvalV1.ListApprovalRequestResponse, error) {
	return &approvalV1.ListApprovalRequestResponse{}, nil
}
func (s *stubApprovalReqClient) Get(_ context.Context, _ *approvalV1.GetApprovalRequestRequest, _ ...grpc.CallOption) (*approvalV1.ApprovalRequest, error) {
	return &approvalV1.ApprovalRequest{}, nil
}
func (s *stubApprovalReqClient) Create(_ context.Context, _ *approvalV1.CreateApprovalRequestRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubApprovalReqClient) Delete(_ context.Context, _ *approvalV1.DeleteApprovalRequestRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubApprovalReqClient) Approve(_ context.Context, _ *approvalV1.ApproveApprovalRequestRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubApprovalReqClient) Reject(_ context.Context, _ *approvalV1.RejectApprovalRequestRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubApprovalReqClient) Cancel(_ context.Context, _ *approvalV1.CancelApprovalRequestRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type stubMsgCategoryClient struct{ internalMessageV1.InternalMessageCategoryServiceClient }

func (s *stubMsgCategoryClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*internalMessageV1.ListInternalMessageCategoryResponse, error) {
	return &internalMessageV1.ListInternalMessageCategoryResponse{}, nil
}
func (s *stubMsgCategoryClient) Get(_ context.Context, _ *internalMessageV1.GetInternalMessageCategoryRequest, _ ...grpc.CallOption) (*internalMessageV1.InternalMessageCategory, error) {
	return &internalMessageV1.InternalMessageCategory{}, nil
}
func (s *stubMsgCategoryClient) Create(_ context.Context, _ *internalMessageV1.CreateInternalMessageCategoryRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubMsgCategoryClient) Update(_ context.Context, _ *internalMessageV1.UpdateInternalMessageCategoryRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubMsgCategoryClient) Delete(_ context.Context, _ *internalMessageV1.DeleteInternalMessageCategoryRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type stubMsgRecipientClient struct{ internalMessageV1.InternalMessageRecipientServiceClient }

func (s *stubMsgRecipientClient) ListUserInbox(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*internalMessageV1.ListUserInboxResponse, error) {
	return &internalMessageV1.ListUserInboxResponse{
		Items: []*internalMessageV1.InternalMessageRecipient{{MessageId: trans.Ptr(int64(10))}},
	}, nil
}
func (s *stubMsgRecipientClient) DeleteNotificationFromInbox(_ context.Context, _ *internalMessageV1.DeleteNotificationFromInboxRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubMsgRecipientClient) MarkNotificationAsRead(_ context.Context, _ *internalMessageV1.MarkNotificationAsReadRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubMsgRecipientClient) MarkNotificationsStatus(_ context.Context, _ *internalMessageV1.MarkNotificationsStatusRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type stubAccountingClient struct{ financeV1.AccountingServiceClient }

func (s *stubAccountingClient) ListAccounts(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*financeV1.ListAccountResponse, error) {
	return &financeV1.ListAccountResponse{}, nil
}
func (s *stubAccountingClient) ListJournalEntries(_ context.Context, _ *financeV1.ListJournalEntryRequest, _ ...grpc.CallOption) (*financeV1.ListJournalEntryResponse, error) {
	return &financeV1.ListJournalEntryResponse{}, nil
}
func (s *stubAccountingClient) GetTrialBalance(_ context.Context, _ *financeV1.GetTrialBalanceRequest, _ ...grpc.CallOption) (*financeV1.TrialBalanceResponse, error) {
	return &financeV1.TrialBalanceResponse{}, nil
}

func TestTaskPickingApprovalMessageAndAccountingServices(t *testing.T) {
	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 1, TenantId: trans.Ptr(int64(0)), IsPlatformAdmin: trans.Ptr(true)})
	mask := &fieldmaskpb.FieldMask{Paths: []string{"name"}}

	ts := &TaskService{log: log.NewHelper(log.DefaultLogger), taskServiceClient: &stubTaskClient{}}
	_, err := ts.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = ts.Get(ctx, &taskV1.GetTaskRequest{})
	require.NoError(t, err)
	_, err = ts.ListTaskTypeName(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	_, err = ts.Create(ctx, nil)
	assert.Error(t, err)
	_, err = ts.Update(ctx, nil)
	assert.Error(t, err)
	_, err = ts.Create(ctx, &taskV1.CreateTaskRequest{Data: &taskV1.Task{}})
	require.NoError(t, err)
	_, err = ts.Update(ctx, &taskV1.UpdateTaskRequest{Id: 1, Data: &taskV1.Task{}, UpdateMask: mask})
	require.NoError(t, err)
	_, err = ts.Delete(ctx, &taskV1.DeleteTaskRequest{})
	require.NoError(t, err)
	_, err = ts.ControlTask(ctx, &taskV1.ControlTaskRequest{})
	require.NoError(t, err)
	_, err = ts.StopAllTask(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	_, err = ts.StartAllTask(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	_, err = ts.RestartAllTask(ctx, &emptypb.Empty{})
	require.NoError(t, err)

	sps := &StockPickingService{stockPickingServiceClient: &stubPickingClient{}}
	_, err = sps.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = sps.Get(ctx, &inventoryV1.GetStockPickingRequest{})
	require.NoError(t, err)
	_, err = sps.Create(ctx, nil)
	assert.Error(t, err)
	_, err = sps.Create(ctx, &inventoryV1.CreateStockPickingRequest{Data: &inventoryV1.StockPicking{}})
	require.NoError(t, err)
	_, err = sps.CreateSalesReturn(ctx, &inventoryV1.CreateSalesReturnRequest{})
	require.NoError(t, err)
	_, err = sps.CreatePurchaseReturn(ctx, &inventoryV1.CreatePurchaseReturnRequest{})
	require.NoError(t, err)
	_, err = sps.Confirm(ctx, &inventoryV1.ConfirmStockPickingRequest{})
	require.NoError(t, err)
	_, err = sps.Validate(ctx, &inventoryV1.ValidateStockPickingRequest{})
	require.NoError(t, err)
	_, err = sps.Cancel(ctx, &inventoryV1.CancelStockPickingRequest{})
	require.NoError(t, err)
	_, err = sps.Delete(ctx, &inventoryV1.DeleteStockPickingRequest{})
	require.NoError(t, err)

	ars := &ApprovalRequestService{approvalRequestServiceClient: &stubApprovalReqClient{}}
	_, err = ars.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = ars.Get(ctx, &approvalV1.GetApprovalRequestRequest{})
	require.NoError(t, err)
	_, err = ars.Create(ctx, nil)
	assert.Error(t, err)
	_, err = ars.Create(ctx, &approvalV1.CreateApprovalRequestRequest{Data: &approvalV1.ApprovalRequest{}})
	require.NoError(t, err)
	_, err = ars.Delete(ctx, &approvalV1.DeleteApprovalRequestRequest{})
	require.NoError(t, err)
	_, err = ars.Approve(ctx, &approvalV1.ApproveApprovalRequestRequest{})
	require.NoError(t, err)
	_, err = ars.Reject(ctx, &approvalV1.RejectApprovalRequestRequest{})
	require.NoError(t, err)
	_, err = ars.Cancel(ctx, &approvalV1.CancelApprovalRequestRequest{})
	require.NoError(t, err)

	mcs := &InternalMessageCategoryService{log: log.NewHelper(log.DefaultLogger), messageCategoryServiceClient: &stubMsgCategoryClient{}}
	_, err = mcs.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = mcs.Get(ctx, &internalMessageV1.GetInternalMessageCategoryRequest{})
	require.NoError(t, err)
	_, err = mcs.Create(ctx, nil)
	assert.Error(t, err)
	_, err = mcs.Update(ctx, nil)
	assert.Error(t, err)
	_, err = mcs.Create(ctx, &internalMessageV1.CreateInternalMessageCategoryRequest{Data: &internalMessageV1.InternalMessageCategory{}})
	require.NoError(t, err)
	_, err = mcs.Update(ctx, &internalMessageV1.UpdateInternalMessageCategoryRequest{Id: 1, Data: &internalMessageV1.InternalMessageCategory{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}}})
	require.NoError(t, err)
	_, err = mcs.Delete(ctx, &internalMessageV1.DeleteInternalMessageCategoryRequest{})
	require.NoError(t, err)

	mrs := &InternalMessageRecipientService{
		log:                           log.NewHelper(log.DefaultLogger),
		messageServiceClient:          &stubMsgClient{},
		messageRecipientServiceClient: &stubMsgRecipientClient{},
	}
	_, err = mrs.ListUserInbox(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = mrs.DeleteNotificationFromInbox(ctx, &internalMessageV1.DeleteNotificationFromInboxRequest{})
	require.NoError(t, err)
	_, err = mrs.MarkNotificationAsRead(ctx, &internalMessageV1.MarkNotificationAsReadRequest{})
	require.NoError(t, err)
	_, err = mrs.MarkNotificationsStatus(ctx, &internalMessageV1.MarkNotificationsStatusRequest{})
	require.NoError(t, err)

	acs := &AccountingService{accountingServiceClient: &stubAccountingClient{}}
	_, err = acs.ListAccounts(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = acs.ListJournalEntries(ctx, &financeV1.ListJournalEntryRequest{})
	require.NoError(t, err)
	_, err = acs.GetTrialBalance(ctx, &financeV1.GetTrialBalanceRequest{})
	require.NoError(t, err)
}
