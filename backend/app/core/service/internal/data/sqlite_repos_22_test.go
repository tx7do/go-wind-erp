package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"

	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestCoreRepos_Batch22_UserRepoFull(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))

	userRoleRepo := NewUserRoleRepo(bctx, ec)
	userOrgRepo := NewUserOrgUnitRepo(bctx, ec)
	userPosRepo := NewUserPositionRepo(bctx, ec)
	mrRepo := NewMembershipRoleRepo(bctx, ec)
	mpRepo := NewMembershipPositionRepo(bctx, ec)
	moRepo := NewMembershipOrgUnitRepo(bctx, ec)
	memberRepo := NewMembershipRepo(bctx, ec, mrRepo, mpRepo, moRepo)
	uRepo := NewUserRepo(bctx, ec, userRoleRepo, userOrgRepo, userPosRepo, memberRepo)

	u, err := uRepo.Create(tCtx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{
			Username: trans.Ptr("u22"),
			Nickname: trans.Ptr("User 22"),
			Email:    trans.Ptr("u22@example.com"),
			Status:   trans.Ptr(identityV1.User_NORMAL),
		},
	})
	require.NoError(t, err)
	uid := u.GetId()

	cnt, err := uRepo.CountByTenant(tCtx, 1)
	require.NoError(t, err)
	assert.Equal(t, 1, cnt)

	require.NoError(t, uRepo.AssignUserRole(tCtx, &permissionV1.UserRole{UserId: trans.Ptr(uid), RoleId: trans.Ptr(int64(11))}))
	require.NoError(t, uRepo.AssignUserRoles(tCtx, uid, []*permissionV1.UserRole{{UserId: trans.Ptr(uid), RoleId: trans.Ptr(int64(12))}}))
	require.NoError(t, uRepo.AssignUserOrgUnit(tCtx, &identityV1.UserOrgUnit{UserId: trans.Ptr(uid), OrgUnitId: trans.Ptr(int64(21))}))
	require.NoError(t, uRepo.AssignUserOrgUnits(tCtx, uid, []*identityV1.UserOrgUnit{{UserId: trans.Ptr(uid), OrgUnitId: trans.Ptr(int64(22))}}))
	require.NoError(t, uRepo.AssignUserPosition(tCtx, &identityV1.UserPosition{UserId: trans.Ptr(uid), PositionId: trans.Ptr(int64(31))}))
	require.NoError(t, uRepo.AssignUserPositions(tCtx, uid, []*identityV1.UserPosition{{UserId: trans.Ptr(uid), PositionId: trans.Ptr(int64(32))}}))

	users, err := uRepo.ListUsersByIds(tCtx, []int64{uid})
	require.NoError(t, err)
	assert.Len(t, users, 1)

	rIDs, err := uRepo.ListRoleIDsByUserID(tCtx, uid)
	require.NoError(t, err)
	assert.NotEmpty(t, rIDs)

	pIDs, err := uRepo.ListPositionIDsByUserID(tCtx, uid)
	require.NoError(t, err)
	assert.NotEmpty(t, pIDs)

	oIDs, err := uRepo.ListOrgUnitIDsByUserID(tCtx, uid)
	require.NoError(t, err)
	assert.NotEmpty(t, oIDs)

	rr, pp, oo, err := uRepo.ListUserRelationIDs(tCtx, uid)
	require.NoError(t, err)
	assert.NotEmpty(t, rr)
	assert.NotEmpty(t, pp)
	assert.NotEmpty(t, oo)

	_, err = uRepo.ListUserIDsByOrgUnitIDs(tCtx, []int64{22}, true)
	require.NoError(t, err)
	_, err = uRepo.ListUserIDsByPositionIDs(tCtx, []int64{32}, true)
	require.NoError(t, err)
	_, err = uRepo.ListUserIDsByRoleIDs(tCtx, []int64{12}, true)
	require.NoError(t, err)

	require.NoError(t, uRepo.Delete(tCtx, &identityV1.DeleteUserRequest{
		QueryBy: &identityV1.DeleteUserRequest_Id{Id: uid},
	}))
}
