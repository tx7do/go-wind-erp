package data

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	dictV1 "go-wind-erp/api/gen/go/dict/service/v1"
	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	inventoryV1 "go-wind-erp/api/gen/go/inventory/service/v1"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestOSS_TenantDictLocationPicking_Boost(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	sysCtx := viewer.WithSystemContext(ctx)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))

	// ── TenantRepo ──
	tenantRepo := NewTenantRepo(bctx, ec)
	t1, err := tenantRepo.Create(sysCtx, &identityV1.Tenant{
		Name:   trans.Ptr("Acme"),
		Code:   trans.Ptr("ACME"),
		Domain: trans.Ptr("acme.example.com"),
	})
	require.NoError(t, err)
	require.NotNil(t, t1)

	cnt, err := tenantRepo.count(sysCtx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, cnt)

	tidByDom, err := tenantRepo.GetTenantIdByDomain(sysCtx, "acme.example.com")
	require.NoError(t, err)
	assert.Equal(t, t1.GetId(), tidByDom)

	missingTid, err := tenantRepo.GetTenantIdByDomain(sysCtx, "nope.example.com")
	require.NoError(t, err)
	assert.Equal(t, int64(0), missingTid)

	tenants, err := tenantRepo.ListTenantsByIds(sysCtx, []int64{t1.GetId()})
	require.NoError(t, err)
	assert.Len(t, tenants, 1)

	emptyTenants, err := tenantRepo.ListTenantsByIds(sysCtx, nil)
	require.NoError(t, err)
	assert.Empty(t, emptyTenants)

	// FinishTx rollback & commit branches
	tx, err := tenantRepo.BeginTx(sysCtx)
	require.NoError(t, err)
	tenantRepo.FinishTx(tx, errors.New("force rollback"))

	tx2, err := tenantRepo.BeginTx(sysCtx)
	require.NoError(t, err)
	tenantRepo.FinishTx(tx2, nil)

	// ── DictTypeRepo & DictEntryRepo ──
	dictEntryRepo := NewDictEntryRepo(bctx, ec, NewDictEntryI18nRepo(bctx, ec))
	dictTypeRepo := NewDictTypeRepo(bctx, ec, dictEntryRepo)

	require.NoError(t, dictTypeRepo.Create(tCtx, &dictV1.CreateDictTypeRequest{
		Data: &dictV1.DictType{
			TypeCode: trans.Ptr("ORDER_STATUS"),
			IsEnabled: trans.Ptr(true),
		},
	}))
	dtCnt, err := dictTypeRepo.count(tCtx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, dtCnt)

	dtList, err := dictTypeRepo.List(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	require.Len(t, dtList.Items, 1)
	dtID := dtList.Items[0].GetId()

	require.NoError(t, dictEntryRepo.Create(tCtx, &dictV1.CreateDictEntryRequest{
		Data: &dictV1.DictEntry{
			TypeId:     trans.Ptr(dtID),
			EntryValue: trans.Ptr("NEW"),
			IsEnabled:  trans.Ptr(true),
		},
	}))
	deList, err := dictEntryRepo.List(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	require.Len(t, deList.Items, 1)
	deID := deList.Items[0].GetId()

	byCode, err := dictEntryRepo.ListByTypeCode(tCtx, &dictV1.ListDictEntryByTypeCodeRequest{
		TypeCode: "ORDER_STATUS",
	})
	require.NoError(t, err)
	assert.NotEmpty(t, byCode.Items)

	require.NoError(t, dictEntryRepo.BatchDelete(tCtx, []int64{deID}))

	tx3, err := ec.Client().Tx(tCtx)
	require.NoError(t, err)
	require.NoError(t, dictEntryRepo.CleanByTypeID(tCtx, tx3, dtID))
	require.NoError(t, tx3.Commit())

	require.NoError(t, dictTypeRepo.BatchDelete(tCtx, []int64{dtID}))

	// ── LocationRepo ──
	locRepo := NewLocationRepo(bctx, ec)
	require.NoError(t, locRepo.CreateSupplierLocation(tCtx))
	require.NoError(t, locRepo.CreateCustomerLocation(tCtx))
	require.NoError(t, locRepo.CreateInventoryLossLocation(tCtx))

	_, err = locRepo.CreateInternalLocation(tCtx, "WH-BOOST")
	require.NoError(t, err)
	gotLocID, err := locRepo.GetLocationID(tCtx, "WH-BOOST")
	require.NoError(t, err)
	assert.Greater(t, gotLocID, int64(0))

	tx4, err := ec.Client().Tx(tCtx)
	require.NoError(t, err)
	usage, err := locRepo.GetUsageTx(tCtx, tx4, gotLocID)
	require.NoError(t, err)
	assert.Equal(t, inventoryV1.StockLocation_INTERNAL, usage)
	require.NoError(t, tx4.Commit())

	_, err = locRepo.GetLocationID(tCtx, "NO-WH")
	assert.Error(t, err)

	// ── StockPickingRepo ──
	pkRepo := NewStockPickingRepo(bctx, ec, NewStockMoveRepo(bctx, ec))
	tx5, err := pkRepo.BeginTx(tCtx)
	require.NoError(t, err)
	pk, err := pkRepo.CreateTx(tCtx, tx5, &inventoryV1.CreateStockPickingRequest{
		Data: &inventoryV1.StockPicking{
			PickingNumber:         trans.Ptr("PK-BOOST-1"),
			PickingType:           inventoryV1.StockPicking_INCOMING.Enum(),
			PartnerCode:           trans.Ptr("SUP-1"),
			SourceLocationId:      trans.Ptr(gotLocID),
			DestinationLocationId: trans.Ptr(gotLocID),
		},
	})
	require.NoError(t, err)
	pkRepo.FinishTx(tx5, nil)

	ok, err := pkRepo.IsExist(tCtx, pk.GetId())
	require.NoError(t, err)
	assert.True(t, ok)

	tx6, err := pkRepo.BeginTx(tCtx)
	require.NoError(t, err)
	pkRepo.FinishTx(tx6, errors.New("rollback test"))

	require.NoError(t, pkRepo.Delete(tCtx, &inventoryV1.DeleteStockPickingRequest{
		QueryBy: &inventoryV1.DeleteStockPickingRequest_Id{Id: pk.GetId()},
	}))
	assert.Error(t, pkRepo.Delete(tCtx, nil))
}
