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

	adminV1 "go-wind-erp/api/gen/go/admin/service/v1"
	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
	financeV1 "go-wind-erp/api/gen/go/finance/service/v1"
	"go-wind-erp/pkg/middleware/auth"
)

type stubReceivableClient struct {
	financeV1.ReceivableServiceClient
	created *financeV1.CreateReceivableRequest
}

func (s *stubReceivableClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*financeV1.ListReceivableResponse, error) {
	return &financeV1.ListReceivableResponse{}, nil
}
func (s *stubReceivableClient) Get(_ context.Context, _ *financeV1.GetReceivableRequest, _ ...grpc.CallOption) (*financeV1.Receivable, error) {
	return &financeV1.Receivable{}, nil
}
func (s *stubReceivableClient) AgingReport(_ context.Context, _ *emptypb.Empty, _ ...grpc.CallOption) (*financeV1.AgingReportResponse, error) {
	return &financeV1.AgingReportResponse{}, nil
}
func (s *stubReceivableClient) Create(_ context.Context, req *financeV1.CreateReceivableRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	s.created = req
	return &emptypb.Empty{}, nil
}
func (s *stubReceivableClient) Delete(_ context.Context, _ *financeV1.DeleteReceivableRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubReceivableClient) Cancel(_ context.Context, _ *financeV1.CancelReceivableRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type stubReceiptClient struct {
	financeV1.ReceiptServiceClient
	created *financeV1.CreateReceiptRequest
}

func (s *stubReceiptClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*financeV1.ListReceiptResponse, error) {
	return &financeV1.ListReceiptResponse{}, nil
}
func (s *stubReceiptClient) Get(_ context.Context, _ *financeV1.GetReceiptRequest, _ ...grpc.CallOption) (*financeV1.Receipt, error) {
	return &financeV1.Receipt{}, nil
}
func (s *stubReceiptClient) Create(_ context.Context, req *financeV1.CreateReceiptRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	s.created = req
	return &emptypb.Empty{}, nil
}

type stubFinanceReportClient struct {
	adminV1.FinanceReportServiceClient
}

func (s *stubFinanceReportClient) ProfitReport(_ context.Context, _ *emptypb.Empty, _ ...grpc.CallOption) (*financeV1.ProfitReportResponse, error) {
	return &financeV1.ProfitReportResponse{}, nil
}
func (s *stubFinanceReportClient) GetFinanceSummary(_ context.Context, _ *emptypb.Empty, _ ...grpc.CallOption) (*financeV1.FinanceSummaryResponse, error) {
	return &financeV1.FinanceSummaryResponse{}, nil
}
func (s *stubFinanceReportClient) GetSalesRanking(_ context.Context, _ *financeV1.GetSalesRankingRequest, _ ...grpc.CallOption) (*financeV1.SalesRankingResponse, error) {
	return &financeV1.SalesRankingResponse{}, nil
}
func (s *stubFinanceReportClient) GetPartnerStatement(_ context.Context, _ *financeV1.GetPartnerStatementRequest, _ ...grpc.CallOption) (*financeV1.PartnerStatementResponse, error) {
	return &financeV1.PartnerStatementResponse{}, nil
}

func TestReceivableReceiptAndReportServices(t *testing.T) {
	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 33})

	rc := &stubReceivableClient{}
	rs := &ReceivableService{receivableServiceClient: rc}
	_, err := rs.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = rs.Get(ctx, &financeV1.GetReceivableRequest{})
	require.NoError(t, err)
	_, err = rs.AgingReport(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	_, err = rs.Create(ctx, nil)
	assert.Error(t, err)
	_, err = rs.Create(ctx, &financeV1.CreateReceivableRequest{Data: &financeV1.Receivable{Id: trans.Ptr(int64(9))}})
	require.NoError(t, err)
	assert.Nil(t, rc.created.Data.Id)
	assert.Equal(t, int64(33), rc.created.Data.GetCreatedBy())
	_, err = rs.Delete(ctx, &financeV1.DeleteReceivableRequest{})
	require.NoError(t, err)
	_, err = rs.Cancel(ctx, &financeV1.CancelReceivableRequest{})
	require.NoError(t, err)

	rcc := &stubReceiptClient{}
	rcs := &ReceiptService{receiptServiceClient: rcc}
	_, err = rcs.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = rcs.Get(ctx, &financeV1.GetReceiptRequest{})
	require.NoError(t, err)
	_, err = rcs.Create(ctx, nil)
	assert.Error(t, err)
	_, err = rcs.Create(ctx, &financeV1.CreateReceiptRequest{Data: &financeV1.Receipt{Id: trans.Ptr(int64(8))}})
	require.NoError(t, err)
	assert.Nil(t, rcc.created.Data.Id)
	assert.Equal(t, int64(33), rcc.created.Data.GetCreatedBy())

	frs := &FinanceReportService{financeReportServiceClient: &stubFinanceReportClient{}}
	_, err = frs.ProfitReport(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	_, err = frs.GetFinanceSummary(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	_, err = frs.GetSalesRanking(ctx, &financeV1.GetSalesRankingRequest{})
	require.NoError(t, err)
	_, err = frs.GetPartnerStatement(ctx, &financeV1.GetPartnerStatementRequest{})
	require.NoError(t, err)
}
