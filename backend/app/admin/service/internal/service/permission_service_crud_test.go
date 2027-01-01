package service

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
	"go-wind-erp/pkg/middleware/auth"
)

type stubPermCRUDClient struct {
	permissionV1.PermissionServiceClient
	getItem *permissionV1.Permission
}

func (s *stubPermCRUDClient) Get(_ context.Context, _ *permissionV1.GetPermissionRequest, _ ...grpc.CallOption) (*permissionV1.Permission, error) {
	return s.getItem, nil
}
func (s *stubPermCRUDClient) Create(_ context.Context, _ *permissionV1.CreatePermissionRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubPermCRUDClient) Update(_ context.Context, _ *permissionV1.UpdatePermissionRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubPermCRUDClient) Delete(_ context.Context, _ *permissionV1.DeletePermissionRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func TestPermissionService_CRUDAndGuards(t *testing.T) {
	pc := &stubPermCRUDClient{getItem: &permissionV1.Permission{Id: trans.Ptr(int64(10))}}
	svc := &PermissionService{
		log:                     log.NewHelper(log.DefaultLogger),
		roleServiceClient:       &stubPermListRoleClient{ids: []int64{10}},
		permissionServiceClient: pc,
	}

	platformCtx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 1, TenantId: trans.Ptr(int64(0)), IsPlatformAdmin: trans.Ptr(true)})
	tenantCtx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 2, TenantId: trans.Ptr(int64(5))})

	// Get allowed vs forbidden for tenant
	p, err := svc.Get(tenantCtx, &permissionV1.GetPermissionRequest{})
	require.NoError(t, err)
	assert.Equal(t, int64(10), p.GetId())

	pc.getItem = &permissionV1.Permission{Id: trans.Ptr(int64(99))}
	_, err = svc.Get(tenantCtx, &permissionV1.GetPermissionRequest{})
	assert.Error(t, err)

	// Nil rejected
	_, err = svc.Create(platformCtx, nil)
	assert.Error(t, err)
	_, err = svc.Update(platformCtx, nil)
	assert.Error(t, err)

	// Tenant operator forbidden
	_, err = svc.Create(tenantCtx, &permissionV1.CreatePermissionRequest{Data: &permissionV1.Permission{Code: trans.Ptr("biz:ok:view")}})
	assert.Error(t, err)
	_, err = svc.Update(tenantCtx, &permissionV1.UpdatePermissionRequest{Id: 1, Data: &permissionV1.Permission{Code: trans.Ptr("biz:ok:view")}})
	assert.Error(t, err)
	_, err = svc.Delete(tenantCtx, &permissionV1.DeletePermissionRequest{})
	assert.Error(t, err)
	_, err = svc.SyncPermissions(tenantCtx, &emptypb.Empty{})
	assert.Error(t, err)

	// Reserved sys: code rejected even for platform admin
	_, err = svc.Create(platformCtx, &permissionV1.CreatePermissionRequest{Data: &permissionV1.Permission{Code: trans.Ptr("sys:access_backend")}})
	assert.Error(t, err)
	_, err = svc.Update(platformCtx, &permissionV1.UpdatePermissionRequest{Id: 1, Data: &permissionV1.Permission{Code: trans.Ptr("sys:platform_admin")}})
	assert.Error(t, err)

	// Valid platform CRUD
	_, err = svc.Create(platformCtx, &permissionV1.CreatePermissionRequest{Data: &permissionV1.Permission{Code: trans.Ptr("biz:order:view")}})
	require.NoError(t, err)
	_, err = svc.Update(platformCtx, &permissionV1.UpdatePermissionRequest{
		Id:         1,
		Data:       &permissionV1.Permission{Code: trans.Ptr("biz:order:edit")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"code"}},
	})
	require.NoError(t, err)
	_, err = svc.Delete(platformCtx, &permissionV1.DeletePermissionRequest{})
	require.NoError(t, err)
}
