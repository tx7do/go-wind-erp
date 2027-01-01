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
	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
	"go-wind-erp/pkg/middleware/auth"
)

type stubMenuCRUDClient struct{ permissionV1.MenuServiceClient }

func (s *stubMenuCRUDClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*permissionV1.ListMenuResponse, error) {
	return &permissionV1.ListMenuResponse{}, nil
}
func (s *stubMenuCRUDClient) Get(_ context.Context, _ *permissionV1.GetMenuRequest, _ ...grpc.CallOption) (*permissionV1.Menu, error) {
	return &permissionV1.Menu{}, nil
}
func (s *stubMenuCRUDClient) Create(_ context.Context, _ *permissionV1.CreateMenuRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubMenuCRUDClient) Update(_ context.Context, _ *permissionV1.UpdateMenuRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubMenuCRUDClient) Delete(_ context.Context, _ *permissionV1.DeleteMenuRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type stubOrgUnitClient struct{ identityV1.OrgUnitServiceClient }

func (s *stubOrgUnitClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*identityV1.ListOrgUnitResponse, error) {
	return &identityV1.ListOrgUnitResponse{}, nil
}
func (s *stubOrgUnitClient) Count(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*identityV1.CountOrgUnitResponse, error) {
	return &identityV1.CountOrgUnitResponse{}, nil
}
func (s *stubOrgUnitClient) Get(_ context.Context, _ *identityV1.GetOrgUnitRequest, _ ...grpc.CallOption) (*identityV1.OrgUnit, error) {
	return &identityV1.OrgUnit{}, nil
}
func (s *stubOrgUnitClient) Create(_ context.Context, _ *identityV1.CreateOrgUnitRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubOrgUnitClient) Update(_ context.Context, _ *identityV1.UpdateOrgUnitRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubOrgUnitClient) Delete(_ context.Context, _ *identityV1.DeleteOrgUnitRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type stubPositionClient struct{ identityV1.PositionServiceClient }

func (s *stubPositionClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*identityV1.ListPositionResponse, error) {
	return &identityV1.ListPositionResponse{}, nil
}
func (s *stubPositionClient) Count(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*identityV1.CountPositionResponse, error) {
	return &identityV1.CountPositionResponse{}, nil
}
func (s *stubPositionClient) Get(_ context.Context, _ *identityV1.GetPositionRequest, _ ...grpc.CallOption) (*identityV1.Position, error) {
	return &identityV1.Position{}, nil
}
func (s *stubPositionClient) Create(_ context.Context, _ *identityV1.CreatePositionRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubPositionClient) Update(_ context.Context, _ *identityV1.UpdatePositionRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubPositionClient) Delete(_ context.Context, _ *identityV1.DeletePositionRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type stubDictTypeClient struct{ dictV1.DictTypeServiceClient }

func (s *stubDictTypeClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*dictV1.ListDictTypeResponse, error) {
	return &dictV1.ListDictTypeResponse{}, nil
}
func (s *stubDictTypeClient) Get(_ context.Context, _ *dictV1.GetDictTypeRequest, _ ...grpc.CallOption) (*dictV1.DictType, error) {
	return &dictV1.DictType{}, nil
}
func (s *stubDictTypeClient) Create(_ context.Context, _ *dictV1.CreateDictTypeRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubDictTypeClient) Update(_ context.Context, _ *dictV1.UpdateDictTypeRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubDictTypeClient) Delete(_ context.Context, _ *dictV1.DeleteDictTypeRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type stubDictEntryClient struct{ dictV1.DictEntryServiceClient }

func (s *stubDictEntryClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*dictV1.ListDictEntryResponse, error) {
	return &dictV1.ListDictEntryResponse{}, nil
}
func (s *stubDictEntryClient) Create(_ context.Context, _ *dictV1.CreateDictEntryRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubDictEntryClient) Update(_ context.Context, _ *dictV1.UpdateDictEntryRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubDictEntryClient) Delete(_ context.Context, _ *dictV1.DeleteDictEntryRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubDictEntryClient) ListByTypeCode(_ context.Context, _ *dictV1.ListDictEntryByTypeCodeRequest, _ ...grpc.CallOption) (*dictV1.ListDictEntryByTypeCodeResponse, error) {
	return &dictV1.ListDictEntryByTypeCodeResponse{}, nil
}

func TestMenuOrgPositionAndDictServices(t *testing.T) {
	platformCtx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 1, TenantId: trans.Ptr(int64(0)), IsPlatformAdmin: trans.Ptr(true)})
	tenantCtx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 2, TenantId: trans.Ptr(int64(5))})
	mask := &fieldmaskpb.FieldMask{Paths: []string{"name"}}

	ms := &MenuService{log: log.NewHelper(log.DefaultLogger), menuServiceClient: &stubMenuCRUDClient{}}
	_, err := ms.List(platformCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = ms.Get(platformCtx, &permissionV1.GetMenuRequest{})
	require.NoError(t, err)
	_, err = ms.Create(platformCtx, nil)
	assert.Error(t, err)
	_, err = ms.Update(platformCtx, nil)
	assert.Error(t, err)
	_, err = ms.Create(tenantCtx, &permissionV1.CreateMenuRequest{Data: &permissionV1.Menu{}})
	assert.Error(t, err)
	_, err = ms.Update(tenantCtx, &permissionV1.UpdateMenuRequest{Data: &permissionV1.Menu{}})
	assert.Error(t, err)
	_, err = ms.Delete(tenantCtx, &permissionV1.DeleteMenuRequest{})
	assert.Error(t, err)
	_, err = ms.Create(platformCtx, &permissionV1.CreateMenuRequest{Data: &permissionV1.Menu{}})
	require.NoError(t, err)
	_, err = ms.Update(platformCtx, &permissionV1.UpdateMenuRequest{Id: 1, Data: &permissionV1.Menu{}, UpdateMask: mask})
	require.NoError(t, err)
	_, err = ms.Delete(platformCtx, &permissionV1.DeleteMenuRequest{})
	require.NoError(t, err)

	os := &OrgUnitService{orgUnitServiceClient: &stubOrgUnitClient{}}
	_, err = os.List(platformCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = os.Count(platformCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = os.Get(platformCtx, &identityV1.GetOrgUnitRequest{})
	require.NoError(t, err)
	_, err = os.Create(platformCtx, nil)
	assert.Error(t, err)
	_, err = os.Update(platformCtx, nil)
	assert.Error(t, err)
	_, err = os.Create(platformCtx, &identityV1.CreateOrgUnitRequest{Data: &identityV1.OrgUnit{}})
	require.NoError(t, err)
	_, err = os.Update(platformCtx, &identityV1.UpdateOrgUnitRequest{Id: 1, Data: &identityV1.OrgUnit{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}}})
	require.NoError(t, err)
	_, err = os.Delete(platformCtx, &identityV1.DeleteOrgUnitRequest{})
	require.NoError(t, err)

	ps := &PositionService{positionServiceClient: &stubPositionClient{}}
	_, err = ps.List(platformCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = ps.Count(platformCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = ps.Get(platformCtx, &identityV1.GetPositionRequest{})
	require.NoError(t, err)
	_, err = ps.Create(platformCtx, nil)
	assert.Error(t, err)
	_, err = ps.Update(platformCtx, nil)
	assert.Error(t, err)
	_, err = ps.Create(platformCtx, &identityV1.CreatePositionRequest{Data: &identityV1.Position{}})
	require.NoError(t, err)
	_, err = ps.Update(platformCtx, &identityV1.UpdatePositionRequest{Id: 1, Data: &identityV1.Position{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}}})
	require.NoError(t, err)
	_, err = ps.Delete(platformCtx, &identityV1.DeletePositionRequest{})
	require.NoError(t, err)

	dts := &DictTypeService{dictTypeServiceClient: &stubDictTypeClient{}}
	_, err = dts.List(platformCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = dts.Get(platformCtx, &dictV1.GetDictTypeRequest{})
	require.NoError(t, err)
	_, err = dts.Create(platformCtx, nil)
	assert.Error(t, err)
	_, err = dts.Update(platformCtx, nil)
	assert.Error(t, err)
	_, err = dts.Create(platformCtx, &dictV1.CreateDictTypeRequest{Data: &dictV1.DictType{}})
	require.NoError(t, err)
	_, err = dts.Update(platformCtx, &dictV1.UpdateDictTypeRequest{Id: 1, Data: &dictV1.DictType{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}}})
	require.NoError(t, err)
	_, err = dts.Delete(platformCtx, &dictV1.DeleteDictTypeRequest{})
	require.NoError(t, err)

	des := &DictEntryService{dictEntryServiceClient: &stubDictEntryClient{}}
	_, err = des.List(platformCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = des.ListByTypeCode(platformCtx, &dictV1.ListDictEntryByTypeCodeRequest{})
	require.NoError(t, err)
	_, err = des.Create(platformCtx, nil)
	assert.Error(t, err)
	_, err = des.Update(platformCtx, nil)
	assert.Error(t, err)
	_, err = des.Create(platformCtx, &dictV1.CreateDictEntryRequest{Data: &dictV1.DictEntry{}})
	require.NoError(t, err)
	_, err = des.Update(platformCtx, &dictV1.UpdateDictEntryRequest{Id: 1, Data: &dictV1.DictEntry{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}}})
	require.NoError(t, err)
	_, err = des.Delete(platformCtx, &dictV1.DeleteDictEntryRequest{})
	require.NoError(t, err)
}
