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

	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
	financeV1 "go-wind-erp/api/gen/go/finance/service/v1"
	"go-wind-erp/pkg/middleware/auth"
)

type stubPayableClient struct {
	financeV1.PayableServiceClient
	created *financeV1.CreatePayableRequest
}

func (s *stubPayableClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*financeV1.ListPayableResponse, error) {
	return &financeV1.ListPayableResponse{}, nil
}
func (s *stubPayableClient) Get(_ context.Context, _ *financeV1.GetPayableRequest, _ ...grpc.CallOption) (*financeV1.Payable, error) {
	return &financeV1.Payable{}, nil
}
func (s *stubPayableClient) AgingReport(_ context.Context, _ *emptypb.Empty, _ ...grpc.CallOption) (*financeV1.AgingReportResponse, error) {
	return &financeV1.AgingReportResponse{}, nil
}
func (s *stubPayableClient) Create(_ context.Context, req *financeV1.CreatePayableRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	s.created = req
	return &emptypb.Empty{}, nil
}
func (s *stubPayableClient) Delete(_ context.Context, _ *financeV1.DeletePayableRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubPayableClient) Cancel(_ context.Context, _ *financeV1.CancelPayableRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type stubPaymentClient struct {
	financeV1.PaymentServiceClient
	created *financeV1.CreatePaymentRequest
}

func (s *stubPaymentClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*financeV1.ListPaymentResponse, error) {
	return &financeV1.ListPaymentResponse{}, nil
}
func (s *stubPaymentClient) Get(_ context.Context, _ *financeV1.GetPaymentRequest, _ ...grpc.CallOption) (*financeV1.Payment, error) {
	return &financeV1.Payment{}, nil
}
func (s *stubPaymentClient) Create(_ context.Context, req *financeV1.CreatePaymentRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	s.created = req
	return &emptypb.Empty{}, nil
}

func TestFinanceAdminServices(t *testing.T) {
	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 21})

	pc := &stubPayableClient{}
	ps := &PayableService{payableServiceClient: pc}
	_, err := ps.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = ps.Get(ctx, &financeV1.GetPayableRequest{})
	require.NoError(t, err)
	_, err = ps.AgingReport(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	_, err = ps.Create(ctx, nil)
	assert.Error(t, err)
	_, err = ps.Create(ctx, &financeV1.CreatePayableRequest{Data: &financeV1.Payable{Id: trans.Ptr(int64(77))}})
	require.NoError(t, err)
	assert.Nil(t, pc.created.Data.Id)
	assert.Equal(t, int64(21), pc.created.Data.GetCreatedBy())
	_, err = ps.Delete(ctx, &financeV1.DeletePayableRequest{})
	require.NoError(t, err)
	_, err = ps.Cancel(ctx, &financeV1.CancelPayableRequest{})
	require.NoError(t, err)

	pmc := &stubPaymentClient{}
	pms := &PaymentService{paymentServiceClient: pmc}
	_, err = pms.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = pms.Get(ctx, &financeV1.GetPaymentRequest{})
	require.NoError(t, err)
	_, err = pms.Create(ctx, nil)
	assert.Error(t, err)
	_, err = pms.Create(ctx, &financeV1.CreatePaymentRequest{Data: &financeV1.Payment{Id: trans.Ptr(int64(55))}})
	require.NoError(t, err)
	assert.Nil(t, pmc.created.Data.Id)
	assert.Equal(t, int64(21), pmc.created.Data.GetCreatedBy())
}
