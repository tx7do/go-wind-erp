package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"

	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	inventoryV1 "go-wind-erp/api/gen/go/inventory/service/v1"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestCoreRepos_Batch23_PickingMovesAndCost(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))

	whRepo := NewWarehouseRepo(bctx, ec)
	_, err := whRepo.Create(tCtx, &inventoryV1.CreateWarehouseRequest{
		Data: &inventoryV1.Warehouse{Code: trans.Ptr("WH-23"), Name: trans.Ptr("23号仓")},
	})
	require.NoError(t, err)
	locRepo := NewLocationRepo(bctx, ec)
	srcID, err := locRepo.CreateInternalLocation(tCtx, "WH-23")
	require.NoError(t, err)
	dstID, err := locRepo.CreateInternalLocation(tCtx, "WH-23")
	require.NoError(t, err)

	// 1. StockQuant cost & FindByLocationProduct
	qRepo := NewStockQuantRepo(bctx, ec)
	require.NoError(t, qRepo.EnsureForLocation(tCtx, dstID, "SKU-23"))
	ql, err := qRepo.FindByLocationProduct(tCtx, dstID, "SKU-23")
	require.NoError(t, err)
	qid := ql.GetId()

	tx, err := ec.Client().Tx(tCtx)
	require.NoError(t, err)
	require.NoError(t, qRepo.ApplyInboundWithCostTx(tCtx, tx, qid, 10, 100))
	cost, err := qRepo.GetCostPriceTx(tCtx, tx, qid)
	require.NoError(t, err)
	assert.Equal(t, int64(100), cost)
	_, err = qRepo.FindByLocationProductTx(tCtx, tx, dstID, "SKU-23")
	require.NoError(t, err)
	require.NoError(t, tx.Commit())

	// 2. StockPicking + StockMove state transitions
	moveRepo := NewStockMoveRepo(bctx, ec)
	pickRepo := NewStockPickingRepo(bctx, ec, moveRepo)

	p, err := pickRepo.Create(tCtx, &inventoryV1.CreateStockPickingRequest{
		Data: &inventoryV1.StockPicking{
			PickingType:           inventoryV1.StockPicking_INTERNAL.Enum(),
			SourceLocationId:      trans.Ptr(srcID),
			DestinationLocationId: trans.Ptr(dstID),
			Moves: []*inventoryV1.StockMove{
				{ProductCode: trans.Ptr("SKU-23"), PlannedQuantity: trans.Ptr(int64(5))},
			},
		},
	})
	require.NoError(t, err)

	tx, err = ec.Client().Tx(tCtx)
	require.NoError(t, err)
	require.NoError(t, pickRepo.TransitionMoveStateTx(tCtx, tx, p.GetId(), inventoryV1.StockMove_DRAFT, inventoryV1.StockMove_CONFIRMED))
	moves, err := pickRepo.GetConfirmedMovesTx(tCtx, tx, p.GetId())
	require.NoError(t, err)
	assert.Len(t, moves, 1)
	require.NoError(t, pickRepo.CancelMovesTx(tCtx, tx, p.GetId()))
	require.NoError(t, tx.Commit())

	assert.Equal(t, inventoryV1.StockPicking_DRAFT, pickRepo.deriveStateFromMoves(nil))
	assert.Equal(t, inventoryV1.StockPicking_DONE, pickRepo.deriveStateFromMoves([]*inventoryV1.StockMove{
		{State: inventoryV1.StockMove_DONE.Enum()},
	}))
	assert.Equal(t, inventoryV1.StockPicking_CANCELLED, pickRepo.deriveStateFromMoves([]*inventoryV1.StockMove{
		{State: inventoryV1.StockMove_CANCELLED.Enum()},
	}))
	_ = pickRepo.deriveStateFromMoves([]*inventoryV1.StockMove{
		{State: inventoryV1.StockMove_CONFIRMED.Enum()},
	})
	assert.Equal(t, inventoryV1.StockPicking_DRAFT, pickRepo.deriveStateFromMoves([]*inventoryV1.StockMove{
		{State: inventoryV1.StockMove_DRAFT.Enum()},
	}))
}
