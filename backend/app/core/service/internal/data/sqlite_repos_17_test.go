package data

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"

	financeV1 "go-wind-erp/api/gen/go/finance/service/v1"
	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestCoreRepos_Batch17_SubReposAndHelpers(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))

	// 1. LanguageRepo uncovered
	langRepo := NewLanguageRepo(bctx, ec)
	hasAny, err := langRepo.HasAny(tCtx)
	require.NoError(t, err)
	assert.False(t, hasAny)
	_, err = langRepo.Count(tCtx, nil)
	require.NoError(t, err)
	_, err = langRepo.IsExist(tCtx, 99999)
	require.NoError(t, err)
	_, err = langRepo.ListLanguageByIds(tCtx, []int64{1, 2})
	require.NoError(t, err)

	// 2. OrgUnitRepo uncovered
	ouRepo := NewOrgUnitRepo(bctx, ec)
	_, err = ouRepo.IsExist(tCtx, 99999)
	require.NoError(t, err)
	_, err = ouRepo.ListOrgUnitsByIds(tCtx, []int64{1, 2})
	require.NoError(t, err)

	// 3. PermissionGroupRepo uncovered
	pgRepo := NewPermissionGroupRepo(bctx, ec)
	_, err = pgRepo.BatchCreate(tCtx, []*permissionV1.PermissionGroup{
		{Name: trans.Ptr("PG17A"), Module: trans.Ptr("m17a"), Status: trans.Ptr(permissionV1.PermissionGroup_ON)},
		{Name: trans.Ptr("PG17B"), Module: trans.Ptr("m17b"), Status: trans.Ptr(permissionV1.PermissionGroup_ON)},
	})
	require.NoError(t, err)
	_, err = pgRepo.IsExist(tCtx, 99999)
	require.NoError(t, err)
	_, err = pgRepo.List(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)}, true)
	require.NoError(t, err)
	_ = pgRepo.TruncateBizGroup(tCtx)
	_ = pgRepo.Truncate(tCtx)

	// 4. Membership sub-repos Clean/Remove
	mrRepo := NewMembershipRoleRepo(bctx, ec)
	moRepo := NewMembershipOrgUnitRepo(bctx, ec)
	mpRepo := NewMembershipPositionRepo(bctx, ec)
	mRepo := NewMembershipRepo(bctx, ec, mrRepo, mpRepo, moRepo)

	tx, err := ec.Client().Tx(tCtx)
	require.NoError(t, err)
	require.NoError(t, mrRepo.CleanRelationsByRoleID(tCtx, tx, 1))
	require.NoError(t, mrRepo.CleanRelationsByRoleIDs(tCtx, tx, []int64{1, 2}))
	require.NoError(t, mrRepo.CleanRelationsByMembershipIDs(tCtx, tx, []int64{1, 2}))
	require.NoError(t, moRepo.CleanRelationsByOrgUnitID(tCtx, tx, 1))
	require.NoError(t, moRepo.CleanRelationsByOrgUnitIDs(tCtx, tx, []int64{1, 2}))
	require.NoError(t, moRepo.CleanRelationsByMembershipIDs(tCtx, tx, []int64{1, 2}))
	require.NoError(t, mpRepo.CleanRelationsByPositionID(tCtx, tx, 1))
	require.NoError(t, mpRepo.CleanRelationsByPositionIDs(tCtx, tx, []int64{1, 2}))
	require.NoError(t, mpRepo.CleanRelationsByMembershipIDs(tCtx, tx, []int64{1, 2}))
	require.NoError(t, tx.Commit())

	require.NoError(t, mrRepo.RemoveRolesFromMembership(tCtx, 1, []int64{1}))
	require.NoError(t, moRepo.RemoveOrgUnitsFromMembership(tCtx, 1, []int64{1}))
	require.NoError(t, mpRepo.RemovePositionsFromMembership(tCtx, 1, []int64{1}))

	_ = mRepo.AssignMembershipRoles(tCtx, 1, []*permissionV1.MembershipRole{{RoleId: trans.Ptr(int64(10))}})
	_ = mRepo.AssignMembershipPositions(tCtx, 1, []*identityV1.MembershipPosition{{PositionId: trans.Ptr(int64(20))}})
	_ = mRepo.AssignMembershipOrgUnits(tCtx, 1, []*identityV1.MembershipOrgUnit{{OrgUnitId: trans.Ptr(int64(30))}})

	// 5. IsExist checks across audit/policy/message/api/customer
	_, _ = NewApiAuditLogRepo(bctx, ec).IsExist(tCtx, 99999)
	_, _ = NewLoginAuditLogRepo(bctx, ec).IsExist(tCtx, 99999)
	_, _ = NewOperationAuditLogRepo(bctx, ec).IsExist(tCtx, 99999)
	_, _ = NewPermissionAuditLogRepo(bctx, ec).IsExist(tCtx, 99999)
	_, _ = NewLoginPolicyRepo(bctx, ec).IsExist(tCtx, 99999)
	_, _ = NewInternalMessageRepo(bctx, ec, NewInternalMessageRecipientRepo(bctx, ec)).IsExist(tCtx, 99999)
	_, _ = NewCustomerRepo(bctx, ec).IsExist(tCtx, 99999)

	// 6. PaymentRepo.TransitionStatus + JournalRepo.AccountNetInRange
	payRepo := NewPaymentRepo(bctx, ec)
	pay, err := payRepo.Create(tCtx, &financeV1.CreatePaymentRequest{
		Data: &financeV1.Payment{PayableId: trans.Ptr(int64(1)), Amount: trans.Ptr(int64(100))},
	})
	require.NoError(t, err)
	_ = payRepo.TransitionStatus(tCtx, pay.GetId(), financeV1.Payment_PENDING, financeV1.Payment_APPLIED)

	accRepo := NewAccountRepo(bctx, ec)
	accRepo.SeedIfEmpty(tCtx)
	jRepo := NewJournalRepo(bctx, ec, accRepo)
	now := time.Now()
	_, _, err = jRepo.AccountNetInRange(tCtx, "1001", now.AddDate(0, -1, 0), now)
	require.NoError(t, err)
}
