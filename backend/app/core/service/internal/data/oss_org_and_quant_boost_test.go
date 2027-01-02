package data

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	inventoryV1 "go-wind-erp/api/gen/go/inventory/service/v1"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestOSS_OrgUnitAndStockQuant_Boost(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))

	// ── OrgUnitRepo ──
	orgRepo := NewOrgUnitRepo(bctx, ec)
	_, err := orgRepo.List(tCtx, nil)
	assert.Error(t, err)
	_, err = orgRepo.Get(tCtx, nil)
	assert.Error(t, err)
	assert.Error(t, orgRepo.Create(tCtx, nil))
	assert.Error(t, orgRepo.Update(tCtx, nil))
	assert.Error(t, orgRepo.Delete(tCtx, nil))

	require.NoError(t, orgRepo.Create(tCtx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{
			Id:        trans.Ptr(int64(10)),
			TenantId:  trans.Ptr(int64(1)),
			Name:      trans.Ptr("HQ"),
			SortOrder: trans.Ptr(uint32(1)),
		},
	}))

	require.NoError(t, orgRepo.Create(tCtx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{
			Id:        trans.Ptr(int64(11)),
			TenantId:  trans.Ptr(int64(1)),
			Name:      trans.Ptr("Sales"),
			ParentId:  trans.Ptr(int64(10)),
			SortOrder: trans.Ptr(uint32(2)),
		},
	}))

	cnt, err := orgRepo.Count(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Equal(t, 2, cnt)

	tree, err := orgRepo.List(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Equal(t, int64(2), tree.Total)
	assert.NotEmpty(t, tree.Items)

	got, err := orgRepo.Get(tCtx, &identityV1.GetOrgUnitRequest{QueryBy: &identityV1.GetOrgUnitRequest_Id{Id: 10}})
	require.NoError(t, err)
	assert.Equal(t, "HQ", got.GetName())

	require.NoError(t, orgRepo.Update(tCtx, &identityV1.UpdateOrgUnitRequest{
		Id:         10,
		Data:       &identityV1.OrgUnit{Name: trans.Ptr("HQ Updated")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	}))

	// ── StockQuantRepo ──
	sqRepo := NewStockQuantRepo(bctx, ec)
	_, err = sqRepo.List(tCtx, nil)
	assert.Error(t, err)
	_, err = sqRepo.Get(tCtx, nil)
	assert.Error(t, err)

	sqRepo.FinishTx(nil, nil)
	tx, err := sqRepo.BeginTx(tCtx)
	require.NoError(t, err)
	sqRepo.FinishTx(tx, errors.New("rollback test"))

	require.NoError(t, sqRepo.EnsureForLocation(tCtx, 10, "SKU-SQ1"))
	require.NoError(t, sqRepo.EnsureForLocation(tCtx, 10, "SKU-SQ1")) // idempotent

	q, err := sqRepo.FindByLocationProduct(tCtx, 10, "SKU-SQ1")
	require.NoError(t, err)
	assert.Equal(t, "SKU-SQ1", q.GetProductCode())

	_, err = sqRepo.FindByLocationProduct(tCtx, 999, "NOPE")
	assert.Error(t, err)

	tx2, err := sqRepo.BeginTx(tCtx)
	require.NoError(t, err)
	qTx, err := sqRepo.FindByLocationProductTx(tCtx, tx2, 10, "SKU-SQ1")
	require.NoError(t, err)
	assert.Equal(t, q.GetId(), qTx.GetId())
	_, err = sqRepo.FindByLocationProductTx(tCtx, tx2, 999, "NOPE")
	assert.Error(t, err)
	sqRepo.FinishTx(tx2, nil)

	ok, err := sqRepo.IsExist(tCtx, q.GetId())
	require.NoError(t, err)
	assert.True(t, ok)

	sqCnt, err := sqRepo.Count(tCtx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, sqCnt)

	sqList, err := sqRepo.List(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Len(t, sqList.Items, 1)

	sqGot, err := sqRepo.Get(tCtx, &inventoryV1.GetStockQuantRequest{QueryBy: &inventoryV1.GetStockQuantRequest_Id{Id: q.GetId()}})
	require.NoError(t, err)
	assert.Equal(t, q.GetId(), sqGot.GetId())

	_, err = sqRepo.ApplyDelta(tCtx, q.GetId(), 50)
	require.NoError(t, err)
	_, err = sqRepo.ApplyDelta(tCtx, q.GetId(), -100) // insufficient stock
	assert.Error(t, err)
}
