package data

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	inventoryV1 "go-wind-erp/api/gen/go/inventory/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
	productV1 "go-wind-erp/api/gen/go/product/service/v1"
	"go-wind-erp/app/core/service/internal/data/ent/stocklocation"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestOSS_LotLpProdMenu_Boost(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))

	// ── StockLotRepo ──
	lotRepo := NewStockLotRepo(bctx, ec)
	now := time.Now().UTC().Truncate(time.Second)
	assert.Equal(t, inventoryV1.LotStatus_LOT_NORMAL, DeriveLotStatus(nil, now))
	past := now.Add(-time.Hour)
	assert.Equal(t, inventoryV1.LotStatus_LOT_EXPIRED, DeriveLotStatus(&past, now))
	soon := now.AddDate(0, 0, 5)
	assert.Equal(t, inventoryV1.LotStatus_LOT_EXPIRING, DeriveLotStatus(&soon, now))
	later := now.AddDate(0, 2, 0)
	assert.Equal(t, inventoryV1.LotStatus_LOT_NORMAL, DeriveLotStatus(&later, now))

	_, err := lotRepo.List(tCtx, nil)
	assert.Error(t, err)
	_, err = lotRepo.List(tCtx, &paginationV1.PagingRequest{FilteringType: &paginationV1.PagingRequest_Query{Query: "{bad"}})
	assert.Error(t, err)

	supLoc, err := ec.Client().StockLocation.Create().SetTenantID(1).SetName("S").SetUsage(stocklocation.UsageSupplier).Save(tCtx)
	require.NoError(t, err)
	intLoc, err := ec.Client().StockLocation.Create().SetTenantID(1).SetName("I").SetUsage(stocklocation.UsageInternal).Save(tCtx)
	require.NoError(t, err)

	tx, err := ec.Client().Tx(tCtx)
	require.NoError(t, err)
	missID, err := lotRepo.FindIdTx(tCtx, tx, "SKU-L1", "NOPE")
	require.NoError(t, err)
	assert.Equal(t, int64(0), missID)

	lotID, err := lotRepo.GetOrCreateTx(tCtx, tx, "SKU-L1", "LOT-A", &soon)
	require.NoError(t, err)
	lotID2, err := lotRepo.GetOrCreateTx(tCtx, tx, "SKU-L1", "LOT-A", nil)
	require.NoError(t, err)
	assert.Equal(t, lotID, lotID2)

	foundID, err := lotRepo.FindIdTx(tCtx, tx, "SKU-L1", "LOT-A")
	require.NoError(t, err)
	assert.Equal(t, lotID, foundID)
	require.NoError(t, tx.Commit())

	_, err = ec.Client().StockMoveLine.Create().
		SetTenantID(1).SetLotID(lotID).
		SetSourceLocationID(supLoc.ID).SetDestinationLocationID(intLoc.ID).
		SetExecutedQuantity(12).Save(tCtx)
	require.NoError(t, err)

	tx2, err := ec.Client().Tx(tCtx)
	require.NoError(t, err)
	rem, err := lotRepo.LotRemainingTx(tCtx, tx2, lotID)
	require.NoError(t, err)
	assert.Equal(t, int64(12), rem)
	fefo, err := lotRepo.ListFefoTx(tCtx, tx2, "SKU-L1")
	require.NoError(t, err)
	require.Len(t, fefo, 1)
	require.NoError(t, tx2.Commit())

	listResp, err := lotRepo.List(tCtx, &paginationV1.PagingRequest{
		FilteringType: &paginationV1.PagingRequest_Query{Query: `{"skuCode":"SKU-L1","lotStatus":"LOT_EXPIRING"}`},
	})
	require.NoError(t, err)
	assert.Equal(t, int64(1), listResp.Total)

	// ── LoginPolicyRepo ──
	lpRepo := NewLoginPolicyRepo(bctx, ec)
	_, err = lpRepo.List(tCtx, nil)
	assert.Error(t, err)
	_, err = lpRepo.Get(tCtx, nil)
	assert.Error(t, err)
	assert.Error(t, lpRepo.Create(tCtx, nil))
	assert.Error(t, lpRepo.Update(tCtx, nil))
	assert.Error(t, lpRepo.Delete(tCtx, nil))

	require.NoError(t, lpRepo.Update(tCtx, &authenticationV1.UpdateLoginPolicyRequest{
		Id:           1,
		AllowMissing: trans.Ptr(true),
		Data:         &authenticationV1.LoginPolicy{TargetId: trans.Ptr(int64(1)), Reason: trans.Ptr("r")},
	}))
	lpcnt, err := lpRepo.Count(tCtx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, lpcnt)
	_, err = lpRepo.List(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	_, err = lpRepo.Get(tCtx, &authenticationV1.GetLoginPolicyRequest{QueryBy: &authenticationV1.GetLoginPolicyRequest_Id{Id: 1}})
	require.NoError(t, err)
	require.NoError(t, lpRepo.Update(tCtx, &authenticationV1.UpdateLoginPolicyRequest{
		Id:         1,
		Data:       &authenticationV1.LoginPolicy{Reason: trans.Ptr("r2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"reason"}},
	}))
	require.NoError(t, lpRepo.Delete(tCtx, &authenticationV1.DeleteLoginPolicyRequest{QueryBy: &authenticationV1.DeleteLoginPolicyRequest_Id{Id: 1}}))

	// ── ProductRepo ──
	prodRepo := NewProductRepo(bctx, ec)
	_, err = prodRepo.List(tCtx, nil)
	assert.Error(t, err)
	_, err = prodRepo.Get(tCtx, nil)
	assert.Error(t, err)
	_, err = prodRepo.Create(tCtx, nil)
	assert.Error(t, err)
	_, err = prodRepo.Update(tCtx, nil)
	assert.Error(t, err)
	assert.Error(t, prodRepo.Delete(tCtx, nil))

	_, err = prodRepo.Update(tCtx, &productV1.UpdateProductRequest{
		Id:           33,
		AllowMissing: trans.Ptr(true),
		Data:         &productV1.Product{Id: trans.Ptr(int64(33)), TenantId: trans.Ptr(int64(1)), Code: trans.Ptr("P-33"), Name: trans.Ptr("Prod 33"), Enable: trans.Ptr(true)},
	})
	require.NoError(t, err)
	pcnt, err := prodRepo.Count(tCtx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, pcnt)
	_, err = prodRepo.List(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	_, err = prodRepo.Get(tCtx, &productV1.GetProductRequest{QueryBy: &productV1.GetProductRequest_Id{Id: 33}})
	require.NoError(t, err)
	_, err = prodRepo.Update(tCtx, &productV1.UpdateProductRequest{
		Id:         33,
		Data:       &productV1.Product{Name: trans.Ptr("Prod 33 Upd")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)
	require.NoError(t, prodRepo.Delete(tCtx, &productV1.DeleteProductRequest{QueryBy: &productV1.DeleteProductRequest_Id{Id: 33}}))

	// ── MenuRepo ──
	menuRepo := NewMenuRepo(bctx, ec)
	_, err = menuRepo.List(tCtx, nil, false)
	assert.Error(t, err)
	_, err = menuRepo.Get(tCtx, nil)
	assert.Error(t, err)
	assert.Error(t, menuRepo.Create(tCtx, nil))
	assert.Error(t, menuRepo.Update(tCtx, nil))
	assert.Error(t, menuRepo.Delete(tCtx, nil))

	require.NoError(t, menuRepo.Update(tCtx, &permissionV1.UpdateMenuRequest{
		Id:           1,
		AllowMissing: trans.Ptr(true),
		Data:         &permissionV1.Menu{Id: trans.Ptr(int64(1)), Name: trans.Ptr("Root"), Path: trans.Ptr("/root")},
	}))
	mcnt, err := menuRepo.Count(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Equal(t, 1, mcnt)
	_, err = menuRepo.List(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)}, true)
	require.NoError(t, err)
	_, err = menuRepo.Get(tCtx, &permissionV1.GetMenuRequest{QueryBy: &permissionV1.GetMenuRequest_Id{Id: 1}})
	require.NoError(t, err)
	tree := menuRepo.buildMenuTree([]*permissionV1.Menu{
		{Id: trans.Ptr(int64(1)), ParentId: trans.Ptr(int64(0))},
		{Id: trans.Ptr(int64(2)), ParentId: trans.Ptr(int64(1))},
	}, 0)
	assert.Len(t, tree, 1)
	require.NoError(t, menuRepo.Update(tCtx, &permissionV1.UpdateMenuRequest{
		Id:         1,
		Data:       &permissionV1.Menu{Name: trans.Ptr("Root 2"), Meta: &permissionV1.MenuMeta{Title: trans.Ptr("Title")}},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	}))
	require.NoError(t, menuRepo.Delete(tCtx, &permissionV1.DeleteMenuRequest{QueryBy: &permissionV1.DeleteMenuRequest_Id{Id: 1}}))
}
