package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"

	adminV1 "go-wind-erp/api/gen/go/admin/service/v1"
	approvalV1 "go-wind-erp/api/gen/go/approval/service/v1"
	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
	dictV1 "go-wind-erp/api/gen/go/dict/service/v1"
	financeV1 "go-wind-erp/api/gen/go/finance/service/v1"
	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	inventoryV1 "go-wind-erp/api/gen/go/inventory/service/v1"
	procurementV1 "go-wind-erp/api/gen/go/procurement/service/v1"
	salesV1 "go-wind-erp/api/gen/go/sales/service/v1"
	"go-wind-erp/pkg/middleware/auth"
)

func newAppTestCtx(t *testing.T) (*bootstrap.Context, context.Context) {
	t.Helper()
	bctx := bootstrap.NewContext(context.Background(), nil)
	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId:   42,
		TenantId: trans.Ptr(int64(1)),
		Username: trans.Ptr("app-user"),
		Jti:      trans.Ptr("jti-42"),
	})
	return bctx, ctx
}

type fakeWarehouseClient struct{ inventoryV1.WarehouseServiceClient }

func (fakeWarehouseClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*inventoryV1.ListWarehouseResponse, error) {
	return &inventoryV1.ListWarehouseResponse{Total: 1}, nil
}
func (fakeWarehouseClient) Get(context.Context, *inventoryV1.GetWarehouseRequest, ...grpc.CallOption) (*inventoryV1.Warehouse, error) {
	return &inventoryV1.Warehouse{Code: trans.Ptr("WH1")}, nil
}

type fakeStockLotClient struct{ inventoryV1.StockLotServiceClient }

func (fakeStockLotClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*inventoryV1.ListStockLotResponse, error) {
	return &inventoryV1.ListStockLotResponse{Total: 2}, nil
}

type fakeStockQuantClient struct{ inventoryV1.StockQuantServiceClient }

func (fakeStockQuantClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*inventoryV1.ListStockQuantResponse, error) {
	return &inventoryV1.ListStockQuantResponse{Total: 3}, nil
}
func (fakeStockQuantClient) Get(context.Context, *inventoryV1.GetStockQuantRequest, ...grpc.CallOption) (*inventoryV1.StockQuant, error) {
	return &inventoryV1.StockQuant{}, nil
}
func (fakeStockQuantClient) GetOverview(context.Context, *inventoryV1.GetStockQuantOverviewRequest, ...grpc.CallOption) (*inventoryV1.StockQuantOverview, error) {
	return &inventoryV1.StockQuantOverview{}, nil
}

type fakeDictEntryClient struct{ dictV1.DictEntryServiceClient }

func (fakeDictEntryClient) ListByTypeCode(context.Context, *dictV1.ListDictEntryByTypeCodeRequest, ...grpc.CallOption) (*dictV1.ListDictEntryByTypeCodeResponse, error) {
	return &dictV1.ListDictEntryByTypeCodeResponse{}, nil
}

type fakeFinanceReportClient struct{ adminV1.FinanceReportServiceClient }

func (fakeFinanceReportClient) GetFinanceSummary(context.Context, *emptypb.Empty, ...grpc.CallOption) (*financeV1.FinanceSummaryResponse, error) {
	return &financeV1.FinanceSummaryResponse{}, nil
}

type fakeApprovalClient struct{ approvalV1.ApprovalRequestServiceClient }

func (fakeApprovalClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*approvalV1.ListApprovalRequestResponse, error) {
	return &approvalV1.ListApprovalRequestResponse{}, nil
}
func (fakeApprovalClient) Get(context.Context, *approvalV1.GetApprovalRequestRequest, ...grpc.CallOption) (*approvalV1.ApprovalRequest, error) {
	return &approvalV1.ApprovalRequest{}, nil
}
func (fakeApprovalClient) Approve(context.Context, *approvalV1.ApproveApprovalRequestRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (fakeApprovalClient) Reject(context.Context, *approvalV1.RejectApprovalRequestRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (fakeApprovalClient) Cancel(context.Context, *approvalV1.CancelApprovalRequestRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fakePayableClient struct{ financeV1.PayableServiceClient }

func (fakePayableClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*financeV1.ListPayableResponse, error) {
	return &financeV1.ListPayableResponse{}, nil
}
func (fakePayableClient) Get(context.Context, *financeV1.GetPayableRequest, ...grpc.CallOption) (*financeV1.Payable, error) {
	return &financeV1.Payable{}, nil
}

type fakePaymentClient struct{ financeV1.PaymentServiceClient }

func (fakePaymentClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*financeV1.ListPaymentResponse, error) {
	return &financeV1.ListPaymentResponse{}, nil
}
func (fakePaymentClient) Get(context.Context, *financeV1.GetPaymentRequest, ...grpc.CallOption) (*financeV1.Payment, error) {
	return &financeV1.Payment{}, nil
}

type fakePurchaseOrderClient struct{ procurementV1.PurchaseOrderServiceClient }

func (fakePurchaseOrderClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*procurementV1.ListPurchaseOrderResponse, error) {
	return &procurementV1.ListPurchaseOrderResponse{}, nil
}
func (fakePurchaseOrderClient) Get(context.Context, *procurementV1.GetPurchaseOrderRequest, ...grpc.CallOption) (*procurementV1.PurchaseOrder, error) {
	return &procurementV1.PurchaseOrder{}, nil
}

type fakeSalesOrderClient struct{ salesV1.SalesOrderServiceClient }

func (fakeSalesOrderClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*salesV1.ListSalesOrderResponse, error) {
	return &salesV1.ListSalesOrderResponse{}, nil
}
func (fakeSalesOrderClient) Get(context.Context, *salesV1.GetSalesOrderRequest, ...grpc.CallOption) (*salesV1.SalesOrder, error) {
	return &salesV1.SalesOrder{}, nil
}

type fakeStockPickingClient struct{ inventoryV1.StockPickingServiceClient }

func (fakeStockPickingClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*inventoryV1.ListStockPickingResponse, error) {
	return &inventoryV1.ListStockPickingResponse{}, nil
}
func (fakeStockPickingClient) Get(context.Context, *inventoryV1.GetStockPickingRequest, ...grpc.CallOption) (*inventoryV1.StockPicking, error) {
	return &inventoryV1.StockPicking{}, nil
}
func (fakeStockPickingClient) Create(context.Context, *inventoryV1.CreateStockPickingRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (fakeStockPickingClient) Confirm(context.Context, *inventoryV1.ConfirmStockPickingRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (fakeStockPickingClient) Validate(context.Context, *inventoryV1.ValidateStockPickingRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (fakeStockPickingClient) Cancel(context.Context, *inventoryV1.CancelStockPickingRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (fakeStockPickingClient) CreateSalesReturn(context.Context, *inventoryV1.CreateSalesReturnRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (fakeStockPickingClient) CreatePurchaseReturn(context.Context, *inventoryV1.CreatePurchaseReturnRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fakeUserClient struct{ identityV1.UserServiceClient }

func (fakeUserClient) Get(_ context.Context, req *identityV1.GetUserRequest, _ ...grpc.CallOption) (*identityV1.User, error) {
	return &identityV1.User{Id: trans.Ptr(req.GetId())}, nil
}
func (fakeUserClient) Update(context.Context, *identityV1.UpdateUserRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (fakeUserClient) UploadAvatar(context.Context, *identityV1.UploadAvatarRequest, ...grpc.CallOption) (*identityV1.UploadAvatarResponse, error) {
	return &identityV1.UploadAvatarResponse{}, nil
}
func (fakeUserClient) DeleteAvatar(context.Context, *emptypb.Empty, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (fakeUserClient) BindContact(context.Context, *identityV1.BindContactRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (fakeUserClient) VerifyContact(context.Context, *identityV1.VerifyContactRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fakeUserCredClient struct{ authenticationV1.UserCredentialServiceClient }

func (fakeUserCredClient) ChangeCredential(context.Context, *authenticationV1.ChangeCredentialRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fakeAuthClient struct{ authenticationV1.AuthenticationServiceClient }

func (fakeAuthClient) Login(_ context.Context, req *authenticationV1.LoginRequest, _ ...grpc.CallOption) (*authenticationV1.LoginResponse, error) {
	return &authenticationV1.LoginResponse{AccessToken: "tok-" + req.GetClientType().String()}, nil
}
func (fakeAuthClient) Logout(context.Context, *authenticationV1.LogoutRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (fakeAuthClient) RefreshToken(context.Context, *authenticationV1.LoginRequest, ...grpc.CallOption) (*authenticationV1.LoginResponse, error) {
	return &authenticationV1.LoginResponse{AccessToken: "refreshed"}, nil
}

func TestAppFacades(t *testing.T) {
	bctx, ctx := newAppTestCtx(t)
	anonCtx := context.Background()

	wh := NewWarehouseService(bctx, fakeWarehouseClient{})
	wList, err := wh.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, int64(1), wList.GetTotal())
	_, err = wh.Get(ctx, &inventoryV1.GetWarehouseRequest{})
	require.NoError(t, err)

	lot := NewStockLotService(bctx, fakeStockLotClient{})
	_, err = lot.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)

	sq := NewStockQuantService(bctx, fakeStockQuantClient{})
	_, err = sq.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = sq.Get(ctx, &inventoryV1.GetStockQuantRequest{})
	require.NoError(t, err)
	_, err = sq.GetOverview(ctx, &inventoryV1.GetStockQuantOverviewRequest{})
	require.NoError(t, err)

	dl := NewDictEntryLookup(bctx, fakeDictEntryClient{})
	_, err = dl.ListByTypeCode(ctx, &dictV1.ListDictEntryByTypeCodeRequest{})
	require.NoError(t, err)

	fs := NewFinanceSummaryService(bctx, fakeFinanceReportClient{})
	_, err = fs.GetFinanceSummary(ctx, &emptypb.Empty{})
	require.NoError(t, err)

	ar := NewApprovalRequestService(bctx, fakeApprovalClient{})
	_, err = ar.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = ar.Get(ctx, &approvalV1.GetApprovalRequestRequest{})
	require.NoError(t, err)
	_, err = ar.Approve(ctx, &approvalV1.ApproveApprovalRequestRequest{})
	require.NoError(t, err)
	_, err = ar.Reject(ctx, &approvalV1.RejectApprovalRequestRequest{})
	require.NoError(t, err)
	_, err = ar.Cancel(ctx, &approvalV1.CancelApprovalRequestRequest{})
	require.NoError(t, err)

	pay := NewPayableService(bctx, fakePayableClient{})
	_, err = pay.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = pay.Get(ctx, &financeV1.GetPayableRequest{})
	require.NoError(t, err)

	pmt := NewPaymentService(bctx, fakePaymentClient{})
	_, err = pmt.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = pmt.Get(ctx, &financeV1.GetPaymentRequest{})
	require.NoError(t, err)

	po := NewPurchaseOrderService(bctx, fakePurchaseOrderClient{})
	_, err = po.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = po.Get(ctx, &procurementV1.GetPurchaseOrderRequest{})
	require.NoError(t, err)

	so := NewSalesOrderService(bctx, fakeSalesOrderClient{})
	_, err = so.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = so.Get(ctx, &salesV1.GetSalesOrderRequest{})
	require.NoError(t, err)

	sp := NewStockPickingService(bctx, fakeStockPickingClient{})
	_, err = sp.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = sp.Get(ctx, &inventoryV1.GetStockPickingRequest{})
	require.NoError(t, err)
	_, err = sp.Create(ctx, &inventoryV1.CreateStockPickingRequest{})
	require.NoError(t, err)
	_, err = sp.Confirm(ctx, &inventoryV1.ConfirmStockPickingRequest{})
	require.NoError(t, err)
	_, err = sp.Validate(ctx, &inventoryV1.ValidateStockPickingRequest{})
	require.NoError(t, err)
	_, err = sp.Cancel(ctx, &inventoryV1.CancelStockPickingRequest{})
	require.NoError(t, err)
	_, err = sp.CreateSalesReturn(ctx, &inventoryV1.CreateSalesReturnRequest{})
	require.NoError(t, err)
	_, err = sp.CreatePurchaseReturn(ctx, &inventoryV1.CreatePurchaseReturnRequest{})
	require.NoError(t, err)

	up := NewUserProfileService(bctx, fakeUserClient{}, nil, nil, nil, nil, fakeUserCredClient{})
	_, err = up.GetUser(anonCtx, &emptypb.Empty{})
	assert.Error(t, err)
	u, err := up.GetUser(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	assert.Equal(t, int64(42), u.GetId())
	_, err = up.UpdateUser(anonCtx, &identityV1.UpdateUserRequest{Data: &identityV1.User{}})
	assert.Error(t, err)
	_, err = up.UpdateUser(ctx, &identityV1.UpdateUserRequest{Data: &identityV1.User{}})
	require.NoError(t, err)
	_, err = up.ChangePassword(anonCtx, &identityV1.ChangePasswordRequest{})
	assert.Error(t, err)
	_, err = up.ChangePassword(ctx, &identityV1.ChangePasswordRequest{})
	require.NoError(t, err)
	_, err = up.UploadAvatar(ctx, &identityV1.UploadAvatarRequest{})
	require.NoError(t, err)
	_, err = up.DeleteAvatar(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	_, err = up.BindContact(ctx, &identityV1.BindContactRequest{})
	require.NoError(t, err)
	_, err = up.VerifyContact(ctx, &identityV1.VerifyContactRequest{})
	require.NoError(t, err)

	as := NewAuthenticationService(bctx, fakeAuthClient{})
	_, err = as.Login(ctx, nil)
	assert.Error(t, err)
	_, err = as.Login(ctx, &authenticationV1.LoginRequest{GrantType: authenticationV1.GrantType_password})
	require.NoError(t, err)
	_, err = as.Login(anonCtx, &authenticationV1.LoginRequest{GrantType: authenticationV1.GrantType_refresh_token})
	assert.Error(t, err)
	_, err = as.Login(ctx, &authenticationV1.LoginRequest{GrantType: authenticationV1.GrantType_refresh_token})
	require.NoError(t, err)
	_, err = as.Logout(anonCtx, &emptypb.Empty{})
	assert.Error(t, err)
	_, err = as.Logout(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	_, err = as.RefreshToken(ctx, nil)
	assert.Error(t, err)
	_, err = as.RefreshToken(anonCtx, &authenticationV1.LoginRequest{})
	assert.Error(t, err)
	_, err = as.RefreshToken(ctx, &authenticationV1.LoginRequest{})
	require.NoError(t, err)
}
