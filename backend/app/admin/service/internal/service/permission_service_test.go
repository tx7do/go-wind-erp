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

	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
	"go-wind-erp/pkg/middleware/auth"
)

type stubPermListRoleClient struct {
	permissionV1.RoleServiceClient
	ids []int64
}

func (s *stubPermListRoleClient) ListPermissionIds(_ context.Context, _ *permissionV1.ListPermissionIdsRequest, _ ...grpc.CallOption) (*permissionV1.ListPermissionIdsResponse, error) {
	return &permissionV1.ListPermissionIdsResponse{PermissionIds: s.ids}, nil
}

type stubPermListClient struct {
	permissionV1.PermissionServiceClient
	gotReq *paginationV1.PagingRequest
}

func (s *stubPermListClient) List(_ context.Context, req *paginationV1.PagingRequest, _ ...grpc.CallOption) (*permissionV1.ListPermissionResponse, error) {
	s.gotReq = req
	return &permissionV1.ListPermissionResponse{Total: 1}, nil
}

func TestPermissionService_ListTenantScoping(t *testing.T) {
	t.Run("tenant with zero permissions returns empty immediately", func(t *testing.T) {
		pc := &stubPermListClient{}
		svc := &PermissionService{
			log:                     log.NewHelper(log.DefaultLogger),
			roleServiceClient:       &stubPermListRoleClient{ids: nil},
			permissionServiceClient: pc,
		}
		ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 2, TenantId: trans.Ptr(int64(5))})
		resp, err := svc.List(ctx, &paginationV1.PagingRequest{})
		require.NoError(t, err)
		assert.Equal(t, int64(0), resp.Total)
		assert.Nil(t, pc.gotReq)
	})

	t.Run("tenant with permissions injects id IN filter", func(t *testing.T) {
		pc := &stubPermListClient{}
		svc := &PermissionService{
			log:                     log.NewHelper(log.DefaultLogger),
			roleServiceClient:       &stubPermListRoleClient{ids: []int64{10, 20}},
			permissionServiceClient: pc,
		}
		ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 2, TenantId: trans.Ptr(int64(5))})
		resp, err := svc.List(ctx, &paginationV1.PagingRequest{})
		require.NoError(t, err)
		assert.Equal(t, int64(1), resp.Total)
		require.NotNil(t, pc.gotReq.GetFilterExpr())
		require.Len(t, pc.gotReq.GetFilterExpr().Conditions, 1)
		assert.Equal(t, "id", pc.gotReq.GetFilterExpr().Conditions[0].Field)
		assert.Equal(t, []string{"10", "20"}, pc.gotReq.GetFilterExpr().Conditions[0].Values)
	})
}
