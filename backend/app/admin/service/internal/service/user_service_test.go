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
	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
	"go-wind-erp/pkg/middleware/auth"
)

type stubUserServiceClient struct {
	identityV1.UserServiceClient
	user    *identityV1.User
	created *identityV1.CreateUserRequest
	updated *identityV1.UpdateUserRequest
}

func (s *stubUserServiceClient) Get(_ context.Context, _ *identityV1.GetUserRequest, _ ...grpc.CallOption) (*identityV1.User, error) {
	return s.user, nil
}

func (s *stubUserServiceClient) Create(_ context.Context, req *identityV1.CreateUserRequest, _ ...grpc.CallOption) (*identityV1.User, error) {
	s.created = req
	return req.GetData(), nil
}

func (s *stubUserServiceClient) Update(_ context.Context, req *identityV1.UpdateUserRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	s.updated = req
	return &emptypb.Empty{}, nil
}

type stubUserRoleListClient struct {
	permissionV1.RoleServiceClient
	items []*permissionV1.Role
}

func (s *stubUserRoleListClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*permissionV1.ListRoleResponse, error) {
	return &permissionV1.ListRoleResponse{Items: s.items}, nil
}

func (s *stubUserRoleListClient) AssignRolesToUser(_ context.Context, _ *permissionV1.AssignRolesToUserRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type stubCredClient struct {
	authenticationV1.UserCredentialServiceClient
	resetReq *authenticationV1.ResetCredentialRequest
}

func (s *stubCredClient) ResetCredential(_ context.Context, req *authenticationV1.ResetCredentialRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	s.resetReq = req
	return &emptypb.Empty{}, nil
}

func TestUserService_CreateValidationAndRoleCheck(t *testing.T) {
	userClient := &stubUserServiceClient{user: &identityV1.User{Id: trans.Ptr(int64(1)), Username: trans.Ptr("admin")}}
	roleClient := &stubUserRoleListClient{items: []*permissionV1.Role{{Id: trans.Ptr(int64(10))}}}
	svc := &UserService{
		log:               log.NewHelper(log.DefaultLogger),
		userServiceClient: userClient,
		roleServiceClient: roleClient,
	}

	_, err := svc.Create(context.Background(), nil)
	assert.Error(t, err)

	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 1, TenantId: trans.Ptr(int64(5))})

	// Missing role_ids
	_, err = svc.Create(ctx, &identityV1.CreateUserRequest{Data: &identityV1.User{Username: trans.Ptr("u1")}})
	assert.Error(t, err)

	// Valid create forces tenant_id and clears singular role_id
	_, err = svc.Create(ctx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{
			Username: trans.Ptr("u1"),
			RoleId:   trans.Ptr(int64(10)),
			TenantId: trans.Ptr(int64(99)),
		},
	})
	require.NoError(t, err)
	require.NotNil(t, userClient.created)
	assert.Equal(t, int64(5), userClient.created.Data.GetTenantId())
	assert.Nil(t, userClient.created.Data.RoleId)
	assert.Equal(t, []int64{10}, userClient.created.Data.RoleIds)
}

func TestUserService_UpdateStripsSensitiveMaskAndResetsPasswordByCurrentUsername(t *testing.T) {
	userClient := &stubUserServiceClient{user: &identityV1.User{Id: trans.Ptr(int64(2)), Username: trans.Ptr("real-name")}}
	roleClient := &stubUserRoleListClient{items: []*permissionV1.Role{{Id: trans.Ptr(int64(10))}}}
	credClient := &stubCredClient{}
	svc := &UserService{
		log:                         log.NewHelper(log.DefaultLogger),
		userServiceClient:           userClient,
		roleServiceClient:           roleClient,
		userCredentialServiceClient: credClient,
	}

	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 1, TenantId: trans.Ptr(int64(5))})
	_, err := svc.Update(ctx, &identityV1.UpdateUserRequest{
		Id:       2,
		Password: trans.Ptr("new-secret"),
		Data: &identityV1.User{
			Username: trans.Ptr("spoofed-name"),
			Nickname: trans.Ptr("Nick"),
			RoleIds:  []int64{10},
		},
		UpdateMask: &fieldmaskpb.FieldMask{
			Paths: []string{"nickname", "tenant_id", "username", "password", "created_by"},
		},
	})
	require.NoError(t, err)
	require.NotNil(t, credClient.resetReq)
	assert.Equal(t, "real-name", credClient.resetReq.GetIdentifier())
	assert.Equal(t, "new-secret", credClient.resetReq.GetNewCredential())
	assert.ElementsMatch(t, []string{"nickname", "updated_by"}, userClient.updated.UpdateMask.Paths)
	assert.Equal(t, int64(5), userClient.updated.Data.GetTenantId())
}
