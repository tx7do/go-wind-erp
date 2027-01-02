package data

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
	procurementV1 "go-wind-erp/api/gen/go/procurement/service/v1"
	salesV1 "go-wind-erp/api/gen/go/sales/service/v1"
	"go-wind-erp/app/core/service/internal/data/ent/purchaseorder"
	"go-wind-erp/app/core/service/internal/data/ent/salesorder"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestOSS_OrderTxLedgerRolePermGroup_Boost(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))

	// ── SalesOrderRepo Tx & TransitionStatusTx ──
	soRepo := NewSalesOrderRepo(bctx, ec)
	so, err := ec.Client().SalesOrder.Create().
		SetTenantID(1).SetSoNumber("SO-TX1").SetStatus(salesorder.StatusSubmitted).Save(tCtx)
	require.NoError(t, err)

	soRepo.FinishTx(nil, nil)
	tx1, err := soRepo.BeginTx(tCtx)
	require.NoError(t, err)
	require.NoError(t, soRepo.TransitionStatusTx(tCtx, tx1, so.ID, salesV1.SalesOrder_SUBMITTED, salesV1.SalesOrder_APPROVED))
	soRepo.FinishTx(tx1, nil)

	tx2, err := soRepo.BeginTx(tCtx)
	require.NoError(t, err)
	assert.Error(t, soRepo.TransitionStatusTx(tCtx, tx2, so.ID, salesV1.SalesOrder_SUBMITTED, salesV1.SalesOrder_APPROVED))
	soRepo.FinishTx(tx2, errors.New("rollback"))

	// ── PurchaseOrderRepo Tx & TransitionStatusTx ──
	poRepo := NewPurchaseOrderRepo(bctx, ec)
	po, err := ec.Client().PurchaseOrder.Create().
		SetTenantID(1).SetPoNumber("PO-TX1").SetStatus(purchaseorder.StatusSubmitted).Save(tCtx)
	require.NoError(t, err)

	poRepo.FinishTx(nil, nil)
	tx3, err := poRepo.BeginTx(tCtx)
	require.NoError(t, err)
	require.NoError(t, poRepo.TransitionStatusTx(tCtx, tx3, po.ID, procurementV1.PurchaseOrder_SUBMITTED, procurementV1.PurchaseOrder_APPROVED))
	poRepo.FinishTx(tx3, nil)

	tx4, err := poRepo.BeginTx(tCtx)
	require.NoError(t, err)
	assert.Error(t, poRepo.TransitionStatusTx(tCtx, tx4, po.ID, procurementV1.PurchaseOrder_SUBMITTED, procurementV1.PurchaseOrder_APPROVED))
	poRepo.FinishTx(tx4, errors.New("rollback"))

	// ── JournalRepo emptyTrialBalance & AccountNetInRange ──
	accRepo := NewAccountRepo(bctx, ec)
	accRepo.SeedIfEmpty(tCtx)
	jRepo := NewJournalRepo(bctx, ec, accRepo)

	tb, err := jRepo.emptyTrialBalance(tCtx)
	require.NoError(t, err)
	assert.NotEmpty(t, tb.Items)

	now := time.Now().UTC().Truncate(time.Second)
	je, err := ec.Client().JournalEntry.Create().
		SetTenantID(1).SetEntryNumber("JE-NR1").SetEntryDate(now).Save(tCtx)
	require.NoError(t, err)
	_, err = ec.Client().JournalLine.Create().
		SetTenantID(1).SetEntryID(je.ID).SetAccountCode("1001").SetDebit(500).SetCredit(100).Save(tCtx)
	require.NoError(t, err)

	d, c, err := jRepo.AccountNetInRange(tCtx, "1001", now.Add(-time.Hour), now.Add(time.Hour))
	require.NoError(t, err)
	assert.Equal(t, int64(500), d)
	assert.Equal(t, int64(100), c)

	d, c, err = jRepo.AccountNetInRange(tCtx, "1001", now.Add(24*time.Hour), now.Add(48*time.Hour))
	require.NoError(t, err)
	assert.Equal(t, int64(0), d+c)

	// ── MembershipRoleRepo ──
	mrRepo := NewMembershipRoleRepo(bctx, ec)
	tx5, err := ec.Client().Tx(tCtx)
	require.NoError(t, err)
	require.NoError(t, mrRepo.CleanRelationsByMembershipID(tCtx, tx5, 0))
	require.NoError(t, mrRepo.CleanRelationsByMembershipID(tCtx, tx5, 1))
	require.NoError(t, mrRepo.CleanRelationsByMembershipIDs(tCtx, tx5, nil))
	require.NoError(t, mrRepo.CleanRelationsByMembershipIDs(tCtx, tx5, []int64{1, 2}))
	require.NoError(t, mrRepo.CleanRelationsByRoleID(tCtx, tx5, 0))
	require.NoError(t, mrRepo.CleanRelationsByRoleID(tCtx, tx5, 1))
	require.NoError(t, tx5.Commit())

	// ── UserRoleRepo ──
	urRepo := NewUserRoleRepo(bctx, ec)
	require.NoError(t, urRepo.AssignRolesToUser(tCtx, 10, []*permissionV1.UserRole{
		{TenantId: trans.Ptr(int64(1)), RoleId: trans.Ptr(int64(5))},
	}))
	tx6, err := ec.Client().Tx(tCtx)
	require.NoError(t, err)
	require.NoError(t, urRepo.CleanRelationsByRoleIDs(tCtx, tx6, nil))
	require.NoError(t, urRepo.CleanRelationsByRoleIDs(tCtx, tx6, []int64{5}))
	require.NoError(t, tx6.Commit())

	// ── PermissionGroupRepo ──
	pgRepo := NewPermissionGroupRepo(bctx, ec)
	_, err = pgRepo.Create(tCtx, &permissionV1.CreatePermissionGroupRequest{
		Data: &permissionV1.PermissionGroup{Name: trans.Ptr("Grp1"), Module: trans.Ptr("mod1")},
	})
	require.NoError(t, err)
	pgList, err := pgRepo.List(tCtx, nil, false)
	if err == nil && len(pgList.GetItems()) > 0 {
		pgID := pgList.Items[0].GetId()
		require.NoError(t, pgRepo.Update(tCtx, &permissionV1.UpdatePermissionGroupRequest{
			Id:         pgID,
			Data:       &permissionV1.PermissionGroup{Name: trans.Ptr("Grp1-Upd")},
			UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
		}))
	}
	require.NoError(t, pgRepo.TruncateBizGroup(tCtx))
	require.NoError(t, pgRepo.Truncate(tCtx))
}
