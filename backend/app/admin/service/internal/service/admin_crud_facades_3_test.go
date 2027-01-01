package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"

	approvalV1 "go-wind-erp/api/gen/go/approval/service/v1"
	auditV1 "go-wind-erp/api/gen/go/audit/service/v1"
	inventoryV1 "go-wind-erp/api/gen/go/inventory/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
)

type stubApiAuditClient struct{ auditV1.ApiAuditLogServiceClient }

func (s *stubApiAuditClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*auditV1.ListApiAuditLogResponse, error) {
	return &auditV1.ListApiAuditLogResponse{
		Items: []*auditV1.ApiAuditLog{nil, {Path: trans.Ptr("/a"), HttpMethod: trans.Ptr("GET")}},
	}, nil
}
func (s *stubApiAuditClient) Get(_ context.Context, _ *auditV1.GetApiAuditLogRequest, _ ...grpc.CallOption) (*auditV1.ApiAuditLog, error) {
	return &auditV1.ApiAuditLog{Path: trans.Ptr("/a"), HttpMethod: trans.Ptr("GET")}, nil
}
func (s *stubApiAuditClient) Create(_ context.Context, _ *auditV1.CreateApiAuditLogRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type stubApiListForAuditClient struct{ permissionV1.ApiServiceClient }

func (s *stubApiListForAuditClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*permissionV1.ListApiResponse, error) {
	return &permissionV1.ListApiResponse{
		Items: []*permissionV1.Api{{Path: trans.Ptr("/a"), Method: trans.Ptr("GET"), Description: trans.Ptr("desc"), ModuleDescription: trans.Ptr("mod")}},
	}, nil
}

type stubLoginAuditClient struct{ auditV1.LoginAuditLogServiceClient }

func (s *stubLoginAuditClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*auditV1.ListLoginAuditLogResponse, error) {
	return &auditV1.ListLoginAuditLogResponse{}, nil
}
func (s *stubLoginAuditClient) Get(_ context.Context, _ *auditV1.GetLoginAuditLogRequest, _ ...grpc.CallOption) (*auditV1.LoginAuditLog, error) {
	return &auditV1.LoginAuditLog{}, nil
}
func (s *stubLoginAuditClient) Create(_ context.Context, _ *auditV1.CreateLoginAuditLogRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type stubDataAccessAuditClient struct{ auditV1.DataAccessAuditLogServiceClient }

func (s *stubDataAccessAuditClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*auditV1.ListDataAccessAuditLogResponse, error) {
	return &auditV1.ListDataAccessAuditLogResponse{}, nil
}
func (s *stubDataAccessAuditClient) Get(_ context.Context, _ *auditV1.GetDataAccessAuditLogRequest, _ ...grpc.CallOption) (*auditV1.DataAccessAuditLog, error) {
	return &auditV1.DataAccessAuditLog{}, nil
}
func (s *stubDataAccessAuditClient) Create(_ context.Context, _ *auditV1.CreateDataAccessAuditLogRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type stubOpAuditClient struct{ auditV1.OperationAuditLogServiceClient }

func (s *stubOpAuditClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*auditV1.ListOperationAuditLogResponse, error) {
	return &auditV1.ListOperationAuditLogResponse{}, nil
}
func (s *stubOpAuditClient) Get(_ context.Context, _ *auditV1.GetOperationAuditLogRequest, _ ...grpc.CallOption) (*auditV1.OperationAuditLog, error) {
	return &auditV1.OperationAuditLog{}, nil
}
func (s *stubOpAuditClient) Create(_ context.Context, _ *auditV1.CreateOperationAuditLogRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type stubPermAuditClient struct{ auditV1.PermissionAuditLogServiceClient }

func (s *stubPermAuditClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*auditV1.ListPermissionAuditLogResponse, error) {
	return &auditV1.ListPermissionAuditLogResponse{}, nil
}
func (s *stubPermAuditClient) Get(_ context.Context, _ *auditV1.GetPermissionAuditLogRequest, _ ...grpc.CallOption) (*auditV1.PermissionAuditLog, error) {
	return &auditV1.PermissionAuditLog{}, nil
}
func (s *stubPermAuditClient) Create(_ context.Context, _ *auditV1.CreatePermissionAuditLogRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type stubPolicyEvalClient struct{ permissionV1.PolicyEvaluationLogServiceClient }

func (s *stubPolicyEvalClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*permissionV1.ListPolicyEvaluationLogResponse, error) {
	return &permissionV1.ListPolicyEvaluationLogResponse{}, nil
}
func (s *stubPolicyEvalClient) Get(_ context.Context, _ *permissionV1.GetPolicyEvaluationLogRequest, _ ...grpc.CallOption) (*permissionV1.PolicyEvaluationLog, error) {
	return &permissionV1.PolicyEvaluationLog{}, nil
}
func (s *stubPolicyEvalClient) Create(_ context.Context, _ *permissionV1.CreatePolicyEvaluationLogRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type stubStockQuantClient struct{ inventoryV1.StockQuantServiceClient }

func (s *stubStockQuantClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*inventoryV1.ListStockQuantResponse, error) {
	return &inventoryV1.ListStockQuantResponse{}, nil
}
func (s *stubStockQuantClient) Get(_ context.Context, _ *inventoryV1.GetStockQuantRequest, _ ...grpc.CallOption) (*inventoryV1.StockQuant, error) {
	return &inventoryV1.StockQuant{}, nil
}
func (s *stubStockQuantClient) GetOverview(_ context.Context, _ *inventoryV1.GetStockQuantOverviewRequest, _ ...grpc.CallOption) (*inventoryV1.StockQuantOverview, error) {
	return &inventoryV1.StockQuantOverview{}, nil
}
func (s *stubStockQuantClient) GetMovementTrend(_ context.Context, _ *inventoryV1.GetMovementTrendRequest, _ ...grpc.CallOption) (*inventoryV1.MovementTrendResponse, error) {
	return &inventoryV1.MovementTrendResponse{}, nil
}

type stubStockLotClient struct{ inventoryV1.StockLotServiceClient }

func (s *stubStockLotClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*inventoryV1.ListStockLotResponse, error) {
	return &inventoryV1.ListStockLotResponse{}, nil
}

type stubApprovalFlowClient struct{ approvalV1.ApprovalFlowServiceClient }

func (s *stubApprovalFlowClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*approvalV1.ListApprovalFlowResponse, error) {
	return &approvalV1.ListApprovalFlowResponse{}, nil
}
func (s *stubApprovalFlowClient) Get(_ context.Context, _ *approvalV1.GetApprovalFlowRequest, _ ...grpc.CallOption) (*approvalV1.ApprovalFlow, error) {
	return &approvalV1.ApprovalFlow{}, nil
}
func (s *stubApprovalFlowClient) Create(_ context.Context, _ *approvalV1.CreateApprovalFlowRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubApprovalFlowClient) Update(_ context.Context, _ *approvalV1.UpdateApprovalFlowRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubApprovalFlowClient) Delete(_ context.Context, _ *approvalV1.DeleteApprovalFlowRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func TestAuditLogStockAndApprovalFlowServices(t *testing.T) {
	ctx := context.Background()

	aas := &ApiAuditLogService{apiAuditLogServiceClient: &stubApiAuditClient{}, apiServiceClient: &stubApiListForAuditClient{}}
	listResp, err := aas.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, "desc", listResp.Items[1].GetApiDescription())
	assert.Equal(t, "mod", listResp.Items[1].GetApiModule())
	getResp, err := aas.Get(ctx, &auditV1.GetApiAuditLogRequest{})
	require.NoError(t, err)
	assert.Equal(t, "desc", getResp.GetApiDescription())

	las := &LoginAuditLogService{loginAuditLogServiceClient: &stubLoginAuditClient{}}
	_, err = las.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = las.Get(ctx, &auditV1.GetLoginAuditLogRequest{})
	require.NoError(t, err)
	_, err = las.Create(ctx, nil)
	assert.Error(t, err)
	_, err = las.Create(ctx, &auditV1.CreateLoginAuditLogRequest{Data: &auditV1.LoginAuditLog{}})
	require.NoError(t, err)

	das := &DataAccessAuditLogService{dataAccessAuditLogServiceClient: &stubDataAccessAuditClient{}}
	_, err = das.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = das.Get(ctx, &auditV1.GetDataAccessAuditLogRequest{})
	require.NoError(t, err)
	_, err = das.Create(ctx, nil)
	assert.Error(t, err)
	_, err = das.Create(ctx, &auditV1.CreateDataAccessAuditLogRequest{Data: &auditV1.DataAccessAuditLog{}})
	require.NoError(t, err)

	oas := &OperationAuditLogService{operationAuditLogServiceClient: &stubOpAuditClient{}}
	_, err = oas.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = oas.Get(ctx, &auditV1.GetOperationAuditLogRequest{})
	require.NoError(t, err)
	_, err = oas.Create(ctx, nil)
	assert.Error(t, err)
	_, err = oas.Create(ctx, &auditV1.CreateOperationAuditLogRequest{Data: &auditV1.OperationAuditLog{}})
	require.NoError(t, err)

	pas := &PermissionAuditLogService{permissionAuditLogServiceClient: &stubPermAuditClient{}}
	_, err = pas.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = pas.Get(ctx, &auditV1.GetPermissionAuditLogRequest{})
	require.NoError(t, err)
	_, err = pas.Create(ctx, nil)
	assert.Error(t, err)
	_, err = pas.Create(ctx, &auditV1.CreatePermissionAuditLogRequest{Data: &auditV1.PermissionAuditLog{}})
	require.NoError(t, err)

	pes := &PolicyEvaluationLogService{policyEvaluationLogServiceClient: &stubPolicyEvalClient{}}
	_, err = pes.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = pes.Get(ctx, &permissionV1.GetPolicyEvaluationLogRequest{})
	require.NoError(t, err)
	_, err = pes.Create(ctx, nil)
	assert.Error(t, err)
	_, err = pes.Create(ctx, &permissionV1.CreatePolicyEvaluationLogRequest{Data: &permissionV1.PolicyEvaluationLog{}})
	require.NoError(t, err)

	sqs := &StockQuantService{stockQuantServiceClient: &stubStockQuantClient{}}
	_, err = sqs.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = sqs.Get(ctx, &inventoryV1.GetStockQuantRequest{})
	require.NoError(t, err)
	_, err = sqs.GetOverview(ctx, &inventoryV1.GetStockQuantOverviewRequest{})
	require.NoError(t, err)
	_, err = sqs.GetMovementTrend(ctx, &inventoryV1.GetMovementTrendRequest{})
	require.NoError(t, err)

	sls := &StockLotService{stockLotServiceClient: &stubStockLotClient{}}
	_, err = sls.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)

	afs := &ApprovalFlowService{approvalFlowServiceClient: &stubApprovalFlowClient{}}
	_, err = afs.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = afs.Get(ctx, &approvalV1.GetApprovalFlowRequest{})
	require.NoError(t, err)
	_, err = afs.Create(ctx, &approvalV1.CreateApprovalFlowRequest{})
	require.NoError(t, err)
	_, err = afs.Update(ctx, &approvalV1.UpdateApprovalFlowRequest{})
	require.NoError(t, err)
	_, err = afs.Delete(ctx, &approvalV1.DeleteApprovalFlowRequest{})
	require.NoError(t, err)
}
