package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	financeV1 "go-wind-erp/api/gen/go/finance/service/v1"
	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
	"go-wind-erp/pkg/constants"
)

func TestJournalRepo_PostAndReports(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	accRepo := NewAccountRepo(bctx, ec)
	accRepo.SeedIfEmpty(ctx)

	jRepo := NewJournalRepo(bctx, ec, accRepo)

	// Validation guards
	require.Error(t, jRepo.Post(ctx, "too few", "REF:1", []JournalLineInput{
		{AccountCode: constants.AccountCodeCash, Debit: 100},
	}))
	require.Error(t, jRepo.Post(ctx, "invalid line", "REF:2", []JournalLineInput{
		{AccountCode: constants.AccountCodeCash, Debit: 100, Credit: 50},
		{AccountCode: constants.AccountCodeRevenue, Credit: 50},
	}))
	require.Error(t, jRepo.Post(ctx, "unknown acc", "REF:3", []JournalLineInput{
		{AccountCode: "9999", Debit: 100},
		{AccountCode: constants.AccountCodeRevenue, Credit: 100},
	}))
	require.Error(t, jRepo.Post(ctx, "unbalanced", "REF:4", []JournalLineInput{
		{AccountCode: constants.AccountCodeCash, Debit: 100},
		{AccountCode: constants.AccountCodeRevenue, Credit: 90},
	}))

	// Valid balanced double-entry posting
	err := jRepo.Post(ctx, "cash sale", "SO:1", []JournalLineInput{
		{AccountCode: constants.AccountCodeCash, Summary: "cash in", Debit: 500},
		{AccountCode: constants.AccountCodeRevenue, Summary: "rev", Credit: 500},
	})
	require.NoError(t, err)

	listResp, err := jRepo.ListJournal(ctx, &financeV1.ListJournalEntryRequest{})
	require.NoError(t, err)
	require.Len(t, listResp.Items, 1)
	assert.Equal(t, "cash sale", listResp.Items[0].GetSummary())
	assert.Len(t, listResp.Items[0].GetLines(), 2)

	tb, err := jRepo.TrialBalance(ctx, &financeV1.GetTrialBalanceRequest{})
	require.NoError(t, err)
	assert.NotEmpty(t, tb.Items)
	assert.Equal(t, int64(500), tb.GetTotalDebit())
	assert.Equal(t, int64(500), tb.GetTotalCredit())
}

func TestPermissionGroupRepo_CRUD(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	repo := NewPermissionGroupRepo(bctx, ec)

	_, err := repo.Create(ctx, nil)
	require.Error(t, err)
	require.Error(t, repo.Update(ctx, nil))

	created, err := repo.Create(ctx, &permissionV1.CreatePermissionGroupRequest{
		Data: &permissionV1.PermissionGroup{
			Name:   trans.Ptr("System"),
			Module: trans.Ptr("sys"),
			Path:   trans.Ptr("/"),
		},
	})
	require.NoError(t, err)
	id := created.GetId()

	listResp, err := repo.List(ctx, &paginationV1.PagingRequest{}, false)
	require.NoError(t, err)
	require.Len(t, listResp.Items, 1)

	got, err := repo.Get(ctx, &permissionV1.GetPermissionGroupRequest{QueryBy: &permissionV1.GetPermissionGroupRequest_Id{Id: id}})
	require.NoError(t, err)
	assert.Equal(t, "System", got.GetName())

	require.NoError(t, repo.Update(ctx, &permissionV1.UpdatePermissionGroupRequest{
		Id: id,
		Data: &permissionV1.PermissionGroup{
			Id:   trans.Ptr(id),
			Name: trans.Ptr("System Admin"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	}))

	n, err := repo.Count(ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, n)

	require.NoError(t, repo.Delete(ctx, &permissionV1.DeletePermissionGroupRequest{QueryBy: &permissionV1.DeletePermissionGroupRequest_Id{Id: id}}))
}

func TestTenantRepo_CRUD(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	repo := NewTenantRepo(bctx, ec)

	_, err := repo.Create(ctx, nil)
	require.Error(t, err)
	require.Error(t, repo.Update(ctx, nil))

	created, err := repo.Create(ctx, &identityV1.Tenant{
		Name: trans.Ptr("Tenant A"),
		Code: trans.Ptr("tenant-a"),
	})
	require.NoError(t, err)
	id := created.GetId()

	exists, err := repo.TenantExists(ctx, &identityV1.TenantExistsRequest{Code: "tenant-a", Name: "Tenant A"})
	require.NoError(t, err)
	assert.True(t, exists.GetExist())

	listResp, err := repo.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, listResp.Items, 1)

	got, err := repo.Get(ctx, &identityV1.GetTenantRequest{QueryBy: &identityV1.GetTenantRequest_Id{Id: id}})
	require.NoError(t, err)
	assert.Equal(t, "Tenant A", got.GetName())

	require.NoError(t, repo.Update(ctx, &identityV1.UpdateTenantRequest{
		Id: id,
		Data: &identityV1.Tenant{
			Id:   trans.Ptr(id),
			Name: trans.Ptr("Tenant A Updated"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	}))

	n, err := repo.Count(ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, n)

	require.NoError(t, repo.Delete(ctx, &identityV1.DeleteTenantRequest{QueryBy: &identityV1.DeleteTenantRequest_Id{Id: id}}))
}
