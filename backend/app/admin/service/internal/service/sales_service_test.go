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
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
	salesV1 "go-wind-erp/api/gen/go/sales/service/v1"
	"go-wind-erp/pkg/middleware/auth"
)

type stubCustomerClient struct {
	salesV1.CustomerServiceClient
	created *salesV1.CreateCustomerRequest
	updated *salesV1.UpdateCustomerRequest
}

func (s *stubCustomerClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*salesV1.ListCustomerResponse, error) {
	return &salesV1.ListCustomerResponse{}, nil
}
func (s *stubCustomerClient) Get(_ context.Context, _ *salesV1.GetCustomerRequest, _ ...grpc.CallOption) (*salesV1.Customer, error) {
	return &salesV1.Customer{}, nil
}
func (s *stubCustomerClient) Create(_ context.Context, req *salesV1.CreateCustomerRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	s.created = req
	return &emptypb.Empty{}, nil
}
func (s *stubCustomerClient) Update(_ context.Context, req *salesV1.UpdateCustomerRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	s.updated = req
	return &emptypb.Empty{}, nil
}
func (s *stubCustomerClient) Delete(_ context.Context, _ *salesV1.DeleteCustomerRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type stubSalesOrderClient struct {
	salesV1.SalesOrderServiceClient
	created *salesV1.CreateSalesOrderRequest
	updated *salesV1.UpdateSalesOrderRequest
}

func (s *stubSalesOrderClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*salesV1.ListSalesOrderResponse, error) {
	return &salesV1.ListSalesOrderResponse{}, nil
}
func (s *stubSalesOrderClient) Get(_ context.Context, _ *salesV1.GetSalesOrderRequest, _ ...grpc.CallOption) (*salesV1.SalesOrder, error) {
	return &salesV1.SalesOrder{}, nil
}
func (s *stubSalesOrderClient) Create(_ context.Context, req *salesV1.CreateSalesOrderRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	s.created = req
	return &emptypb.Empty{}, nil
}
func (s *stubSalesOrderClient) Update(_ context.Context, req *salesV1.UpdateSalesOrderRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	s.updated = req
	return &emptypb.Empty{}, nil
}
func (s *stubSalesOrderClient) Delete(_ context.Context, _ *salesV1.DeleteSalesOrderRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubSalesOrderClient) Submit(_ context.Context, _ *salesV1.SubmitSalesOrderRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func TestCustomerAndSalesOrderServices(t *testing.T) {
	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 15})

	cc := &stubCustomerClient{}
	cs := &CustomerService{customerServiceClient: cc}
	_, err := cs.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = cs.Get(ctx, &salesV1.GetCustomerRequest{})
	require.NoError(t, err)
	_, err = cs.Create(ctx, nil)
	assert.Error(t, err)
	_, err = cs.Update(ctx, nil)
	assert.Error(t, err)
	_, err = cs.Create(ctx, &salesV1.CreateCustomerRequest{Data: &salesV1.Customer{Name: trans.Ptr("Cust")}})
	require.NoError(t, err)
	assert.Equal(t, int64(15), cc.created.Data.GetCreatedBy())
	_, err = cs.Update(ctx, &salesV1.UpdateCustomerRequest{Id: 6, Data: &salesV1.Customer{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}}})
	require.NoError(t, err)
	assert.Equal(t, int64(6), cc.updated.Data.GetId())
	assert.Contains(t, cc.updated.UpdateMask.Paths, "updated_by")
	_, err = cs.Delete(ctx, &salesV1.DeleteCustomerRequest{})
	require.NoError(t, err)

	sc := &stubSalesOrderClient{}
	ss := &SalesOrderService{salesOrderServiceClient: sc}
	_, err = ss.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = ss.Get(ctx, &salesV1.GetSalesOrderRequest{})
	require.NoError(t, err)
	_, err = ss.Create(ctx, nil)
	assert.Error(t, err)
	_, err = ss.Update(ctx, nil)
	assert.Error(t, err)
	_, err = ss.Create(ctx, &salesV1.CreateSalesOrderRequest{Data: &salesV1.SalesOrder{Id: trans.Ptr(int64(88))}})
	require.NoError(t, err)
	assert.Nil(t, sc.created.Data.Id)
	assert.Equal(t, int64(15), sc.created.Data.GetCreatedBy())
	_, err = ss.Update(ctx, &salesV1.UpdateSalesOrderRequest{Id: 7, Data: &salesV1.SalesOrder{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"note"}}})
	require.NoError(t, err)
	assert.Equal(t, int64(7), sc.updated.Data.GetId())
	assert.Contains(t, sc.updated.UpdateMask.Paths, "updated_by")
	_, err = ss.Delete(ctx, &salesV1.DeleteSalesOrderRequest{})
	require.NoError(t, err)
	_, err = ss.Submit(ctx, &salesV1.SubmitSalesOrderRequest{})
	require.NoError(t, err)
}
