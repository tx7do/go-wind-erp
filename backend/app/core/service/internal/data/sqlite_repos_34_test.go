package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"

	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	inventoryV1 "go-wind-erp/api/gen/go/inventory/service/v1"
	productV1 "go-wind-erp/api/gen/go/product/service/v1"
	storageV1 "go-wind-erp/api/gen/go/storage/service/v1"
	taskV1 "go-wind-erp/api/gen/go/task/service/v1"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestCoreRepos_Batch34_File_WH_Product_Task(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))

	// 1. FileRepo
	fRepo := NewFileRepo(bctx, ec)
	assert.NotEmpty(t, fRepo.formatSize(0))
	assert.NotEmpty(t, fRepo.formatSize(2048))
	assert.NotEmpty(t, fRepo.formatSize(2*1024*1024))
	f, err := fRepo.Create(tCtx, &storageV1.CreateFileRequest{
		Data: &storageV1.File{
			FileName:     trans.Ptr("a.txt"),
			SaveFileName: trans.Ptr("save-a.txt"),
			BucketName:   trans.Ptr("docs"),
			Size:         trans.Ptr(uint64(100)),
		},
	})
	require.NoError(t, err)
	fc, err := fRepo.Count(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Equal(t, 1, fc)
	fc2, err := fRepo.count(tCtx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, fc2)
	_, err = fRepo.List(tCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	ok, err := fRepo.IsExist(tCtx, f.GetId())
	require.NoError(t, err)
	assert.True(t, ok)
	_, err = fRepo.Get(tCtx, &storageV1.GetFileRequest{QueryBy: &storageV1.GetFileRequest_Id{Id: f.GetId()}})
	require.NoError(t, err)
	require.NoError(t, fRepo.Update(tCtx, &storageV1.UpdateFileRequest{
		Id:   f.GetId(),
		Data: &storageV1.File{FileName: trans.Ptr("b.txt")},
	}))
	require.NoError(t, fRepo.Delete(tCtx, &storageV1.DeleteFileRequest{QueryBy: &storageV1.DeleteFileRequest_Id{Id: f.GetId()}}))

	// 2. WarehouseRepo
	whRepo := NewWarehouseRepo(bctx, ec)
	wh, err := whRepo.Create(tCtx, &inventoryV1.CreateWarehouseRequest{
		Data: &inventoryV1.Warehouse{Code: trans.Ptr("WH-34"), Name: trans.Ptr("34号仓")},
	})
	require.NoError(t, err)
	_, err = whRepo.Count(tCtx, nil)
	require.NoError(t, err)
	_, err = whRepo.List(tCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	ok, err = whRepo.IsExist(tCtx, wh.GetId())
	require.NoError(t, err)
	assert.True(t, ok)
	_, err = whRepo.Get(tCtx, &inventoryV1.GetWarehouseRequest{QueryBy: &inventoryV1.GetWarehouseRequest_Id{Id: wh.GetId()}})
	require.NoError(t, err)
	_, err = whRepo.Update(tCtx, &inventoryV1.UpdateWarehouseRequest{
		Id:   wh.GetId(),
		Data: &inventoryV1.Warehouse{Name: trans.Ptr("34号仓-新")},
	})
	require.NoError(t, err)
	require.NoError(t, whRepo.Delete(tCtx, &inventoryV1.DeleteWarehouseRequest{QueryBy: &inventoryV1.DeleteWarehouseRequest_Id{Id: wh.GetId()}}))

	// 3. ProductRepo
	pRepo := NewProductRepo(bctx, ec)
	prod, err := pRepo.Create(tCtx, &productV1.CreateProductRequest{
		Data: &productV1.Product{Code: trans.Ptr("SKU-34"), Name: trans.Ptr("商品34")},
	})
	require.NoError(t, err)
	_, err = pRepo.Count(tCtx, nil)
	require.NoError(t, err)
	_, err = pRepo.List(tCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	ok, err = pRepo.IsExist(tCtx, prod.GetId())
	require.NoError(t, err)
	assert.True(t, ok)
	_, err = pRepo.Get(tCtx, &productV1.GetProductRequest{QueryBy: &productV1.GetProductRequest_Id{Id: prod.GetId()}})
	require.NoError(t, err)
	_, err = pRepo.Update(tCtx, &productV1.UpdateProductRequest{
		Id:   prod.GetId(),
		Data: &productV1.Product{Name: trans.Ptr("商品34-新")},
	})
	require.NoError(t, err)
	require.NoError(t, pRepo.Delete(tCtx, &productV1.DeleteProductRequest{QueryBy: &productV1.DeleteProductRequest_Id{Id: prod.GetId()}}))

	// 4. TaskRepo
	tRepo := NewTaskRepo(bctx, ec)
	tsk, err := tRepo.Create(tCtx, &taskV1.CreateTaskRequest{
		Data: &taskV1.Task{TypeName: trans.Ptr("backup:daily"), CronSpec: trans.Ptr("0 0 * * *")},
	})
	require.NoError(t, err)
	_, err = tRepo.Count(tCtx, nil)
	require.NoError(t, err)
	_, err = tRepo.List(tCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	ok, err = tRepo.IsExist(tCtx, tsk.GetId())
	require.NoError(t, err)
	assert.True(t, ok)
	_, err = tRepo.Get(tCtx, &taskV1.GetTaskRequest{QueryBy: &taskV1.GetTaskRequest_Id{Id: tsk.GetId()}})
	require.NoError(t, err)
	_, err = tRepo.Update(tCtx, &taskV1.UpdateTaskRequest{
		Id:   tsk.GetId(),
		Data: &taskV1.Task{CronSpec: trans.Ptr("0 1 * * *")},
	})
	require.NoError(t, err)
	require.NoError(t, tRepo.Delete(tCtx, &taskV1.DeleteTaskRequest{QueryBy: &taskV1.DeleteTaskRequest_Id{Id: tsk.GetId()}}))
}
