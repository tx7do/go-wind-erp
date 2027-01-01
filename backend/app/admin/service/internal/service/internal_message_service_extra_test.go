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

	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	internalMessageV1 "go-wind-erp/api/gen/go/internal_message/service/v1"
	"go-wind-erp/pkg/middleware/auth"
)

type stubMsgUserClient struct {
	identityV1.UserServiceClient
	users map[int64]*identityV1.User
}

func (s *stubMsgUserClient) Get(_ context.Context, req *identityV1.GetUserRequest, _ ...grpc.CallOption) (*identityV1.User, error) {
	return s.users[req.GetId()], nil
}
func (s *stubMsgUserClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*identityV1.ListUserResponse, error) {
	var out []*identityV1.User
	for _, u := range s.users {
		out = append(out, u)
	}
	return &identityV1.ListUserResponse{Items: out}, nil
}

type stubMsgClient struct {
	internalMessageV1.InternalMessageServiceClient
}

func (s *stubMsgClient) ListMessage(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*internalMessageV1.ListInternalMessageResponse, error) {
	return &internalMessageV1.ListInternalMessageResponse{}, nil
}
func (s *stubMsgClient) GetMessage(_ context.Context, _ *internalMessageV1.GetInternalMessageRequest, _ ...grpc.CallOption) (*internalMessageV1.InternalMessage, error) {
	return &internalMessageV1.InternalMessage{}, nil
}
func (s *stubMsgClient) CreateMessage(_ context.Context, req *internalMessageV1.CreateInternalMessageRequest, _ ...grpc.CallOption) (*internalMessageV1.InternalMessage, error) {
	return &internalMessageV1.InternalMessage{Id: trans.Ptr(int64(101)), Title: req.Data.Title, Content: req.Data.Content}, nil
}
func (s *stubMsgClient) UpdateMessage(_ context.Context, _ *internalMessageV1.UpdateInternalMessageRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubMsgClient) DeleteMessage(_ context.Context, _ *internalMessageV1.DeleteInternalMessageRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubMsgClient) RevokeMessage(_ context.Context, _ *internalMessageV1.RevokeMessageRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func TestInternalMessageService_RecipientIsolationAndCRUD(t *testing.T) {
	uc := &stubMsgUserClient{
		users: map[int64]*identityV1.User{
			10: {Id: trans.Ptr(int64(10)), TenantId: trans.Ptr(int64(1))},
			20: {Id: trans.Ptr(int64(20)), TenantId: trans.Ptr(int64(2))},
		},
	}
	svc := &InternalMessageService{
		log:                          log.NewHelper(log.DefaultLogger),
		userServiceClient:            uc,
		internalMessageServiceClient: &stubMsgClient{},
	}

	// Platform sender can reach any existing tenant user
	assert.True(t, svc.isRecipientAllowed(context.Background(), 10, 0))
	assert.True(t, svc.isRecipientAllowed(context.Background(), 20, 0))
	// Tenant 1 sender can only reach tenant 1
	assert.True(t, svc.isRecipientAllowed(context.Background(), 10, 1))
	assert.False(t, svc.isRecipientAllowed(context.Background(), 20, 1))
	// Missing user denied
	assert.False(t, svc.isRecipientAllowed(context.Background(), 999, 0))

	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 1})
	_, err := svc.ListMessage(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = svc.GetMessage(ctx, &internalMessageV1.GetInternalMessageRequest{})
	require.NoError(t, err)
	_, err = svc.CreateMessage(ctx, nil)
	assert.Error(t, err)
	_, err = svc.CreateMessage(ctx, &internalMessageV1.CreateInternalMessageRequest{Data: &internalMessageV1.InternalMessage{}})
	require.NoError(t, err)
	_, err = svc.UpdateMessage(ctx, nil)
	assert.Error(t, err)
	_, err = svc.UpdateMessage(ctx, &internalMessageV1.UpdateInternalMessageRequest{Id: 1, Data: &internalMessageV1.InternalMessage{}})
	require.NoError(t, err)
	_, err = svc.DeleteMessage(ctx, &internalMessageV1.DeleteInternalMessageRequest{})
	require.NoError(t, err)
	_, err = svc.RevokeMessage(ctx, &internalMessageV1.RevokeMessageRequest{})
	require.NoError(t, err)
}
