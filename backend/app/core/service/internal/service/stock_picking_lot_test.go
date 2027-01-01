package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/timestamppb"

	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	inventoryV1 "go-wind-erp/api/gen/go/inventory/service/v1"
	"go-wind-erp/app/core/service/internal/data"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestStockPickingService_RecordMoveLinesWithLotAndFEFO(t *testing.T) {
	ctx, bctx, ec := newCoreTestEnv(t)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))

	whRepo := data.NewWarehouseRepo(bctx, ec)
	_, err := whRepo.Create(tCtx, &inventoryV1.CreateWarehouseRequest{
		Data: &inventoryV1.Warehouse{Code: trans.Ptr("WH-LOT"), Name: trans.Ptr("批次仓")},
	})
	require.NoError(t, err)
	locRepo := data.NewLocationRepo(bctx, ec)
	intID, err := locRepo.CreateInternalLocation(tCtx, "WH-LOT")
	require.NoError(t, err)
	require.NoError(t, locRepo.CreateSupplierLocation(tCtx))
	require.NoError(t, locRepo.CreateCustomerLocation(tCtx))
	supID, err := locRepo.GetSupplierLocationID(tCtx)
	require.NoError(t, err)
	custID, err := locRepo.GetCustomerLocationID(tCtx)
	require.NoError(t, err)

	svc := &StockPickingService{
		stockLotRepo:      data.NewStockLotRepo(bctx, ec),
		stockMoveLineRepo: data.NewStockMoveLineRepo(bctx, ec),
	}

	tx, err := ec.Client().Tx(tCtx)
	require.NoError(t, err)

	// 1. Inbound with LotAssignment (LOT-EARLY expires sooner, LOT-LATE expires later)
	early := time.Now().AddDate(0, 1, 0)
	late := time.Now().AddDate(0, 6, 0)
	inMove := &inventoryV1.StockMove{
		Id:                    trans.Ptr(int64(1)),
		ProductCode:           trans.Ptr("SKU-LOT"),
		SourceLocationId:      trans.Ptr(supID),
		DestinationLocationId: trans.Ptr(intID),
	}
	require.NoError(t, svc.recordMoveLinesWithLot(tCtx, tx, inMove, 1,
		inventoryV1.StockLocation_SUPPLIER, inventoryV1.StockLocation_INTERNAL, 5, 100,
		&inventoryV1.LotAssignment{LotName: "LOT-EARLY", ExpiryDate: timestamppb.New(early)}))
	require.NoError(t, svc.recordMoveLinesWithLot(tCtx, tx, inMove, 1,
		inventoryV1.StockLocation_SUPPLIER, inventoryV1.StockLocation_INTERNAL, 5, 100,
		&inventoryV1.LotAssignment{LotName: "LOT-LATE", ExpiryDate: timestamppb.New(late)}))
	// Inbound without assignment
	require.NoError(t, svc.recordMoveLinesWithLot(tCtx, tx, inMove, 1,
		inventoryV1.StockLocation_SUPPLIER, inventoryV1.StockLocation_INTERNAL, 3, 100, nil))

	// 2. Outbound with valid LotAssignment
	outMove := &inventoryV1.StockMove{
		Id:                    trans.Ptr(int64(2)),
		ProductCode:           trans.Ptr("SKU-LOT"),
		SourceLocationId:      trans.Ptr(intID),
		DestinationLocationId: trans.Ptr(custID),
	}
	require.NoError(t, svc.recordMoveLinesWithLot(tCtx, tx, outMove, 2,
		inventoryV1.StockLocation_INTERNAL, inventoryV1.StockLocation_CUSTOMER, 2, 100,
		&inventoryV1.LotAssignment{LotName: "LOT-EARLY"}))

	// 3. Outbound with missing lot -> BadRequest
	assert.Error(t, svc.recordMoveLinesWithLot(tCtx, tx, outMove, 2,
		inventoryV1.StockLocation_INTERNAL, inventoryV1.StockLocation_CUSTOMER, 1, 100,
		&inventoryV1.LotAssignment{LotName: "LOT-NONE"}))

	// 4. Outbound with insufficient lot qty -> Conflict
	assert.Error(t, svc.recordMoveLinesWithLot(tCtx, tx, outMove, 2,
		inventoryV1.StockLocation_INTERNAL, inventoryV1.StockLocation_CUSTOMER, 99, 100,
		&inventoryV1.LotAssignment{LotName: "LOT-EARLY"}))

	// 5. Outbound FEFO auto-split across LOT-EARLY (3 left) + LOT-LATE (5 left) + tail (2)
	require.NoError(t, svc.recordMoveLinesWithLot(tCtx, tx, outMove, 2,
		inventoryV1.StockLocation_INTERNAL, inventoryV1.StockLocation_CUSTOMER, 10, 100, nil))

	// 6. Internal transfer leg
	xferMove := &inventoryV1.StockMove{
		Id:                    trans.Ptr(int64(3)),
		ProductCode:           trans.Ptr("SKU-LOT"),
		SourceLocationId:      trans.Ptr(intID),
		DestinationLocationId: trans.Ptr(intID),
	}
	require.NoError(t, svc.recordMoveLinesWithLot(tCtx, tx, xferMove, 3,
		inventoryV1.StockLocation_INTERNAL, inventoryV1.StockLocation_INTERNAL, 1, 100, nil))

	require.NoError(t, tx.Commit())
}
