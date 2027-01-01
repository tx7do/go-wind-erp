package data

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/password"
	"github.com/tx7do/go-utils/trans"

	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestCoreRepos_MembershipAndUserCredential(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))

	// 1. MembershipRepo
	mrRepo := NewMembershipRoleRepo(bctx, ec)
	moRepo := NewMembershipOrgUnitRepo(bctx, ec)
	mpRepo := NewMembershipPositionRepo(bctx, ec)
	mRepo := NewMembershipRepo(bctx, ec, mrRepo, mpRepo, moRepo)

	endAt := time.Now().Add(24 * time.Hour)
	err := mRepo.AssignTenantMembershipWith(tCtx, &identityV1.Membership{
		UserId:      trans.Ptr(int64(101)),
		TenantId:    trans.Ptr(int64(1)),
		RoleIds:     []int64{10, 11},
		OrgUnitIds:  []int64{20},
		PositionIds: []int64{30},
		IsPrimary:   trans.Ptr(true),
		Status:      identityV1.Membership_ACTIVE.Enum(),
	})
	require.NoError(t, err)

	mid, err := mRepo.GetMembershipID(tCtx, 101)
	require.NoError(t, err)
	assert.Greater(t, mid, int64(0))

	midByUID, err := mRepo.GetMembershipIDByUserID(tCtx, 101)
	require.NoError(t, err)
	assert.Equal(t, mid, midByUID)

	m, err := mRepo.GetMembershipByUserTenant(tCtx, 101)
	require.NoError(t, err)
	assert.Equal(t, int64(101), m.GetUserId())

	active, err := mRepo.GetUserActiveMemberships(tCtx, 101)
	require.NoError(t, err)
	assert.NotEmpty(t, active)

	rIDs, err := mRepo.ListMembershipRoleIDs(tCtx, 101)
	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{10, 11}, rIDs)

	rIDsByM, err := mRepo.GetRoleIDsByMembership(tCtx, mid)
	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{10, 11}, rIDsByM)

	ouIDs, err := mRepo.ListMembershipOrgUnitIDs(tCtx, 101)
	require.NoError(t, err)
	assert.Equal(t, []int64{20}, ouIDs)

	pIDs, err := mRepo.ListMembershipPositionIDs(tCtx, 101)
	require.NoError(t, err)
	assert.Equal(t, []int64{30}, pIDs)

	relR, relP, relO, err := mRepo.ListMembershipRelationIDs(tCtx, 101)
	require.NoError(t, err)
	assert.NotEmpty(t, relR)
	assert.NotEmpty(t, relP)
	assert.NotEmpty(t, relO)

	require.NoError(t, mRepo.SetUserRoleID(tCtx, 101, 12))
	require.NoError(t, mRepo.SetUserOrgUnitID(tCtx, 101, 21))
	require.NoError(t, mRepo.SetUserPositionID(tCtx, 101, 31))
	require.NoError(t, mRepo.SetUserEndAt(tCtx, 101, &endAt))
	require.NoError(t, mRepo.SetUserStatus(tCtx, 101, identityV1.Membership_ACTIVE.Enum()))

	_, err = mRepo.ListUserIDs(tCtx, mid, true)
	require.NoError(t, err)
	_, err = mRepo.ListUserIDsByMembershipIDs(tCtx, []int64{mid}, true)
	require.NoError(t, err)
	_, err = mRepo.ListUserIDsByOrgUnitID(tCtx, 21, true)
	require.NoError(t, err)
	_, err = mRepo.ListUserIDsByOrgUnitIDs(tCtx, []int64{21}, true)
	require.NoError(t, err)
	_, err = mRepo.ListUserIDsByPositionID(tCtx, 31, true)
	require.NoError(t, err)
	_, err = mRepo.ListUserIDsByPositionIDs(tCtx, []int64{31}, true)
	require.NoError(t, err)
	_, err = mRepo.ListUserIDsByRoleID(tCtx, 12, true)
	require.NoError(t, err)
	_, err = mRepo.ListUserIDsByRoleIDs(tCtx, []int64{12}, true)
	require.NoError(t, err)

	tx, err := ec.Client().Tx(tCtx)
	require.NoError(t, err)
	require.NoError(t, mRepo.CleanRelationsByUserID(tCtx, tx, 101))
	require.NoError(t, tx.Commit())

	// 2. UserCredentialRepo
	pwCrypto, err := password.CreateCrypto("bcrypt")
	require.NoError(t, err)
	credRepo := NewUserCredentialRepo(bctx, ec, pwCrypto)
	require.NoError(t, credRepo.Create(tCtx, &authenticationV1.CreateUserCredentialRequest{
		Data: &authenticationV1.UserCredential{
			UserId:         trans.Ptr(int64(101)),
			TenantId:       trans.Ptr(int64(1)),
			IdentityType:   authenticationV1.UserCredential_USERNAME.Enum(),
			Identifier:     trans.Ptr("cred-user-10"),
			CredentialType: authenticationV1.UserCredential_PASSWORD_HASH.Enum(),
			Credential:     trans.Ptr("old-pass-10"),
			IsPrimary:      trans.Ptr(true),
			Status:         authenticationV1.UserCredential_ENABLED.Enum(),
		},
	}))
	cl, err := credRepo.List(tCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.Len(t, cl.GetItems(), 1)
	credID := cl.GetItems()[0].GetId()
	ok, err := credRepo.IsExist(tCtx, credID)
	require.NoError(t, err)
	assert.True(t, ok)
	_, err = credRepo.Count(tCtx, nil)
	require.NoError(t, err)
	_, err = credRepo.Get(tCtx, &authenticationV1.GetUserCredentialRequest{QueryBy: &authenticationV1.GetUserCredentialRequest_Id{Id: credID}})
	require.NoError(t, err)
	_, err = credRepo.GetByIdentifier(tCtx, &authenticationV1.GetUserCredentialByIdentifierRequest{
		IdentityType: authenticationV1.UserCredential_USERNAME,
		Identifier:   "cred-user-10",
	})
	require.NoError(t, err)

	uid, err := credRepo.FindUserCredential(tCtx, 1, authenticationV1.UserCredential_USERNAME, "cred-user-10", "old-pass-10", false)
	require.NoError(t, err)
	assert.Equal(t, int64(101), uid)

	_, err = credRepo.FindUserCredential(tCtx, 1, authenticationV1.UserCredential_USERNAME, "cred-user-10", "wrong-pass", false)
	assert.Error(t, err)

	_, err = credRepo.VerifyCredential(tCtx, &authenticationV1.VerifyCredentialRequest{
		IdentityType: authenticationV1.UserCredential_USERNAME,
		Identifier:   "cred-user-10",
		Credential:   "old-pass-10",
	})
	assert.Error(t, err) // tenant 0 lookup does not match tenant 1 credential

	require.NoError(t, credRepo.ChangeCredential(tCtx, &authenticationV1.ChangeCredentialRequest{
		IdentityType:  authenticationV1.UserCredential_USERNAME,
		Identifier:    "cred-user-10",
		OldCredential: "old-pass-10",
		NewCredential: "new-pass-10",
	}))
	require.NoError(t, credRepo.ResetCredential(tCtx, &authenticationV1.ResetCredentialRequest{
		IdentityType:  authenticationV1.UserCredential_USERNAME,
		Identifier:    "cred-user-10",
		NewCredential: "reset-pass-10",
	}))
	require.NoError(t, credRepo.Update(tCtx, &authenticationV1.UpdateUserCredentialRequest{
		Id: credID,
		Data: &authenticationV1.UserCredential{
			Status: authenticationV1.UserCredential_ENABLED.Enum(),
		},
	}))
	require.NoError(t, credRepo.Delete(tCtx, credID))

	// Create second credential and delete by identifier & user ID
	require.NoError(t, credRepo.Create(tCtx, &authenticationV1.CreateUserCredentialRequest{
		Data: &authenticationV1.UserCredential{
			UserId:         trans.Ptr(int64(102)),
			TenantId:       trans.Ptr(int64(1)),
			IdentityType:   authenticationV1.UserCredential_USERNAME.Enum(),
			Identifier:     trans.Ptr("cred-user-102"),
			CredentialType: authenticationV1.UserCredential_PASSWORD_HASH.Enum(),
			Credential:     trans.Ptr("pass-102"),
			IsPrimary:      trans.Ptr(true),
			Status:         authenticationV1.UserCredential_ENABLED.Enum(),
		},
	}))
	require.NoError(t, credRepo.DeleteByIdentifier(tCtx, authenticationV1.UserCredential_USERNAME, "cred-user-102"))
	assert.Error(t, credRepo.DeleteByUserId(tCtx, 102))
}
