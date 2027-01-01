package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"

	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	internalMessageV1 "go-wind-erp/api/gen/go/internal_message/service/v1"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestCoreRepos_Batch26_IMR_UserCred_User(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))

	// 1. InternalMessageRecipientRepo
	imrRepo := NewInternalMessageRecipientRepo(bctx, ec)
	_, err := imrRepo.Create(tCtx, &internalMessageV1.InternalMessageRecipient{
		TenantId:        trans.Ptr(int64(1)),
		MessageId:       trans.Ptr(int64(701)),
		RecipientUserId: trans.Ptr(int64(1)),
		Status:          trans.Ptr(internalMessageV1.InternalMessageRecipient_SENT),
	})
	require.NoError(t, err)

	cnt, err := imrRepo.Count(tCtx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, cnt)
	imrList, err := imrRepo.List(tCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.Len(t, imrList.GetItems(), 1)
	imrID := imrList.GetItems()[0].GetId()
	ok, err := imrRepo.IsExist(tCtx, imrID)
	require.NoError(t, err)
	assert.True(t, ok)
	_, err = imrRepo.Get(tCtx, &internalMessageV1.GetInternalMessageRecipientRequest{
		QueryBy: &internalMessageV1.GetInternalMessageRecipientRequest_Id{Id: imrID},
	})
	require.NoError(t, err)
	require.NoError(t, imrRepo.Update(tCtx, &internalMessageV1.UpdateInternalMessageRecipientRequest{
		Id:   imrID,
		Data: &internalMessageV1.InternalMessageRecipient{Status: trans.Ptr(internalMessageV1.InternalMessageRecipient_RECEIVED)},
	}))
	require.NoError(t, imrRepo.MarkNotificationAsRead(tCtx, &internalMessageV1.MarkNotificationAsReadRequest{
		UserId:       1,
		RecipientIds: []int64{imrID},
	}))
	require.NoError(t, imrRepo.MarkNotificationsStatus(tCtx, &internalMessageV1.MarkNotificationsStatusRequest{
		UserId:       1,
		RecipientIds: []int64{imrID},
		NewStatus:    internalMessageV1.InternalMessageRecipient_READ,
	}))
	require.NoError(t, imrRepo.RevokeMessage(tCtx, &internalMessageV1.RevokeMessageRequest{
		UserId:    1,
		MessageId: 701,
	}))
	require.NoError(t, imrRepo.DeleteNotificationFromInbox(tCtx, &internalMessageV1.DeleteNotificationFromInboxRequest{
		UserId:       1,
		RecipientIds: []int64{imrID},
	}))
	_ = imrRepo.Delete(tCtx, 999999)

	// 2. UserCredentialRepo
	pc := NewPasswordCrypto()
	ucRepo := NewUserCredentialRepo(bctx, ec, pc)

	require.NoError(t, ucRepo.Create(tCtx, &authenticationV1.CreateUserCredentialRequest{
		Data: &authenticationV1.UserCredential{
			UserId:         trans.Ptr(int64(42)),
			TenantId:       trans.Ptr(int64(1)),
			IdentityType:   trans.Ptr(authenticationV1.UserCredential_USERNAME),
			Identifier:     trans.Ptr("alice26"),
			CredentialType: trans.Ptr(authenticationV1.UserCredential_PASSWORD_HASH),
			Credential:     trans.Ptr("Secret#123"),
			Status:         trans.Ptr(authenticationV1.UserCredential_ENABLED),
		},
	}))
	uCnt, err := ucRepo.Count(tCtx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, uCnt)
	ucList, err := ucRepo.List(tCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.Len(t, ucList.GetItems(), 1)
	ucID := ucList.GetItems()[0].GetId()
	ok, err = ucRepo.IsExist(tCtx, ucID)
	require.NoError(t, err)
	assert.True(t, ok)

	_, err = ucRepo.Get(tCtx, &authenticationV1.GetUserCredentialRequest{QueryBy: &authenticationV1.GetUserCredentialRequest_Id{Id: ucID}})
	require.NoError(t, err)
	_, err = ucRepo.GetByIdentifier(tCtx, &authenticationV1.GetUserCredentialByIdentifierRequest{
		IdentityType: authenticationV1.UserCredential_USERNAME,
		Identifier:   "alice26",
	})
	require.NoError(t, err)

	vr, err := ucRepo.VerifyCredential(tCtx, &authenticationV1.VerifyCredentialRequest{
		IdentityType: authenticationV1.UserCredential_USERNAME,
		Identifier:   "alice26",
		Credential:   "Secret#123",
	})
	_ = vr
	_ = err

	require.NoError(t, ucRepo.ChangeCredential(tCtx, &authenticationV1.ChangeCredentialRequest{
		IdentityType:  authenticationV1.UserCredential_USERNAME,
		Identifier:    "alice26",
		OldCredential: "Secret#123",
		NewCredential: "NewSecret#456",
	}))
	require.NoError(t, ucRepo.ResetCredential(tCtx, &authenticationV1.ResetCredentialRequest{
		IdentityType:  authenticationV1.UserCredential_USERNAME,
		Identifier:    "alice26",
		NewCredential: "Reset#789",
	}))
	require.NoError(t, ucRepo.DeleteByIdentifier(tCtx, authenticationV1.UserCredential_USERNAME, "alice26"))
	_ = ucRepo.DeleteByUserId(tCtx, 42)

	// 3. UserRepo extra paths
	userRepo := NewUserRepo(bctx, ec,
		NewUserRoleRepo(bctx, ec),
		NewUserOrgUnitRepo(bctx, ec),
		NewUserPositionRepo(bctx, ec),
		NewMembershipRepo(bctx, ec, NewMembershipRoleRepo(bctx, ec), NewMembershipPositionRepo(bctx, ec), NewMembershipOrgUnitRepo(bctx, ec)),
	)
	u, err := userRepo.Create(tCtx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{
			Username: trans.Ptr("alice26"),
			Nickname: trans.Ptr("Alice 26"),
			Email:    trans.Ptr("alice26@example.com"),
			Status:   trans.Ptr(identityV1.User_NORMAL),
		},
	})
	require.NoError(t, err)
	_, err = userRepo.Count(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	_, err = userRepo.List(tCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	_, err = userRepo.Get(tCtx, &identityV1.GetUserRequest{QueryBy: &identityV1.GetUserRequest_Id{Id: u.GetId()}})
	require.NoError(t, err)
	_, err = userRepo.Get(tCtx, &identityV1.GetUserRequest{QueryBy: &identityV1.GetUserRequest_Username{Username: "alice26"}})
	require.NoError(t, err)
	ex, err := userRepo.UserExists(tCtx, &identityV1.UserExistsRequest{
		QueryBy: &identityV1.UserExistsRequest_Username{Username: "alice26"},
	})
	require.NoError(t, err)
	assert.True(t, ex.GetExist())
	require.NoError(t, userRepo.Update(tCtx, &identityV1.UpdateUserRequest{
		Id:   u.GetId(),
		Data: &identityV1.User{Nickname: trans.Ptr("Alice 26 Updated")},
	}))
}
