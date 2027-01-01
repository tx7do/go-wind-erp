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
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
	"go-wind-erp/pkg/middleware/auth"
)

type stubPermGroupClient struct {
	permissionV1.PermissionGroupServiceClient
	created *permissionV1.CreatePermissionGroupRequest
	updated *permissionV1.UpdatePermissionGroupRequest
	deleted *permissionV1.DeletePermissionGroupRequest
}

func (s *stubPermGroupClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*permissionV1.ListPermissionGroupResponse, error) {
	return &permissionV1.ListPermissionGroupResponse{}, nil
}
func (s *stubPermGroupClient) Get(_ context.Context, _ *permissionV1.GetPermissionGroupRequest, _ ...grpc.CallOption) (*permissionV1.PermissionGroup, error) {
	return &permissionV1.PermissionGroup{}, nil
}
func (s *stubPermGroupClient) Create(_ context.Context, req *permissionV1.CreatePermissionGroupRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	s.created = req
	return &emptypb.Empty{}, nil
}
func (s *stubPermGroupClient) Update(_ context.Context, req *permissionV1.UpdatePermissionGroupRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	s.updated = req
	return &emptypb.Empty{}, nil
}
func (s *stubPermGroupClient) Delete(_ context.Context, req *permissionV1.DeletePermissionGroupRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	s.deleted = req
	return &emptypb.Empty{}, nil
}

type stubPermDeleteClient struct {
	permissionV1.PermissionServiceClient
	deleted *permissionV1.DeletePermissionRequest
}

func (s *stubPermDeleteClient) Delete(_ context.Context, req *permissionV1.DeletePermissionRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	s.deleted = req
	return &emptypb.Empty{}, nil
}

func TestPermissionGroupService(t *testing.T) {
	gc := &stubPermGroupClient{}
	pc := &stubPermDeleteClient{}
	svc := &PermissionGroupService{
		log:                          log.NewHelper(log.DefaultLogger),
		permissionGroupServiceClient: gc,
		permissionServiceClient:      pc,
	}

	platformCtx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 1, TenantId: trans.Ptr(int64(0)), IsPlatformAdmin: trans.Ptr(true)})
	tenantCtx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 2, TenantId: trans.Ptr(int64(9))})

	_, err := svc.List(platformCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = svc.Get(platformCtx, &permissionV1.GetPermissionGroupRequest{})
	require.NoError(t, err)

	// Nil rejected
	_, err = svc.Create(platformCtx, nil)
	assert.Error(t, err)
	_, err = svc.Update(platformCtx, nil)
	assert.Error(t, err)

	// Tenant user forbidden
	_, err = svc.Create(tenantCtx, &permissionV1.CreatePermissionGroupRequest{Data: &permissionV1.PermissionGroup{Name: trans.Ptr("g")}})
	assert.Error(t, err)
	_, err = svc.Update(tenantCtx, &permissionV1.UpdatePermissionGroupRequest{Id: 1, Data: &permissionV1.PermissionGroup{Name: trans.Ptr("g")}})
	assert.Error(t, err)
	_, err = svc.Delete(tenantCtx, &permissionV1.DeletePermissionGroupRequest{QueryBy: &permissionV1.DeletePermissionGroupRequest_Id{Id: 1}})
	assert.Error(t, err)

	// Platform admin allowed
	_, err = svc.Create(platformCtx, &permissionV1.CreatePermissionGroupRequest{Data: &permissionV1.PermissionGroup{Name: trans.Ptr("g")}})
	require.NoError(t, err)
	assert.Equal(t, int64(1), gc.created.Data.GetCreatedBy())

	_, err = svc.Update(platformCtx, &permissionV1.UpdatePermissionGroupRequest{
		Id:         12,
		Data:       &permissionV1.PermissionGroup{Name: trans.Ptr("g2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)
	assert.Equal(t, int64(12), gc.updated.Data.GetId())
	assert.Contains(t, gc.updated.UpdateMask.Paths, "updated_by")

	_, err = svc.Delete(platformCtx, &permissionV1.DeletePermissionGroupRequest{QueryBy: &permissionV1.DeletePermissionGroupRequest_Id{Id: 12}})
	require.NoError(t, err)
	assert.Equal(t, int64(12), gc.deleted.GetId())
	assert.Equal(t, int64(12), pc.deleted.GetGroupId())
}
