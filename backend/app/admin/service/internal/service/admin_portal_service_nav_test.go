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

	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
	"go-wind-erp/pkg/middleware/auth"
)

type stubPortalRoleClient struct{ permissionV1.RoleServiceClient }

func (s *stubPortalRoleClient) ListPermissionIds(_ context.Context, _ *permissionV1.ListPermissionIdsRequest, _ ...grpc.CallOption) (*permissionV1.ListPermissionIdsResponse, error) {
	return &permissionV1.ListPermissionIdsResponse{PermissionIds: []int64{10}}, nil
}

type stubPortalPermClient struct{ permissionV1.PermissionServiceClient }

func (s *stubPortalPermClient) ListPermissionCodesByIds(_ context.Context, _ *permissionV1.ListPermissionCodesByIdsRequest, _ ...grpc.CallOption) (*permissionV1.ListPermissionCodesByIdsResponse, error) {
	return &permissionV1.ListPermissionCodesByIdsResponse{PermissionCodes: []string{"sys:user:view"}}, nil
}
func (s *stubPortalPermClient) ListPermissionResources(_ context.Context, _ *permissionV1.ListPermissionResourcesRequest, _ ...grpc.CallOption) (*permissionV1.ListPermissionResourcesResponse, error) {
	return &permissionV1.ListPermissionResourcesResponse{
		Resources: map[int32]*permissionV1.PermissionResourceIds{
			int32(permissionV1.ListPermissionResourcesRequest_MENU.Number()): {Ids: []int64{2}},
		},
	}, nil
}

type stubPortalUserClient struct{ identityV1.UserServiceClient }

func (s *stubPortalUserClient) Get(_ context.Context, _ *identityV1.GetUserRequest, _ ...grpc.CallOption) (*identityV1.User, error) {
	return &identityV1.User{Id: trans.Ptr(int64(1)), RoleIds: []int64{1}}, nil
}

func TestAdminPortalService_NavAndPermissionCodes(t *testing.T) {
	svc := &AdminPortalService{
		log:                     log.NewHelper(log.DefaultLogger),
		userServiceClient:       &stubPortalUserClient{},
		roleServiceClient:       &stubPortalRoleClient{},
		permissionServiceClient: &stubPortalPermClient{},
		menuServiceClient: &stubMenuServiceClient{
			items: []*permissionV1.Menu{
				{
					Id:       trans.Ptr(int64(1)),
					ParentId: trans.Ptr(int64(0)),
					Name:     trans.Ptr("Root"),
					Path:     trans.Ptr("/root"),
					Status:   trans.Ptr(permissionV1.Menu_ON),
					Type:     trans.Ptr(permissionV1.Menu_CATALOG),
					Children: []*permissionV1.Menu{
						{Id: trans.Ptr(int64(2)), ParentId: trans.Ptr(int64(1)), Name: trans.Ptr("Child"), Path: trans.Ptr("/child"), Status: trans.Ptr(permissionV1.Menu_ON), Type: trans.Ptr(permissionV1.Menu_MENU)},
						{Id: trans.Ptr(int64(3)), ParentId: trans.Ptr(int64(1)), Name: trans.Ptr("Btn"), Status: trans.Ptr(permissionV1.Menu_ON), Type: trans.Ptr(permissionV1.Menu_BUTTON)},
						{Id: trans.Ptr(int64(4)), ParentId: trans.Ptr(int64(1)), Name: trans.Ptr("Off"), Status: trans.Ptr(permissionV1.Menu_OFF), Type: trans.Ptr(permissionV1.Menu_MENU)},
					},
				},
			},
		},
	}

	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 1})

	codes, err := svc.GetMyPermissionCode(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	assert.Equal(t, []string{"sys:user:view"}, codes.Codes)

	nav, err := svc.GetNavigation(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	require.Len(t, nav.Items, 1)
	assert.Equal(t, "Root", nav.Items[0].GetName())
	require.Len(t, nav.Items[0].Children, 1)
	assert.Equal(t, "Child", nav.Items[0].Children[0].GetName())
}
