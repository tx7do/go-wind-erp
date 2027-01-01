package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"

	approvalV1 "go-wind-erp/api/gen/go/approval/service/v1"
	billingV1 "go-wind-erp/api/gen/go/billing/service/v1"
	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
	salesV1 "go-wind-erp/api/gen/go/sales/service/v1"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestCommunityCoreRepos_Batch15(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))

	// 1. data.go NewPasswordCrypto
	assert.NotNil(t, NewPasswordCrypto())

	// 2. ApiRepo uncovered methods
	apiRepo := NewApiRepo(bctx, ec)
	require.NoError(t, apiRepo.BatchCreate(tCtx, []*permissionV1.Api{
		{Operation: trans.Ptr("Op15A"), Path: trans.Ptr("/v1/a15"), Method: trans.Ptr("GET"), Module: trans.Ptr("m15"), Status: trans.Ptr(permissionV1.Api_ON)},
		{Operation: trans.Ptr("Op15B"), Path: trans.Ptr("/v1/b15"), Method: trans.Ptr("POST"), Module: trans.Ptr("m15"), Status: trans.Ptr(permissionV1.Api_ON)},
	}))
	gotApi, err := apiRepo.GetApiByEndpoint(tCtx, "/v1/a15", "GET")
	require.NoError(t, err)
	ok, err := apiRepo.IsExist(tCtx, gotApi.GetId())
	require.NoError(t, err)
	assert.True(t, ok)
	byIDs, err := apiRepo.GetApiByIDs(tCtx, []int64{gotApi.GetId()})
	require.NoError(t, err)
	assert.Len(t, byIDs, 1)
	require.NoError(t, apiRepo.Truncate(tCtx))

	// 3. ApprovalFlowRepo & ApprovalRequestRepo uncovered methods
	afRepo := NewApprovalFlowRepo(bctx, ec)
	require.NoError(t, afRepo.Create(tCtx, &approvalV1.ApprovalFlow{
		Name:    trans.Ptr("Flow15"),
		BizType: trans.Ptr("PURCHASE_ORDER"),
		Status:  trans.Ptr("ACTIVE"),
		Steps: []*approvalV1.ApprovalFlowStep{
			{Seq: trans.Ptr(uint32(1)), RoleCode: trans.Ptr("role_mgr")},
		},
	}))
	exists, err := afRepo.ExistsActiveByBizType(tCtx, "PURCHASE_ORDER", 100)
	require.NoError(t, err)
	assert.True(t, exists)
	steps, err := afRepo.FindActiveSteps(tCtx, "PURCHASE_ORDER")
	require.NoError(t, err)
	assert.NotEmpty(t, steps)
	_, err = afRepo.UserIDsByRole(tCtx, "role_mgr")
	require.NoError(t, err)
	_, err = afRepo.UserHoldsRole(tCtx, 1, "role_mgr")
	require.NoError(t, err)

	arRepo := NewApprovalRequestRepo(bctx, ec)
	ar, err := arRepo.Create(tCtx, &approvalV1.CreateApprovalRequestRequest{
		Data: &approvalV1.ApprovalRequest{
			Title:   trans.Ptr("Req15"),
			BizType: trans.Ptr("PURCHASE_ORDER"),
			BizRef:  trans.Ptr("PO:15"),
		},
	})
	require.NoError(t, err)
	require.NoError(t, arRepo.CancelAsApplicant(tCtx, ar.GetId(), 1))
	ar2, err := arRepo.Create(tCtx, &approvalV1.CreateApprovalRequestRequest{
		Data: &approvalV1.ApprovalRequest{
			Title:   trans.Ptr("Req15-2"),
			BizType: trans.Ptr("PURCHASE_ORDER"),
			BizRef:  trans.Ptr("PO:15B"),
		},
	})
	require.NoError(t, err)
	require.NoError(t, arRepo.Delete(tCtx, &approvalV1.DeleteApprovalRequestRequest{
		QueryBy: &approvalV1.DeleteApprovalRequestRequest_Id{Id: ar2.GetId()},
	}))

	// 4. BillingRepo (PlanRepo + SubscriptionRepo)
	planRepo := NewPlanRepo(bctx, ec)
	require.NoError(t, planRepo.Create(tCtx, &billingV1.CreatePlanRequest{
		Data: &billingV1.Plan{
			Code: trans.Ptr("PLAN_15"),
			Name: trans.Ptr("Plan 15"),
		},
	}))
	gotP, err := planRepo.GetByCode(tCtx, "PLAN_15")
	require.NoError(t, err)
	require.NoError(t, planRepo.Update(tCtx, &billingV1.UpdatePlanRequest{
		Data: &billingV1.Plan{Id: trans.Ptr(gotP.GetId()), Code: trans.Ptr("PLAN_15"), Name: trans.Ptr("Plan 15 Up")},
	}))
	require.NoError(t, planRepo.Delete(tCtx, &billingV1.DeletePlanRequest{
		QueryBy: &billingV1.DeletePlanRequest_Id{Id: gotP.GetId()},
	}))

	subRepo := NewSubscriptionRepo(bctx, ec)
	_, err = subRepo.GetByTenant(tCtx, 1)
	_ = err

	// 5. CustomerRepo uncovered methods
	custRepo := NewCustomerRepo(bctx, ec)
	c, err := custRepo.Create(tCtx, &salesV1.CreateCustomerRequest{
		Data: &salesV1.Customer{Code: trans.Ptr("C-15"), Name: trans.Ptr("Cust 15")},
	})
	require.NoError(t, err)
	ok, err = custRepo.IsExist(tCtx, c.GetId())
	require.NoError(t, err)
	assert.True(t, ok)
	gotC, err := custRepo.GetByCode(tCtx, "C-15")
	require.NoError(t, err)
	assert.Equal(t, c.GetId(), gotC.GetId())
}
