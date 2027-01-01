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
	procurementV1 "go-wind-erp/api/gen/go/procurement/service/v1"
	"go-wind-erp/pkg/middleware/auth"
)

type stubSupplierClient struct {
	procurementV1.SupplierServiceClient
	created *procurementV1.CreateSupplierRequest
	updated *procurementV1.UpdateSupplierRequest
}

func (s *stubSupplierClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*procurementV1.ListSupplierResponse, error) {
	return &procurementV1.ListSupplierResponse{}, nil
}
func (s *stubSupplierClient) Get(_ context.Context, _ *procurementV1.GetSupplierRequest, _ ...grpc.CallOption) (*procurementV1.Supplier, error) {
	return &procurementV1.Supplier{}, nil
}
func (s *stubSupplierClient) Create(_ context.Context, req *procurementV1.CreateSupplierRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	s.created = req
	return &emptypb.Empty{}, nil
}
func (s *stubSupplierClient) Update(_ context.Context, req *procurementV1.UpdateSupplierRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	s.updated = req
	return &emptypb.Empty{}, nil
}
func (s *stubSupplierClient) Delete(_ context.Context, _ *procurementV1.DeleteSupplierRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type stubPurchaseOrderClient struct {
	procurementV1.PurchaseOrderServiceClient
	created *procurementV1.CreatePurchaseOrderRequest
	updated *procurementV1.UpdatePurchaseOrderRequest
}

func (s *stubPurchaseOrderClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*procurementV1.ListPurchaseOrderResponse, error) {
	return &procurementV1.ListPurchaseOrderResponse{}, nil
}
func (s *stubPurchaseOrderClient) Get(_ context.Context, _ *procurementV1.GetPurchaseOrderRequest, _ ...grpc.CallOption) (*procurementV1.PurchaseOrder, error) {
	return &procurementV1.PurchaseOrder{}, nil
}
func (s *stubPurchaseOrderClient) Create(_ context.Context, req *procurementV1.CreatePurchaseOrderRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	s.created = req
	return &emptypb.Empty{}, nil
}
func (s *stubPurchaseOrderClient) Update(_ context.Context, req *procurementV1.UpdatePurchaseOrderRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	s.updated = req
	return &emptypb.Empty{}, nil
}
func (s *stubPurchaseOrderClient) Delete(_ context.Context, _ *procurementV1.DeletePurchaseOrderRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubPurchaseOrderClient) Submit(_ context.Context, _ *procurementV1.SubmitPurchaseOrderRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func TestSupplierAndPurchaseOrderServices(t *testing.T) {
	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 9})

	sc := &stubSupplierClient{}
	ss := &SupplierService{supplierServiceClient: sc}
	_, err := ss.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = ss.Get(ctx, &procurementV1.GetSupplierRequest{})
	require.NoError(t, err)
	_, err = ss.Create(ctx, nil)
	assert.Error(t, err)
	_, err = ss.Update(ctx, nil)
	assert.Error(t, err)
	_, err = ss.Create(ctx, &procurementV1.CreateSupplierRequest{Data: &procurementV1.Supplier{Name: trans.Ptr("Sup")}})
	require.NoError(t, err)
	assert.Equal(t, int64(9), sc.created.Data.GetCreatedBy())
	_, err = ss.Update(ctx, &procurementV1.UpdateSupplierRequest{Id: 3, Data: &procurementV1.Supplier{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}}})
	require.NoError(t, err)
	assert.Equal(t, int64(3), sc.updated.Data.GetId())
	assert.Contains(t, sc.updated.UpdateMask.Paths, "updated_by")
	_, err = ss.Delete(ctx, &procurementV1.DeleteSupplierRequest{})
	require.NoError(t, err)

	pc := &stubPurchaseOrderClient{}
	ps := &PurchaseOrderService{purchaseOrderServiceClient: pc}
	_, err = ps.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = ps.Get(ctx, &procurementV1.GetPurchaseOrderRequest{})
	require.NoError(t, err)
	_, err = ps.Create(ctx, nil)
	assert.Error(t, err)
	_, err = ps.Update(ctx, nil)
	assert.Error(t, err)
	_, err = ps.Create(ctx, &procurementV1.CreatePurchaseOrderRequest{Data: &procurementV1.PurchaseOrder{Id: trans.Ptr(int64(99))}})
	require.NoError(t, err)
	assert.Nil(t, pc.created.Data.Id)
	assert.Equal(t, int64(9), pc.created.Data.GetCreatedBy())
	_, err = ps.Update(ctx, &procurementV1.UpdatePurchaseOrderRequest{Id: 4, Data: &procurementV1.PurchaseOrder{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"note"}}})
	require.NoError(t, err)
	assert.Equal(t, int64(4), pc.updated.Data.GetId())
	assert.Contains(t, pc.updated.UpdateMask.Paths, "updated_by")
	_, err = ps.Delete(ctx, &procurementV1.DeletePurchaseOrderRequest{})
	require.NoError(t, err)
	_, err = ps.Submit(ctx, &procurementV1.SubmitPurchaseOrderRequest{})
	require.NoError(t, err)
}
