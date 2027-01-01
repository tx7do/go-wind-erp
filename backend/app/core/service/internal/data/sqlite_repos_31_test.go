package data

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"

	approvalV1 "go-wind-erp/api/gen/go/approval/service/v1"
	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestCoreRepos_Batch31_Membership_ApprovalFlow_Request(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))

	// 1. MembershipRepo full lifecycle
	mrRepo := NewMembershipRoleRepo(bctx, ec)
	mpRepo := NewMembershipPositionRepo(bctx, ec)
	moRepo := NewMembershipOrgUnitRepo(bctx, ec)
	mRepo := NewMembershipRepo(bctx, ec, mrRepo, mpRepo, moRepo)

	require.NoError(t, mRepo.AssignTenantMembershipWith(tCtx, &identityV1.Membership{
		UserId:      trans.Ptr(int64(3101)),
		TenantId:    trans.Ptr(int64(1)),
		RoleId:      trans.Ptr(int64(10)),
		PositionId:  trans.Ptr(int64(20)),
		OrgUnitId:   trans.Ptr(int64(30)),
		RoleIds:     []int64{10, 11},
		PositionIds: []int64{20},
		OrgUnitIds:  []int64{30},
		Status:      trans.Ptr(identityV1.Membership_ACTIVE),
	}))
	mid, err := mRepo.GetMembershipID(tCtx, 3101)
	require.NoError(t, err)
	assert.Greater(t, mid, int64(0))

	require.NoError(t, mRepo.SetUserRoleID(tCtx, 3101, 12))
	require.NoError(t, mRepo.SetUserPositionID(tCtx, 3101, 22))
	require.NoError(t, mRepo.SetUserOrgUnitID(tCtx, 3101, 32))
	require.NoError(t, mRepo.SetUserStatus(tCtx, 3101, trans.Ptr(identityV1.Membership_DISABLED)))
	endAt := time.Now().AddDate(0, 1, 0)
	require.NoError(t, mRepo.SetUserEndAt(tCtx, 3101, &endAt))
	require.NoError(t, mRepo.SetUserStatus(tCtx, 3101, trans.Ptr(identityV1.Membership_ACTIVE)))

	_, err = mRepo.GetMembershipByUserTenant(tCtx, 3101)
	require.NoError(t, err)
	_, err = mRepo.GetUserActiveMemberships(tCtx, 3101)
	require.NoError(t, err)
	_, err = mRepo.GetRoleIDsByMembership(tCtx, mid)
	require.NoError(t, err)
	_, err = mRepo.ListMembershipRoleIDs(tCtx, 3101)
	require.NoError(t, err)
	_, err = mRepo.ListMembershipOrgUnitIDs(tCtx, 3101)
	require.NoError(t, err)
	_, err = mRepo.ListMembershipPositionIDs(tCtx, 3101)
	require.NoError(t, err)
	_, _, _, err = mRepo.ListMembershipRelationIDs(tCtx, 3101)
	require.NoError(t, err)

	_, err = mRepo.ListUserIDs(tCtx, mid, true)
	require.NoError(t, err)
	_, err = mRepo.ListUserIDsByMembershipIDs(tCtx, []int64{mid}, true)
	require.NoError(t, err)
	_, err = mRepo.ListUserIDsByOrgUnitID(tCtx, 30, true)
	require.NoError(t, err)
	_, err = mRepo.ListUserIDsByOrgUnitIDs(tCtx, []int64{30}, true)
	require.NoError(t, err)
	_, err = mRepo.ListUserIDsByPositionID(tCtx, 20, true)
	require.NoError(t, err)
	_, err = mRepo.ListUserIDsByPositionIDs(tCtx, []int64{20}, true)
	require.NoError(t, err)
	_, err = mRepo.ListUserIDsByRoleID(tCtx, 10, true)
	require.NoError(t, err)
	_, err = mRepo.ListUserIDsByRoleIDs(tCtx, []int64{10}, true)
	require.NoError(t, err)

	tx, err := ec.Client().Tx(tCtx)
	require.NoError(t, err)
	require.NoError(t, mRepo.CleanRelationsByUserID(tCtx, tx, 3101))
	require.NoError(t, tx.Commit())

	// 2. ApprovalFlowRepo + Role lookup
	permRepo := NewPermissionRepo(bctx, ec, NewPermissionApiRepo(bctx, ec), NewPermissionMenuRepo(bctx, ec), NewRolePermissionRepo(bctx, ec))
	roleRepo := NewRoleRepo(bctx, ec, NewRolePermissionRepo(bctx, ec), permRepo, NewRoleMetadataRepo(bctx, ec), NewUserRoleRepo(bctx, ec))
	require.NoError(t, roleRepo.Create(tCtx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{Id: trans.Ptr(int64(311)), Name: trans.Ptr("FinMgr"), Code: trans.Ptr("fin_mgr_31"), Status: trans.Ptr(permissionV1.Role_ON)},
	}))
	userRoleRepo := NewUserRoleRepo(bctx, ec)
	tx, err = ec.Client().Tx(tCtx)
	require.NoError(t, err)
	require.NoError(t, userRoleRepo.AssignUserRole(tCtx, tx, &permissionV1.UserRole{UserId: trans.Ptr(int64(1)), RoleId: trans.Ptr(int64(311)), TenantId: trans.Ptr(int64(1))}))
	require.NoError(t, tx.Commit())

	flowRepo := NewApprovalFlowRepo(bctx, ec)
	require.NoError(t, flowRepo.Create(tCtx, &approvalV1.ApprovalFlow{
		Name:    trans.Ptr("采购审批31"),
		BizType: trans.Ptr("PURCHASE_ORDER"),
		Status:  trans.Ptr("ACTIVE"),
		Steps: []*approvalV1.ApprovalFlowStep{
			{Seq: trans.Ptr(uint32(1)), RoleCode: trans.Ptr("fin_mgr_31")},
		},
	}))
	uids, err := flowRepo.UserIDsByRole(tCtx, "fin_mgr_31")
	require.NoError(t, err)
	assert.Contains(t, uids, int64(1))
	holds, err := flowRepo.UserHoldsRole(tCtx, 1, "fin_mgr_31")
	require.NoError(t, err)
	assert.True(t, holds)
	exists, err := flowRepo.ExistsActiveByBizType(tCtx, "PURCHASE_ORDER", 0)
	require.NoError(t, err)
	assert.True(t, exists)

	// 3. ApprovalRequestRepo CancelAsApplicant + PendingStepsByBizRef
	reqRepo := NewApprovalRequestRepo(bctx, ec)
	ar, err := reqRepo.Create(tCtx, &approvalV1.CreateApprovalRequestRequest{
		Data: &approvalV1.ApprovalRequest{
			BizType:     trans.Ptr("PURCHASE_ORDER"),
			BizRef:      trans.Ptr("PO-31"),
			ApplicantId: trans.Ptr(int64(1)),
		},
	})
	require.NoError(t, err)
	arID := ar.GetId()
	hasPend, err := reqRepo.HasPendingByBizRef(tCtx, "PO-31")
	require.NoError(t, err)
	assert.True(t, hasPend)
	_, _, _, err = reqRepo.PendingStepsByBizRef(tCtx, "PO-31")
	require.NoError(t, err)
	require.NoError(t, reqRepo.CancelAsApplicant(tCtx, arID, 1))
	require.NoError(t, reqRepo.Delete(tCtx, &approvalV1.DeleteApprovalRequestRequest{
		QueryBy: &approvalV1.DeleteApprovalRequestRequest_Id{Id: arID},
	}))
}
