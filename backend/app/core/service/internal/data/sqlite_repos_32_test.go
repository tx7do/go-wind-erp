package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	inventoryV1 "go-wind-erp/api/gen/go/inventory/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestCoreRepos_Batch32_Location_Menu(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))

	// 1. LocationRepo
	locRepo := NewLocationRepo(bctx, ec)
	_, err := locRepo.Count(tCtx, nil)
	require.NoError(t, err)
	require.NoError(t, locRepo.CreateSupplierLocation(tCtx))
	require.NoError(t, locRepo.CreateCustomerLocation(tCtx))
	supID, err := locRepo.GetSupplierLocationID(tCtx)
	require.NoError(t, err)
	assert.Greater(t, supID, int64(0))
	custID, err := locRepo.GetCustomerLocationID(tCtx)
	require.NoError(t, err)
	assert.Greater(t, custID, int64(0))

	loc, err := locRepo.Create(tCtx, &inventoryV1.CreateLocationRequest{
		Data: &inventoryV1.StockLocation{
			Name:  trans.Ptr("A-01"),
			Usage: trans.Ptr(inventoryV1.StockLocation_INTERNAL),
		},
	})
	require.NoError(t, err)
	_, err = locRepo.List(tCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	_, err = locRepo.Get(tCtx, &inventoryV1.GetLocationRequest{QueryBy: &inventoryV1.GetLocationRequest_Id{Id: loc.GetId()}})
	require.NoError(t, err)
	_, err = locRepo.Update(tCtx, &inventoryV1.UpdateLocationRequest{
		Id:   loc.GetId(),
		Data: &inventoryV1.StockLocation{Name: trans.Ptr("A-01-Updated")},
	})
	require.NoError(t, err)
	require.NoError(t, locRepo.Delete(tCtx, &inventoryV1.DeleteLocationRequest{QueryBy: &inventoryV1.DeleteLocationRequest_Id{Id: loc.GetId()}}))

	// 2. MenuRepo
	mRepo := NewMenuRepo(bctx, ec)
	require.NoError(t, mRepo.Create(tCtx, &permissionV1.CreateMenuRequest{
		Data: &permissionV1.Menu{
			Id:   trans.Ptr(int64(3201)),
			Name: trans.Ptr("Root32"),
			Path: trans.Ptr("/root32"),
			Meta: &permissionV1.MenuMeta{Title: trans.Ptr("Root Title"), Icon: trans.Ptr("mdi:home")},
		},
	}))
	require.NoError(t, mRepo.Create(tCtx, &permissionV1.CreateMenuRequest{
		Data: &permissionV1.Menu{
			Id:       trans.Ptr(int64(3202)),
			ParentId: trans.Ptr(int64(3201)),
			Name:     trans.Ptr("Child32"),
			Path:     trans.Ptr("/child32"),
		},
	}))
	c, err := mRepo.Count(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Equal(t, 2, c)
	c2, err := mRepo.count(tCtx, nil)
	require.NoError(t, err)
	assert.Equal(t, 2, c2)
	list, err := mRepo.List(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)}, true)
	require.NoError(t, err)
	assert.NotEmpty(t, list.GetItems())
	ok, err := mRepo.IsExist(tCtx, 3201)
	require.NoError(t, err)
	assert.True(t, ok)
	_, err = mRepo.Get(tCtx, &permissionV1.GetMenuRequest{QueryBy: &permissionV1.GetMenuRequest_Id{Id: 3201}})
	require.NoError(t, err)
	require.NoError(t, mRepo.Update(tCtx, &permissionV1.UpdateMenuRequest{
		Id:   3201,
		Data: &permissionV1.Menu{Name: trans.Ptr("Root32-Up"), Meta: &permissionV1.MenuMeta{Title: trans.Ptr("New Title"), Icon: trans.Ptr("mdi:star")}},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	}))
	require.NoError(t, mRepo.Delete(tCtx, &permissionV1.DeleteMenuRequest{QueryBy: &permissionV1.DeleteMenuRequest_Id{Id: 3202}}))
	require.NoError(t, mRepo.Delete(tCtx, &permissionV1.DeleteMenuRequest{QueryBy: &permissionV1.DeleteMenuRequest_Id{Id: 3201}}))
}
