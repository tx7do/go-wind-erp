package service

import (
	"context"
	"testing"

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

type stubRoleServiceClient struct {
	permissionV1.RoleServiceClient
	existing *permissionV1.Role
	created  *permissionV1.CreateRoleRequest
	updated  *permissionV1.UpdateRoleRequest
	deleted  *permissionV1.DeleteRoleRequest
}

func (s *stubRoleServiceClient) Get(_ context.Context, _ *permissionV1.GetRoleRequest, _ ...grpc.CallOption) (*permissionV1.Role, error) {
	return s.existing, nil
}

func (s *stubRoleServiceClient) Create(_ context.Context, req *permissionV1.CreateRoleRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	s.created = req
	return &emptypb.Empty{}, nil
}

func (s *stubRoleServiceClient) Update(_ context.Context, req *permissionV1.UpdateRoleRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	s.updated = req
	return &emptypb.Empty{}, nil
}

func (s *stubRoleServiceClient) Delete(_ context.Context, req *permissionV1.DeleteRoleRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	s.deleted = req
	return &emptypb.Empty{}, nil
}

func TestRoleService_CreateForcesTenantTypeForTenantUser(t *testing.T) {
	client := &stubRoleServiceClient{}
	svc := &RoleService{roleServiceClient: client}

	_, err := svc.Create(context.Background(), nil)
	assert.Error(t, err)

	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 11, TenantId: trans.Ptr(int64(3))})
	req := &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{
			Name: trans.Ptr("mgr"),
			Type: trans.Ptr(permissionV1.Role_SYSTEM),
		},
	}
	_, err = svc.Create(ctx, req)
	require.NoError(t, err)
	require.NotNil(t, client.created)
	assert.Equal(t, permissionV1.Role_TENANT, client.created.Data.GetType())
	assert.Equal(t, int64(11), client.created.Data.GetCreatedBy())
}

func TestRoleService_UpdateForbidsTenantEditingSystemRole(t *testing.T) {
	client := &stubRoleServiceClient{
		existing: &permissionV1.Role{
			Id:   trans.Ptr(int64(1)),
			Type: trans.Ptr(permissionV1.Role_SYSTEM),
		},
	}
	svc := &RoleService{roleServiceClient: client}

	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 11, TenantId: trans.Ptr(int64(3))})
	_, err := svc.Update(ctx, &permissionV1.UpdateRoleRequest{
		Id:   1,
		Data: &permissionV1.Role{Name: trans.Ptr("hacked")},
	})
	assert.Error(t, err)
	assert.Nil(t, client.updated)
}

func TestRoleService_UpdateStripsProtectedFields(t *testing.T) {
	client := &stubRoleServiceClient{
		existing: &permissionV1.Role{
			Id:          trans.Ptr(int64(2)),
			Type:        trans.Ptr(permissionV1.Role_TENANT),
			IsProtected: trans.Ptr(true),
		},
	}
	svc := &RoleService{roleServiceClient: client}
	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 1, TenantId: trans.Ptr(int64(0))})

	t.Run("with update mask", func(t *testing.T) {
		client.updated = nil
		_, err := svc.Update(ctx, &permissionV1.UpdateRoleRequest{
			Id:         2,
			Data:       &permissionV1.Role{Name: trans.Ptr("ok")},
			UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name", "is_protected", "type", "status", "code"}},
		})
		require.NoError(t, err)
		require.NotNil(t, client.updated)
		assert.ElementsMatch(t, []string{"name", "updated_by"}, client.updated.UpdateMask.Paths)
	})

	t.Run("without update mask", func(t *testing.T) {
		client.updated = nil
		_, err := svc.Update(ctx, &permissionV1.UpdateRoleRequest{
			Id: 2,
			Data: &permissionV1.Role{
				Name:        trans.Ptr("ok"),
				IsProtected: trans.Ptr(false),
				Type:        trans.Ptr(permissionV1.Role_TENANT),
				Code:        trans.Ptr("evil"),
			},
		})
		require.NoError(t, err)
		require.NotNil(t, client.updated)
		assert.Nil(t, client.updated.Data.IsProtected)
		assert.Nil(t, client.updated.Data.Type)
		assert.Nil(t, client.updated.Data.Status)
		assert.Nil(t, client.updated.Data.Code)
	})
}

func TestRoleService_DeleteNilRejected(t *testing.T) {
	client := &stubRoleServiceClient{}
	svc := &RoleService{roleServiceClient: client}
	_, err := svc.Delete(context.Background(), nil)
	assert.Error(t, err)

	_, err = svc.Delete(context.Background(), &permissionV1.DeleteRoleRequest{QueryBy: &permissionV1.DeleteRoleRequest_Id{Id: 5}})
	require.NoError(t, err)
	assert.Equal(t, int64(5), client.deleted.GetId())
}
