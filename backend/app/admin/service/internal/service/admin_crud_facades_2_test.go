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

	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
	dictV1 "go-wind-erp/api/gen/go/dict/service/v1"
	inventoryV1 "go-wind-erp/api/gen/go/inventory/service/v1"
	productV1 "go-wind-erp/api/gen/go/product/service/v1"
	"go-wind-erp/pkg/middleware/auth"
)

type stubWarehouseClient struct{ inventoryV1.WarehouseServiceClient }

func (s *stubWarehouseClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*inventoryV1.ListWarehouseResponse, error) {
	return &inventoryV1.ListWarehouseResponse{}, nil
}
func (s *stubWarehouseClient) Get(_ context.Context, _ *inventoryV1.GetWarehouseRequest, _ ...grpc.CallOption) (*inventoryV1.Warehouse, error) {
	return &inventoryV1.Warehouse{}, nil
}
func (s *stubWarehouseClient) Create(_ context.Context, _ *inventoryV1.CreateWarehouseRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubWarehouseClient) Update(_ context.Context, _ *inventoryV1.UpdateWarehouseRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubWarehouseClient) Delete(_ context.Context, _ *inventoryV1.DeleteWarehouseRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type stubLocationClient struct{ inventoryV1.LocationServiceClient }

func (s *stubLocationClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*inventoryV1.ListLocationResponse, error) {
	return &inventoryV1.ListLocationResponse{}, nil
}
func (s *stubLocationClient) Get(_ context.Context, _ *inventoryV1.GetLocationRequest, _ ...grpc.CallOption) (*inventoryV1.StockLocation, error) {
	return &inventoryV1.StockLocation{}, nil
}
func (s *stubLocationClient) Create(_ context.Context, _ *inventoryV1.CreateLocationRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubLocationClient) Update(_ context.Context, _ *inventoryV1.UpdateLocationRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubLocationClient) Delete(_ context.Context, _ *inventoryV1.DeleteLocationRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type stubProductClient struct{ productV1.ProductServiceClient }

func (s *stubProductClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*productV1.ListProductResponse, error) {
	return &productV1.ListProductResponse{}, nil
}
func (s *stubProductClient) Get(_ context.Context, _ *productV1.GetProductRequest, _ ...grpc.CallOption) (*productV1.Product, error) {
	return &productV1.Product{}, nil
}
func (s *stubProductClient) Create(_ context.Context, _ *productV1.CreateProductRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubProductClient) Update(_ context.Context, _ *productV1.UpdateProductRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubProductClient) Delete(_ context.Context, _ *productV1.DeleteProductRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type stubLanguageClient struct{ dictV1.LanguageServiceClient }

func (s *stubLanguageClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*dictV1.ListLanguageResponse, error) {
	return &dictV1.ListLanguageResponse{}, nil
}
func (s *stubLanguageClient) Get(_ context.Context, _ *dictV1.GetLanguageRequest, _ ...grpc.CallOption) (*dictV1.Language, error) {
	return &dictV1.Language{}, nil
}
func (s *stubLanguageClient) Create(_ context.Context, _ *dictV1.CreateLanguageRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubLanguageClient) Update(_ context.Context, _ *dictV1.UpdateLanguageRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubLanguageClient) Delete(_ context.Context, _ *dictV1.DeleteLanguageRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type stubLoginPolicyClient struct{ authenticationV1.LoginPolicyServiceClient }

func (s *stubLoginPolicyClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*authenticationV1.ListLoginPolicyResponse, error) {
	return &authenticationV1.ListLoginPolicyResponse{}, nil
}
func (s *stubLoginPolicyClient) Get(_ context.Context, _ *authenticationV1.GetLoginPolicyRequest, _ ...grpc.CallOption) (*authenticationV1.LoginPolicy, error) {
	return &authenticationV1.LoginPolicy{}, nil
}
func (s *stubLoginPolicyClient) Create(_ context.Context, _ *authenticationV1.CreateLoginPolicyRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubLoginPolicyClient) Update(_ context.Context, _ *authenticationV1.UpdateLoginPolicyRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubLoginPolicyClient) Delete(_ context.Context, _ *authenticationV1.DeleteLoginPolicyRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func TestWarehouseLocationProductLanguageLoginPolicyServices(t *testing.T) {
	platformCtx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 1, TenantId: trans.Ptr(int64(0)), IsPlatformAdmin: trans.Ptr(true)})
	tenantCtx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 2, TenantId: trans.Ptr(int64(5))})
	mask := &fieldmaskpb.FieldMask{Paths: []string{"name"}}

	ws := &WarehouseService{warehouseServiceClient: &stubWarehouseClient{}}
	_, err := ws.List(platformCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = ws.Get(platformCtx, &inventoryV1.GetWarehouseRequest{})
	require.NoError(t, err)
	_, err = ws.Create(platformCtx, nil)
	assert.Error(t, err)
	_, err = ws.Update(platformCtx, nil)
	assert.Error(t, err)
	_, err = ws.Create(platformCtx, &inventoryV1.CreateWarehouseRequest{Data: &inventoryV1.Warehouse{}})
	require.NoError(t, err)
	_, err = ws.Update(platformCtx, &inventoryV1.UpdateWarehouseRequest{Id: 1, Data: &inventoryV1.Warehouse{}, UpdateMask: mask})
	require.NoError(t, err)
	_, err = ws.Delete(platformCtx, &inventoryV1.DeleteWarehouseRequest{})
	require.NoError(t, err)

	ls := &LocationService{locationServiceClient: &stubLocationClient{}}
	_, err = ls.List(platformCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = ls.Get(platformCtx, &inventoryV1.GetLocationRequest{})
	require.NoError(t, err)
	_, err = ls.Create(platformCtx, nil)
	assert.Error(t, err)
	_, err = ls.Update(platformCtx, nil)
	assert.Error(t, err)
	_, err = ls.Create(platformCtx, &inventoryV1.CreateLocationRequest{Data: &inventoryV1.StockLocation{}})
	require.NoError(t, err)
	_, err = ls.Update(platformCtx, &inventoryV1.UpdateLocationRequest{Id: 1, Data: &inventoryV1.StockLocation{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}}})
	require.NoError(t, err)
	_, err = ls.Delete(platformCtx, &inventoryV1.DeleteLocationRequest{})
	require.NoError(t, err)

	prs := &ProductService{productServiceClient: &stubProductClient{}}
	_, err = prs.List(platformCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = prs.Get(platformCtx, &productV1.GetProductRequest{})
	require.NoError(t, err)
	_, err = prs.Create(platformCtx, nil)
	assert.Error(t, err)
	_, err = prs.Update(platformCtx, nil)
	assert.Error(t, err)
	_, err = prs.Create(platformCtx, &productV1.CreateProductRequest{Data: &productV1.Product{}})
	require.NoError(t, err)
	_, err = prs.Update(platformCtx, &productV1.UpdateProductRequest{Id: 1, Data: &productV1.Product{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}}})
	require.NoError(t, err)
	_, err = prs.Delete(platformCtx, &productV1.DeleteProductRequest{})
	require.NoError(t, err)

	lgs := &LanguageService{log: log.NewHelper(log.DefaultLogger), languageServiceClient: &stubLanguageClient{}}
	_, err = lgs.List(platformCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = lgs.Get(platformCtx, &dictV1.GetLanguageRequest{})
	require.NoError(t, err)
	_, err = lgs.Create(platformCtx, nil)
	assert.Error(t, err)
	_, err = lgs.Update(platformCtx, nil)
	assert.Error(t, err)
	_, err = lgs.Create(tenantCtx, &dictV1.CreateLanguageRequest{Data: &dictV1.Language{}})
	assert.Error(t, err)
	_, err = lgs.Update(tenantCtx, &dictV1.UpdateLanguageRequest{Data: &dictV1.Language{}})
	assert.Error(t, err)
	_, err = lgs.Delete(tenantCtx, &dictV1.DeleteLanguageRequest{})
	assert.Error(t, err)
	_, err = lgs.Create(platformCtx, &dictV1.CreateLanguageRequest{Data: &dictV1.Language{}})
	require.NoError(t, err)
	_, err = lgs.Update(platformCtx, &dictV1.UpdateLanguageRequest{Id: 1, Data: &dictV1.Language{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}}})
	require.NoError(t, err)
	_, err = lgs.Delete(platformCtx, &dictV1.DeleteLanguageRequest{})
	require.NoError(t, err)

	lps := &LoginPolicyService{log: log.NewHelper(log.DefaultLogger), loginPolicyServiceClient: &stubLoginPolicyClient{}}
	_, err = lps.List(platformCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = lps.Get(platformCtx, &authenticationV1.GetLoginPolicyRequest{})
	require.NoError(t, err)
	_, err = lps.Create(platformCtx, nil)
	assert.Error(t, err)
	_, err = lps.Update(platformCtx, nil)
	assert.Error(t, err)
	_, err = lps.Delete(platformCtx, nil)
	assert.Error(t, err)
	_, err = lps.Create(tenantCtx, &authenticationV1.CreateLoginPolicyRequest{Data: &authenticationV1.LoginPolicy{}})
	assert.Error(t, err)
	_, err = lps.Update(tenantCtx, &authenticationV1.UpdateLoginPolicyRequest{Data: &authenticationV1.LoginPolicy{}})
	assert.Error(t, err)
	_, err = lps.Delete(tenantCtx, &authenticationV1.DeleteLoginPolicyRequest{})
	assert.Error(t, err)
	_, err = lps.Create(platformCtx, &authenticationV1.CreateLoginPolicyRequest{Data: &authenticationV1.LoginPolicy{}})
	require.NoError(t, err)
	_, err = lps.Update(platformCtx, &authenticationV1.UpdateLoginPolicyRequest{Id: 1, Data: &authenticationV1.LoginPolicy{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}}})
	require.NoError(t, err)
	_, err = lps.Delete(platformCtx, &authenticationV1.DeleteLoginPolicyRequest{})
	require.NoError(t, err)
}
