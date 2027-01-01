package service

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
	"go-wind-erp/pkg/middleware/auth"
)

type stubApiClient struct {
	permissionV1.ApiServiceClient
	created *permissionV1.CreateApiRequest
	updated *permissionV1.UpdateApiRequest
	deleted *permissionV1.DeleteApiRequest
	synced  *permissionV1.SyncApisRequest
}

func (s *stubApiClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*permissionV1.ListApiResponse, error) {
	return &permissionV1.ListApiResponse{}, nil
}
func (s *stubApiClient) Get(_ context.Context, _ *permissionV1.GetApiRequest, _ ...grpc.CallOption) (*permissionV1.Api, error) {
	return &permissionV1.Api{}, nil
}
func (s *stubApiClient) Create(_ context.Context, req *permissionV1.CreateApiRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	s.created = req
	return &emptypb.Empty{}, nil
}
func (s *stubApiClient) Update(_ context.Context, req *permissionV1.UpdateApiRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	s.updated = req
	return &emptypb.Empty{}, nil
}
func (s *stubApiClient) Delete(_ context.Context, req *permissionV1.DeleteApiRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	s.deleted = req
	return &emptypb.Empty{}, nil
}
func (s *stubApiClient) SyncApis(_ context.Context, req *permissionV1.SyncApisRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	s.synced = req
	return &emptypb.Empty{}, nil
}

type fakeRouteWalker struct {
	routes []khttp.RouteInfo
}

func (w fakeRouteWalker) WalkRoute(fn khttp.WalkRouteFunc) error {
	for _, r := range w.routes {
		if err := fn(r); err != nil {
			return err
		}
	}
	return nil
}

func TestApiService(t *testing.T) {
	ac := &stubApiClient{}
	svc := &ApiService{
		log:              log.NewHelper(log.DefaultLogger),
		apiServiceClient: ac,
	}

	platformCtx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 1, TenantId: trans.Ptr(int64(0)), IsPlatformAdmin: trans.Ptr(true)})
	tenantCtx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 2, TenantId: trans.Ptr(int64(3))})

	_, err := svc.List(platformCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = svc.Get(platformCtx, &permissionV1.GetApiRequest{})
	require.NoError(t, err)
	_, err = svc.Create(platformCtx, nil)
	assert.Error(t, err)
	_, err = svc.Update(platformCtx, nil)
	assert.Error(t, err)

	// Tenant operator forbidden
	_, err = svc.Create(tenantCtx, &permissionV1.CreateApiRequest{Data: &permissionV1.Api{}})
	assert.Error(t, err)
	_, err = svc.Update(tenantCtx, &permissionV1.UpdateApiRequest{Id: 1, Data: &permissionV1.Api{}})
	assert.Error(t, err)
	_, err = svc.Delete(tenantCtx, &permissionV1.DeleteApiRequest{})
	assert.Error(t, err)
	_, err = svc.SyncApis(tenantCtx, &emptypb.Empty{})
	assert.Error(t, err)

	// Platform admin CRUD
	_, err = svc.Create(platformCtx, &permissionV1.CreateApiRequest{Data: &permissionV1.Api{Path: trans.Ptr("/a")}})
	require.NoError(t, err)
	assert.Equal(t, int64(1), ac.created.Data.GetCreatedBy())

	_, err = svc.Update(platformCtx, &permissionV1.UpdateApiRequest{Id: 5, Data: &permissionV1.Api{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"path"}}})
	require.NoError(t, err)
	assert.Equal(t, int64(5), ac.updated.Data.GetId())
	assert.Contains(t, ac.updated.UpdateMask.Paths, "updated_by")

	_, err = svc.Delete(platformCtx, &permissionV1.DeleteApiRequest{QueryBy: &permissionV1.DeleteApiRequest_Id{Id: 5}})
	require.NoError(t, err)
	assert.Equal(t, int64(5), ac.deleted.GetId())

	// WalkRoute nil error, then populated
	_, err = svc.GetWalkRouteData(platformCtx, &emptypb.Empty{})
	assert.Error(t, err)
	assert.Error(t, svc.syncWithWalkRoute(platformCtx))

	svc.RegisterRouteWalker(fakeRouteWalker{routes: []khttp.RouteInfo{
		{Method: "POST", Path: "/b"},
		{Method: "GET", Path: "/a"},
	}})
	resp, err := svc.GetWalkRouteData(platformCtx, &emptypb.Empty{})
	require.NoError(t, err)
	assert.Equal(t, int64(2), resp.Total)

	require.NoError(t, svc.syncWithWalkRoute(platformCtx))
	require.NotNil(t, ac.synced)
	assert.Len(t, ac.synced.Apis, 2)
	assert.Equal(t, "/a", ac.synced.Apis[0].GetPath())
}
