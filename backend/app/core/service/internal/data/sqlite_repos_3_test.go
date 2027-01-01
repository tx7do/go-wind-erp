package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
)

func TestOrgUnitRepo_CRUD(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	repo := NewOrgUnitRepo(bctx, ec)

	require.Error(t, repo.Create(ctx, nil))
	require.Error(t, repo.Update(ctx, nil))

	require.NoError(t, repo.Create(ctx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{
			Name: trans.Ptr("Engineering"),
		},
	}))

	listResp, err := repo.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, listResp.Items, 1)
	id := listResp.Items[0].GetId()

	got, err := repo.Get(ctx, &identityV1.GetOrgUnitRequest{QueryBy: &identityV1.GetOrgUnitRequest_Id{Id: id}})
	require.NoError(t, err)
	assert.Equal(t, "Engineering", got.GetName())

	require.NoError(t, repo.Update(ctx, &identityV1.UpdateOrgUnitRequest{
		Id: id,
		Data: &identityV1.OrgUnit{
			Id:   trans.Ptr(id),
			Name: trans.Ptr("R&D"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	}))

	n, err := repo.Count(ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, n)

	require.NoError(t, repo.Delete(ctx, &identityV1.DeleteOrgUnitRequest{QueryBy: &identityV1.DeleteOrgUnitRequest_Id{Id: id}}))
}

func TestPositionRepo_CRUD(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	repo := NewPositionRepo(bctx, ec)

	require.Error(t, repo.Create(ctx, nil))
	require.Error(t, repo.Update(ctx, nil))

	require.NoError(t, repo.Create(ctx, &identityV1.CreatePositionRequest{
		Data: &identityV1.Position{
			Name: trans.Ptr("Developer"),
			Code: trans.Ptr("DEV"),
		},
	}))

	listResp, err := repo.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, listResp.Items, 1)
	id := listResp.Items[0].GetId()

	got, err := repo.Get(ctx, &identityV1.GetPositionRequest{QueryBy: &identityV1.GetPositionRequest_Id{Id: id}})
	require.NoError(t, err)
	assert.Equal(t, "Developer", got.GetName())

	require.NoError(t, repo.Update(ctx, &identityV1.UpdatePositionRequest{
		Id: id,
		Data: &identityV1.Position{
			Id:   trans.Ptr(id),
			Name: trans.Ptr("Senior Dev"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	}))

	require.NoError(t, repo.Delete(ctx, &identityV1.DeletePositionRequest{QueryBy: &identityV1.DeletePositionRequest_Id{Id: id}}))
}

func TestApiRepo_CRUD(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	repo := NewApiRepo(bctx, ec)

	require.Error(t, repo.Create(ctx, nil))
	require.Error(t, repo.Update(ctx, nil))

	require.NoError(t, repo.Create(ctx, &permissionV1.CreateApiRequest{
		Data: &permissionV1.Api{
			Operation: trans.Ptr("op.Test"),
			Path:      trans.Ptr("/v1/test"),
			Method:    trans.Ptr("GET"),
		},
	}))

	listResp, err := repo.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, listResp.Items, 1)
	id := listResp.Items[0].GetId()

	got, err := repo.Get(ctx, &permissionV1.GetApiRequest{QueryBy: &permissionV1.GetApiRequest_Id{Id: id}})
	require.NoError(t, err)
	assert.Equal(t, "op.Test", got.GetOperation())

	require.NoError(t, repo.Update(ctx, &permissionV1.UpdateApiRequest{
		Id: id,
		Data: &permissionV1.Api{
			Id:   trans.Ptr(id),
			Path: trans.Ptr("/v1/test2"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"path"}},
	}))

	n, err := repo.Count(ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, int64(1), n.GetCount())

	require.NoError(t, repo.Delete(ctx, &permissionV1.DeleteApiRequest{QueryBy: &permissionV1.DeleteApiRequest_Id{Id: id}}))
}

func TestAccountRepo_SeedAndList(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	repo := NewAccountRepo(bctx, ec)

	repo.SeedIfEmpty(ctx)
	// Calling twice should be idempotent
	repo.SeedIfEmpty(ctx)

	resp, err := repo.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.NotEmpty(t, resp.Items)
}

func TestPlanRepo_SeedAndQuery(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	planRepo := NewPlanRepo(bctx, ec)

	plans, err := planRepo.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Empty(t, plans.Items)

	subRepo := NewSubscriptionRepo(bctx, ec)
	sub, err := subRepo.GetByTenant(ctx, 1)
	require.NoError(t, err)
	assert.Nil(t, sub)
}
