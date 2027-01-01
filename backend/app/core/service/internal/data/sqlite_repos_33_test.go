package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"

	billingV1 "go-wind-erp/api/gen/go/billing/service/v1"
	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestCoreRepos_Batch33_Position_Billing(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))

	// 1. PositionRepo full lifecycle
	posRepo := NewPositionRepo(bctx, ec)
	require.NoError(t, posRepo.Create(tCtx, &identityV1.CreatePositionRequest{
		Data: &identityV1.Position{Id: trans.Ptr(int64(3301)), Name: trans.Ptr("Engineer"), Code: trans.Ptr("eng_33")},
	}))
	c, err := posRepo.Count(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Equal(t, 1, c)
	c2, err := posRepo.count(tCtx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, c2)
	pl, err := posRepo.List(tCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	assert.Len(t, pl.GetItems(), 1)
	ok, err := posRepo.IsExist(tCtx, 3301)
	require.NoError(t, err)
	assert.True(t, ok)
	_, err = posRepo.Get(tCtx, &identityV1.GetPositionRequest{QueryBy: &identityV1.GetPositionRequest_Id{Id: 3301}})
	require.NoError(t, err)
	_, err = posRepo.ListPositionByIds(tCtx, []int64{3301})
	require.NoError(t, err)
	require.NoError(t, posRepo.Update(tCtx, &identityV1.UpdatePositionRequest{
		Id:   3301,
		Data: &identityV1.Position{Name: trans.Ptr("Senior Engineer")},
	}))
	require.NoError(t, posRepo.Delete(tCtx, &identityV1.DeletePositionRequest{
		QueryBy: &identityV1.DeletePositionRequest_Id{Id: 3301},
	}))

	// 2. PlanRepo full lifecycle
	planRepo := NewPlanRepo(bctx, ec)
	require.NoError(t, planRepo.Create(tCtx, &billingV1.CreatePlanRequest{
		Data: &billingV1.Plan{
			Code:       trans.Ptr("pro_33"),
			Name:       trans.Ptr("Pro Plan"),
			MaxUsers:   trans.Ptr(int64(50)),
			PriceCents: trans.Ptr(int64(9900)),
		},
	}))
	plans, err := planRepo.List(tCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.Len(t, plans.GetItems(), 1)
	pid := plans.GetItems()[0].GetId()
	gotPlan, err := planRepo.GetByCode(tCtx, "pro_33")
	require.NoError(t, err)
	assert.Equal(t, pid, gotPlan.GetId())
	require.NoError(t, planRepo.Update(tCtx, &billingV1.UpdatePlanRequest{
		Data: &billingV1.Plan{Id: trans.Ptr(pid), Name: trans.Ptr("Pro Plan v2")},
	}))
	require.NoError(t, planRepo.Delete(tCtx, &billingV1.DeletePlanRequest{
		QueryBy: &billingV1.DeletePlanRequest_Id{Id: pid},
	}))
}
