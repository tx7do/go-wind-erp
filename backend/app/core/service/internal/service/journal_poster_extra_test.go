package service

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"

	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	"go-wind-erp/app/core/service/internal/data"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestJournalPoster_AllEntries(t *testing.T) {
	ctx, bctx, ec := newCoreTestEnv(t)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))

	accRepo := data.NewAccountRepo(bctx, ec)
	accRepo.SeedIfEmpty(tCtx)
	jRepo := data.NewJournalRepo(bctx, ec, accRepo)
	poster := NewJournalPoster(bctx, jRepo)

	// Zero amounts are no-ops
	require.NoError(t, poster.PostReceivingTx(tCtx, nil, 1, "SKU", 0, 100))
	require.NoError(t, poster.PostDeliveryTx(tCtx, nil, 1, "SKU", 0, 100))
	require.NoError(t, poster.PostSalesReturnStockTx(tCtx, nil, 1, "SKU", 0, 100))
	require.NoError(t, poster.PostSalesReturnRevenueTx(tCtx, nil, 1, "SKU", 0, 100))
	require.NoError(t, poster.PostPurchaseReturnTx(tCtx, nil, 1, "SKU", 0, 100))
	require.NoError(t, poster.PostStockGainLossTx(tCtx, nil, 1, "SKU", true, 0, 100))
	poster.PostRevenueRecognition(tCtx, 1, "SO-0", 0)
	poster.PostReceiptApplied(tCtx, 1, 0, true)
	poster.PostPaymentApplied(tCtx, 1, 0, true)

	// Non-zero transactional posts
	tx, err := ec.Client().Tx(tCtx)
	require.NoError(t, err)
	require.NoError(t, poster.PostReceivingTx(tCtx, tx, 1, "SKU", 2, 100))
	require.NoError(t, poster.PostDeliveryTx(tCtx, tx, 2, "SKU", 2, 100))
	require.NoError(t, poster.PostSalesReturnStockTx(tCtx, tx, 3, "SKU", 1, 100))
	require.NoError(t, poster.PostSalesReturnRevenueTx(tCtx, tx, 4, "SKU", 1, 150))
	require.NoError(t, poster.PostPurchaseReturnTx(tCtx, tx, 5, "SKU", 1, 100))
	require.NoError(t, poster.PostStockGainLossTx(tCtx, tx, 6, "SKU", true, 1, 100))
	require.NoError(t, poster.PostStockGainLossTx(tCtx, tx, 7, "SKU", false, 1, 100))
	require.NoError(t, tx.Commit())

	// Standalone posts (cash & bank)
	poster.PostRevenueRecognition(tCtx, 10, "SO-10", 500)
	poster.PostReceiptApplied(tCtx, 11, 300, true)
	poster.PostReceiptApplied(tCtx, 12, 200, false)
	poster.PostPaymentApplied(tCtx, 13, 150, true)
	poster.PostPaymentApplied(tCtx, 14, 100, false)
}
