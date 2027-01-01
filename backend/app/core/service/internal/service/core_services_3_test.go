package service

import (
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	"go-wind-erp/app/core/service/internal/data"
	"go-wind-erp/pkg/constants"

	financeV1 "go-wind-erp/api/gen/go/finance/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
)

func TestCoreServices_Batch3_FinanceInventoryPermGroup(t *testing.T) {
	ctx, bctx, ec := newCoreTestEnv(t)

	// AccountingService (seeds 9 default accounts automatically!)
	accRepo := data.NewAccountRepo(bctx, ec)
	jRepo := data.NewJournalRepo(bctx, ec, accRepo)
	accSvc := NewAccountingService(bctx, accRepo, jRepo)

	accs, err := accSvc.ListAccounts(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.NotEmpty(t, accs.Items)

	require.NoError(t, jRepo.Post(ctx, "sale", "SO:1", []data.JournalLineInput{
		{AccountCode: constants.AccountCodeCash, Debit: 1000},
		{AccountCode: constants.AccountCodeRevenue, Credit: 1000},
	}))

	jes, err := accSvc.ListJournalEntries(ctx, &financeV1.ListJournalEntryRequest{})
	require.NoError(t, err)
	require.Len(t, jes.Items, 1)

	tb, err := accSvc.GetTrialBalance(ctx, &financeV1.GetTrialBalanceRequest{})
	require.NoError(t, err)
	assert.Equal(t, int64(1000), tb.GetTotalDebit())
	assert.Equal(t, int64(1000), tb.GetTotalCredit())

	// ReceivableService
	arRepo := data.NewReceivableRepo(bctx, ec)
	arSvc := NewReceivableService(bctx, arRepo)
	_, err = arSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = arSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = arSvc.Get(ctx, &financeV1.GetReceivableRequest{QueryBy: &financeV1.GetReceivableRequest_Id{Id: 999}})
	require.Error(t, err)

	// PayableService
	apRepo := data.NewPayableRepo(bctx, ec)
	apSvc := NewPayableService(bctx, apRepo)
	_, err = apSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = apSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = apSvc.Get(ctx, &financeV1.GetPayableRequest{QueryBy: &financeV1.GetPayableRequest_Id{Id: 999}})
	require.Error(t, err)

	// ReceiptService
	rcRepo := data.NewReceiptRepo(bctx, ec)
	aprRepo := data.NewApprovalRequestRepo(bctx, ec)
	jp := newJournalPoster(jRepo, log.NewHelper(log.DefaultLogger))
	rcSvc := NewReceiptService(bctx, rcRepo, arRepo, aprRepo, jp)
	_, err = rcSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = rcSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = rcSvc.Get(ctx, &financeV1.GetReceiptRequest{QueryBy: &financeV1.GetReceiptRequest_Id{Id: 999}})
	require.Error(t, err)

	// PaymentService
	pmRepo := data.NewPaymentRepo(bctx, ec)
	pmSvc := NewPaymentService(bctx, pmRepo, apRepo, aprRepo, jp)
	_, err = pmSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = pmSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = pmSvc.Get(ctx, &financeV1.GetPaymentRequest{QueryBy: &financeV1.GetPaymentRequest_Id{Id: 999}})
	require.Error(t, err)

	// LocationService
	locRepo := data.NewLocationRepo(bctx, ec)
	locSvc := NewLocationService(bctx, locRepo)
	_, err = locSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = locSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)

	// StockLotService
	lotRepo := data.NewStockLotRepo(bctx, ec)
	lotSvc := NewStockLotService(bctx, lotRepo)
	_, err = lotSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)

	// StockQuantService
	sqRepo := data.NewStockQuantRepo(bctx, ec)
	smlRepo := data.NewStockMoveLineRepo(bctx, ec)
	whRepo := data.NewWarehouseRepo(bctx, ec)
	sqSvc := NewStockQuantService(bctx, sqRepo, smlRepo, whRepo)
	_, err = sqSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = sqSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)

	// PermissionGroupService
	pgRepo := data.NewPermissionGroupRepo(bctx, ec)
	permRepo := data.NewPermissionRepo(bctx, ec, nil, nil, nil)
	pgSvc := NewPermissionGroupService(bctx, pgRepo, permRepo)
	_, err = pgSvc.Create(ctx, &permissionV1.CreatePermissionGroupRequest{Data: &permissionV1.PermissionGroup{Name: trans.Ptr("Grp1"), Module: trans.Ptr("sys"), Path: trans.Ptr("/")}})
	require.NoError(t, err)
	pgList, err := pgSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.NotEmpty(t, pgList.Items)
	var pgID int64
	for _, it := range pgList.Items {
		if it.GetName() == "Grp1" {
			pgID = it.GetId()
			break
		}
	}
	require.NotZero(t, pgID)
	_, err = pgSvc.Get(ctx, &permissionV1.GetPermissionGroupRequest{QueryBy: &permissionV1.GetPermissionGroupRequest_Id{Id: pgID}})
	require.NoError(t, err)
	_, err = pgSvc.Update(ctx, &permissionV1.UpdatePermissionGroupRequest{Id: pgID, Data: &permissionV1.PermissionGroup{Id: trans.Ptr(pgID), Name: trans.Ptr("Grp2")}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}}})
	require.NoError(t, err)
	_, err = pgSvc.Delete(ctx, &permissionV1.DeletePermissionGroupRequest{QueryBy: &permissionV1.DeletePermissionGroupRequest_Id{Id: pgID}})
	require.NoError(t, err)
}
