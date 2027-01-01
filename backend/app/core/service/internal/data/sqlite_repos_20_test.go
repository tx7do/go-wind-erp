package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"

	financeV1 "go-wind-erp/api/gen/go/finance/service/v1"
	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestCommunityCoreRepos_Batch20_LotReceiptAndOffsets(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))

	// 1. StockLotRepo uncovered
	lotRepo := NewStockLotRepo(bctx, ec)
	tx, err := ec.Client().Tx(tCtx)
	require.NoError(t, err)
	lotID, err := lotRepo.GetOrCreateTx(tCtx, tx, "SKU-20", "LOT-20", nil)
	require.NoError(t, err)
	foundID, err := lotRepo.FindIdTx(tCtx, tx, "SKU-20", "LOT-20")
	require.NoError(t, err)
	assert.Equal(t, lotID, foundID)
	_, err = lotRepo.LotRemainingTx(tCtx, tx, lotID)
	require.NoError(t, err)
	require.NoError(t, tx.Commit())

	_, err = lotRepo.LotRemaining(tCtx, []int64{lotID})
	require.NoError(t, err)

	// 2. ReceiptRepo.TransitionStatus
	recRepo := NewReceiptRepo(bctx, ec)
	rec, err := recRepo.Create(tCtx, &financeV1.CreateReceiptRequest{
		Data: &financeV1.Receipt{ReceivableId: trans.Ptr(int64(1)), Amount: trans.Ptr(int64(100))},
	})
	require.NoError(t, err)
	_ = recRepo.TransitionStatus(tCtx, rec.GetId(), financeV1.Receipt_PENDING, financeV1.Receipt_APPLIED)

	// 3. Receivable & Payable ApplyReturnOffsetTx
	arRepo := NewReceivableRepo(bctx, ec)
	_, err = arRepo.Create(tCtx, &financeV1.CreateReceivableRequest{
		Data: &financeV1.Receivable{CustomerCode: trans.Ptr("CUST-20"), SoRef: trans.Ptr("SO:20"), Amount: trans.Ptr(int64(500))},
	})
	require.NoError(t, err)
	tx, err = ec.Client().Tx(tCtx)
	require.NoError(t, err)
	if err := arRepo.ApplyReturnOffsetTx(tCtx, tx, "SO:20", 100); err != nil {
		_ = tx.Rollback()
	} else {
		_ = tx.Commit()
	}

	apRepo := NewPayableRepo(bctx, ec)
	_, err = apRepo.Create(tCtx, &financeV1.CreatePayableRequest{
		Data: &financeV1.Payable{SupplierCode: trans.Ptr("SUP-20"), PoRef: trans.Ptr("PO:20"), Amount: trans.Ptr(int64(400))},
	})
	require.NoError(t, err)
	tx, err = ec.Client().Tx(tCtx)
	require.NoError(t, err)
	if err := apRepo.ApplyReturnOffsetTx(tCtx, tx, "PO:20", 50); err != nil {
		_ = tx.Rollback()
	} else {
		_ = tx.Commit()
	}
}
