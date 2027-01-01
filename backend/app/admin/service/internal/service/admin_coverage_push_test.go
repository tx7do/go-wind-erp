package service

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-transport/transport/sse"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"

	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	internalMessageV1 "go-wind-erp/api/gen/go/internal_message/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
	storageV1 "go-wind-erp/api/gen/go/storage/service/v1"
	"go-wind-erp/pkg/middleware/auth"
)

type stubUserExtraClient struct {
	stubUserServiceClient
}

func (s *stubUserExtraClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*identityV1.ListUserResponse, error) {
	return &identityV1.ListUserResponse{}, nil
}
func (s *stubUserExtraClient) Count(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*identityV1.CountUserResponse, error) {
	return &identityV1.CountUserResponse{}, nil
}
func (s *stubUserExtraClient) Delete(_ context.Context, _ *identityV1.DeleteUserRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubUserExtraClient) UserExists(_ context.Context, _ *identityV1.UserExistsRequest, _ ...grpc.CallOption) (*identityV1.UserExistsResponse, error) {
	return &identityV1.UserExistsResponse{Exist: true}, nil
}

type stubUserRoleDeleteClient struct {
	stubUserRoleListClient
}

func (s *stubUserRoleDeleteClient) GetUserRoles(_ context.Context, _ *permissionV1.GetUserRolesRequest, _ ...grpc.CallOption) (*permissionV1.GetUserRolesResponse, error) {
	return &permissionV1.GetUserRolesResponse{}, nil
}
func (s *stubUserRoleDeleteClient) UnassignRolesFromUser(_ context.Context, _ *permissionV1.UnassignRolesFromUserRequest, _ ...grpc.CallOption) (*permissionV1.UnassignRolesFromUserResponse, error) {
	return &permissionV1.UnassignRolesFromUserResponse{}, nil
}

type stubFileExtraClient struct{ stubFileServiceClient }

func (s *stubFileExtraClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*storageV1.ListFileResponse, error) {
	return &storageV1.ListFileResponse{}, nil
}
func (s *stubFileExtraClient) Get(_ context.Context, _ *storageV1.GetFileRequest, _ ...grpc.CallOption) (*storageV1.File, error) {
	return &storageV1.File{}, nil
}
func (s *stubFileExtraClient) Delete(_ context.Context, _ *storageV1.DeleteFileRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type stubMsgRecCreateClient struct {
	internalMessageV1.InternalMessageRecipientServiceClient
	count int
}

func (s *stubMsgRecCreateClient) Create(_ context.Context, _ *internalMessageV1.CreateInternalMessageRecipientRequest, _ ...grpc.CallOption) (*internalMessageV1.InternalMessageRecipient, error) {
	s.count++
	return &internalMessageV1.InternalMessageRecipient{Id: trans.Ptr(int64(s.count))}, nil
}

type stubAuthTokensClient struct {
	authenticationV1.AuthenticationServiceClient
}

func (s *stubAuthTokensClient) GetAccessTokens(_ context.Context, _ *authenticationV1.GetAccessTokensRequest, _ ...grpc.CallOption) (*authenticationV1.GetAccessTokensResponse, error) {
	return &authenticationV1.GetAccessTokensResponse{AccessTokens: []string{"s1"}}, nil
}

type stubSSEPublisher struct{ published int }

func (p *stubSSEPublisher) Publish(_ context.Context, _ sse.StreamID, _ *sse.Event) { p.published++ }

type stubRoleReadClient struct{ stubRoleServiceClient }

func (s *stubRoleReadClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*permissionV1.ListRoleResponse, error) {
	return &permissionV1.ListRoleResponse{}, nil
}
func (s *stubRoleReadClient) Count(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*permissionV1.CountRoleResponse, error) {
	return &permissionV1.CountRoleResponse{}, nil
}

func TestAdminCoveragePush(t *testing.T) {
	// UserService extra methods
	uc := &stubUserExtraClient{stubUserServiceClient{user: &identityV1.User{Id: trans.Ptr(int64(2)), Username: trans.Ptr("u2"), TenantId: trans.Ptr(int64(5))}}}
	cc := &stubCredClient{}
	us := &UserService{
		log:                         log.NewHelper(log.DefaultLogger),
		userServiceClient:           uc,
		roleServiceClient:           &stubUserRoleDeleteClient{},
		userCredentialServiceClient: cc,
	}
	tenantCtx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 1, TenantId: trans.Ptr(int64(5))})
	otherTenantCtx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 1, TenantId: trans.Ptr(int64(9))})

	_, err := us.List(tenantCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = us.Count(tenantCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = us.Get(tenantCtx, &identityV1.GetUserRequest{})
	require.NoError(t, err)
	ex, err := us.UserExists(tenantCtx, &identityV1.UserExistsRequest{})
	require.NoError(t, err)
	assert.True(t, ex.GetExist())

	_, err = us.Delete(tenantCtx, nil)
	assert.Error(t, err)
	_, err = us.Delete(tenantCtx, &identityV1.DeleteUserRequest{})
	assert.Error(t, err)
	_, err = us.Delete(tenantCtx, &identityV1.DeleteUserRequest{QueryBy: &identityV1.DeleteUserRequest_Id{Id: 2}})
	require.NoError(t, err)
	_, err = us.Delete(tenantCtx, &identityV1.DeleteUserRequest{QueryBy: &identityV1.DeleteUserRequest_Username{Username: "u2"}})
	require.NoError(t, err)

	// Cross-tenant password reset forbidden
	_, err = us.EditUserPassword(otherTenantCtx, &identityV1.EditUserPasswordRequest{UserId: 2, NewPassword: "pw"})
	assert.Error(t, err)
	_, err = us.EditUserPassword(tenantCtx, &identityV1.EditUserPasswordRequest{UserId: 2, NewPassword: "pw"})
	require.NoError(t, err)
	assert.Equal(t, "u2", cc.resetReq.GetIdentifier())

	// FileService extra methods
	fs := &FileService{fileServiceClient: &stubFileExtraClient{}}
	_, err = fs.List(tenantCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = fs.Get(tenantCtx, &storageV1.GetFileRequest{})
	require.NoError(t, err)
	_, err = fs.Delete(tenantCtx, nil)
	assert.Error(t, err)
	_, err = fs.Delete(tenantCtx, &storageV1.DeleteFileRequest{})
	require.NoError(t, err)

	// RoleService read methods
	rs := &RoleService{roleServiceClient: &stubRoleReadClient{}}
	_, err = rs.List(tenantCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = rs.Count(tenantCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = rs.Get(tenantCtx, &permissionV1.GetRoleRequest{})
	require.NoError(t, err)

	// InternalMessageService SendMessage + SSE publish
	pub := &stubSSEPublisher{}
	recClient := &stubMsgRecCreateClient{}
	ims := &InternalMessageService{
		log:                                   log.NewHelper(log.DefaultLogger),
		internalMessageServiceClient:          &stubMsgClient{},
		internalMessageRecipientServiceClient: recClient,
		authenticationServiceClient:           &stubAuthTokensClient{},
		userServiceClient: &stubMsgUserClient{
			users: map[int64]*identityV1.User{
				10: {Id: trans.Ptr(int64(10)), TenantId: trans.Ptr(int64(1))},
				20: {Id: trans.Ptr(int64(20)), TenantId: trans.Ptr(int64(2))},
			},
		},
	}
	ims.RegisterInternalMessagePublisher(pub)
	ims.HandleSubscribe("stream-token", nil)

	t1Ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 1, TenantId: trans.Ptr(int64(1))})
	_, err = ims.SendMessage(t1Ctx, &internalMessageV1.SendMessageRequest{Title: trans.Ptr("Hi"), TargetAll: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Equal(t, 1, recClient.count)
	assert.Equal(t, 1, pub.published)

	_, err = ims.SendMessage(t1Ctx, &internalMessageV1.SendMessageRequest{Title: trans.Ptr("Direct"), RecipientUserId: trans.Ptr(int64(10))})
	require.NoError(t, err)
	assert.Equal(t, 2, recClient.count)

	_, err = ims.SendMessage(t1Ctx, &internalMessageV1.SendMessageRequest{Title: trans.Ptr("Multi"), TargetUserIds: []int64{10, 20}})
	require.NoError(t, err)
	assert.Equal(t, 3, recClient.count)

	// ApiService SyncApis via OpenAPI
	platformCtx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 1, TenantId: trans.Ptr(int64(0)), IsPlatformAdmin: trans.Ptr(true)})
	ac := &stubApiClient{}
	as := &ApiService{log: log.NewHelper(log.DefaultLogger), apiServiceClient: ac}
	_, err = as.SyncApis(platformCtx, &emptypb.Empty{})
	require.NoError(t, err)
	assert.NotEmpty(t, ac.synced.Apis)
}
