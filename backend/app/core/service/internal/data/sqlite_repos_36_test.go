package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	approvalV1 "go-wind-erp/api/gen/go/approval/service/v1"
	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestCoreRepos_Batch36_OrgUnit_MemberOrg_Approval(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))

	// 1. OrgUnitRepo: root + child (setTreePath with parent), ListOrgUnitsByIds, Update, Delete
	orgRepo := NewOrgUnitRepo(bctx, ec)
	require.NoError(t, orgRepo.Create(tCtx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{
			Id:     trans.Ptr(int64(3601)),
			Name:   trans.Ptr("总部36"),
			Status: trans.Ptr(identityV1.OrgUnit_ON),
		},
	}))
	require.NoError(t, orgRepo.Create(tCtx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{
			Id:       trans.Ptr(int64(3602)),
			ParentId: trans.Ptr(int64(3601)),
			Name:     trans.Ptr("分部36"),
			Status:   trans.Ptr(identityV1.OrgUnit_ON),
		},
	}))

	emptyOrgs, err := orgRepo.ListOrgUnitsByIds(tCtx, nil)
	require.NoError(t, err)
	assert.Empty(t, emptyOrgs)

	orgs, err := orgRepo.ListOrgUnitsByIds(tCtx, []int64{3601, 3602})
	require.NoError(t, err)
	assert.Len(t, orgs, 2)

	require.NoError(t, orgRepo.Update(tCtx, &identityV1.UpdateOrgUnitRequest{
		Id: 3602,
		Data: &identityV1.OrgUnit{
			Name: trans.Ptr("分部36-改"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	}))

	require.NoError(t, orgRepo.Delete(tCtx, &identityV1.DeleteOrgUnitRequest{QueryBy: &identityV1.DeleteOrgUnitRequest_Id{Id: 3602}}))
	require.NoError(t, orgRepo.Delete(tCtx, &identityV1.DeleteOrgUnitRequest{QueryBy: &identityV1.DeleteOrgUnitRequest_Id{Id: 3601}}))

	// 2. MembershipOrgUnitRepo: all Clean* + RemoveOrgUnitsFromMembership
	moRepo := NewMembershipOrgUnitRepo(bctx, ec)
	tx, err := ec.Client().Tx(tCtx)
	require.NoError(t, err)
	require.NoError(t, moRepo.CleanRelationsByMembershipID(tCtx, tx, 0))
	require.NoError(t, moRepo.CleanRelationsByMembershipIDs(tCtx, tx, nil))
	require.NoError(t, moRepo.CleanRelationsByOrgUnitID(tCtx, tx, 0))
	require.NoError(t, moRepo.CleanRelationsByOrgUnitIDs(tCtx, tx, nil))
	require.NoError(t, moRepo.AssignMembershipOrgUnits(tCtx, tx, 3610, []*identityV1.MembershipOrgUnit{
		{TenantId: trans.Ptr(int64(1)), MembershipId: trans.Ptr(int64(3610)), OrgUnitId: trans.Ptr(int64(3620)), IsPrimary: trans.Ptr(true), CreatedBy: trans.Ptr(int64(1))},
		{TenantId: trans.Ptr(int64(1)), MembershipId: trans.Ptr(int64(3610)), OrgUnitId: trans.Ptr(int64(3621)), IsPrimary: trans.Ptr(false), CreatedBy: trans.Ptr(int64(1))},
	}))
	require.NoError(t, moRepo.CleanRelationsByOrgUnitID(tCtx, tx, 3620))
	require.NoError(t, moRepo.CleanRelationsByOrgUnitIDs(tCtx, tx, []int64{3621}))
	require.NoError(t, moRepo.CleanRelationsByMembershipIDs(tCtx, tx, []int64{3610}))
	require.NoError(t, moRepo.CleanRelationsByMembershipID(tCtx, tx, 3610))
	require.NoError(t, tx.Commit())

	require.NoError(t, moRepo.RemoveOrgUnitsFromMembership(tCtx, 0, nil))
	require.NoError(t, moRepo.RemoveOrgUnitsFromMembership(tCtx, 3610, []int64{3620}))

	// 3. ApprovalFlowRepo Update + List + flowStatusToEntity
	flowRepo := NewApprovalFlowRepo(bctx, ec)
	require.NoError(t, flowRepo.Create(tCtx, &approvalV1.ApprovalFlow{
		Name:    trans.Ptr("流程36"),
		BizType: trans.Ptr("BIZ_36"),
		Status:  trans.Ptr("ACTIVE"),
		Steps: []*approvalV1.ApprovalFlowStep{
			{Seq: trans.Ptr(uint32(1)), RoleCode: trans.Ptr("r1")},
		},
	}))
	active, err := flowRepo.FindActiveSteps(tCtx, "BIZ_36")
	require.NoError(t, err)
	require.NotNil(t, active)

	require.NoError(t, flowRepo.Update(tCtx, &approvalV1.ApprovalFlow{
		Id:      trans.Ptr(active.GetId()),
		Name:    trans.Ptr("流程36-改"),
		BizType: trans.Ptr("BIZ_36"),
		Status:  trans.Ptr("INACTIVE"),
		Steps: []*approvalV1.ApprovalFlowStep{
			{Seq: trans.Ptr(uint32(1)), RoleCode: trans.Ptr("r1")},
			{Seq: trans.Ptr(uint32(2)), RoleCode: trans.Ptr("r2")},
		},
	}))
	listed, err := flowRepo.List(tCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	assert.NotEmpty(t, listed.GetItems())

	// 4. ApprovalRequestRepo Count, List, IsExist, Delete
	reqRepo := NewApprovalRequestRepo(bctx, ec)
	created, err := reqRepo.Create(tCtx, &approvalV1.CreateApprovalRequestRequest{
		Data: &approvalV1.ApprovalRequest{
			BizType: trans.Ptr("BIZ_36"),
			BizRef:  trans.Ptr("REF-36"),
			Title:   trans.Ptr("申请36"),
		},
	})
	require.NoError(t, err)
	cnt, err := reqRepo.Count(tCtx, nil)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, cnt, 1)
	exists, err := reqRepo.IsExist(tCtx, created.GetId())
	require.NoError(t, err)
	assert.True(t, exists)
	reqList, err := reqRepo.List(tCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	assert.NotEmpty(t, reqList.GetItems())
	require.NoError(t, reqRepo.Delete(tCtx, &approvalV1.DeleteApprovalRequestRequest{QueryBy: &approvalV1.DeleteApprovalRequestRequest_Id{Id: created.GetId()}}))
}
