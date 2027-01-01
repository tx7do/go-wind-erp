package service

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"

	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
	"go-wind-erp/pkg/middleware/auth"
)

type fakeAdminPermClient struct {
	permissionV1.PermissionServiceClient
	synced *permissionV1.SyncPermissionsRequest
}

func (f *fakeAdminPermClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.CountPermissionResponse, error) {
	return &permissionV1.CountPermissionResponse{Count: 100}, nil
}

func (f *fakeAdminPermClient) SyncPermissions(_ context.Context, req *permissionV1.SyncPermissionsRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	f.synced = req
	return &emptypb.Empty{}, nil
}

type fakeAdminMenuClient struct {
	permissionV1.MenuServiceClient
}

func (fakeAdminMenuClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.CountMenuResponse, error) {
	return &permissionV1.CountMenuResponse{Count: 2}, nil
}

func (fakeAdminMenuClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.ListMenuResponse, error) {
	return &permissionV1.ListMenuResponse{
		Items: []*permissionV1.Menu{
			{Id: trans.Ptr(int64(1)), Name: trans.Ptr("System"), Path: trans.Ptr("/system"), Type: trans.Ptr(permissionV1.Menu_CATALOG)},
			{Id: trans.Ptr(int64(2)), ParentId: trans.Ptr(int64(1)), Name: trans.Ptr("Users"), Path: trans.Ptr("users"), Type: trans.Ptr(permissionV1.Menu_MENU)},
		},
	}, nil
}

type fakeAdminApiClient struct {
	permissionV1.ApiServiceClient
}

func (fakeAdminApiClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.CountApiResponse, error) {
	return &permissionV1.CountApiResponse{Count: 10}, nil
}

func TestAdminPermissionService_SyncPermissions(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	pc := &fakeAdminPermClient{}
	svc := NewPermissionService(bctx, pc, nil, nil, fakeAdminApiClient{}, fakeAdminMenuClient{})
	require.NotNil(t, svc)

	// Non-platform admin rejected
	tenantCtx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 2, TenantId: trans.Ptr(int64(1))})
	_, err := svc.SyncPermissions(tenantCtx, &emptypb.Empty{})
	assert.Error(t, err)

	// Platform admin succeeds
	adminCtx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 1, TenantId: trans.Ptr(int64(0)), IsPlatformAdmin: trans.Ptr(true)})
	_, err = svc.SyncPermissions(adminCtx, &emptypb.Empty{})
	require.NoError(t, err)
	require.NotNil(t, pc.synced)
	assert.NotEmpty(t, pc.synced.GetPermissionGroups())
}
