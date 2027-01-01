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
	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	"go-wind-erp/pkg/middleware/auth"
)

type stubProfileUserClient struct {
	identityV1.UserServiceClient
	gotGet    *identityV1.GetUserRequest
	gotUpdate *identityV1.UpdateUserRequest
}

func (s *stubProfileUserClient) Get(_ context.Context, req *identityV1.GetUserRequest, _ ...grpc.CallOption) (*identityV1.User, error) {
	s.gotGet = req
	return &identityV1.User{Id: trans.Ptr(req.GetId()), Username: trans.Ptr("alice")}, nil
}
func (s *stubProfileUserClient) Update(_ context.Context, req *identityV1.UpdateUserRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	s.gotUpdate = req
	return &emptypb.Empty{}, nil
}
func (s *stubProfileUserClient) UploadAvatar(_ context.Context, _ *identityV1.UploadAvatarRequest, _ ...grpc.CallOption) (*identityV1.UploadAvatarResponse, error) {
	return &identityV1.UploadAvatarResponse{}, nil
}
func (s *stubProfileUserClient) DeleteAvatar(_ context.Context, _ *emptypb.Empty, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubProfileUserClient) BindContact(_ context.Context, _ *identityV1.BindContactRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubProfileUserClient) VerifyContact(_ context.Context, _ *identityV1.VerifyContactRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type stubProfileCredClient struct {
	authenticationV1.UserCredentialServiceClient
	gotChange *authenticationV1.ChangeCredentialRequest
}

func (s *stubProfileCredClient) ChangeCredential(_ context.Context, req *authenticationV1.ChangeCredentialRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	s.gotChange = req
	return &emptypb.Empty{}, nil
}

func TestUserProfileService(t *testing.T) {
	uc := &stubProfileUserClient{}
	cc := &stubProfileCredClient{}
	svc := &UserProfileService{
		userServiceClient:           uc,
		userCredentialServiceClient: cc,
	}

	_, err := svc.GetUser(context.Background(), &emptypb.Empty{})
	assert.Error(t, err)

	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId:   42,
		Username: trans.Ptr("alice"),
	})

	u, err := svc.GetUser(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	assert.Equal(t, int64(42), u.GetId())
	assert.Equal(t, int64(42), uc.gotGet.GetId())

	_, err = svc.UpdateUser(ctx, &identityV1.UpdateUserRequest{
		Id:   999,
		Data: &identityV1.User{Nickname: trans.Ptr("Alice")},
		UpdateMask: &fieldmaskpb.FieldMask{
			Paths: []string{"nickname", "avatar", "tenant_id", "role_ids", "username", "email"},
		},
	})
	require.NoError(t, err)
	assert.Equal(t, int64(42), uc.gotUpdate.GetId())
	assert.Equal(t, int64(42), uc.gotUpdate.Data.GetId())
	assert.ElementsMatch(t, []string{"nickname", "avatar", "email"}, uc.gotUpdate.UpdateMask.Paths)

	_, err = svc.ChangePassword(ctx, &identityV1.ChangePasswordRequest{
		OldPassword: "old",
		NewPassword: "new",
	})
	require.NoError(t, err)
	assert.Equal(t, "alice", cc.gotChange.GetIdentifier())
	assert.Equal(t, "old", cc.gotChange.GetOldCredential())
	assert.Equal(t, "new", cc.gotChange.GetNewCredential())

	_, err = svc.UploadAvatar(ctx, &identityV1.UploadAvatarRequest{})
	require.NoError(t, err)
	_, err = svc.DeleteAvatar(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	_, err = svc.BindContact(ctx, &identityV1.BindContactRequest{})
	require.NoError(t, err)
	_, err = svc.VerifyContact(ctx, &identityV1.VerifyContactRequest{})
	require.NoError(t, err)
}
