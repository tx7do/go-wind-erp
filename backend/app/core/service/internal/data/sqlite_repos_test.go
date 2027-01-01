package data

import (
	"context"
	sqllib "database/sql"
	"os"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	entCrud "github.com/tx7do/go-crud/entgo"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
	sqlite "modernc.org/sqlite"

	"go-wind-erp/app/core/service/internal/data/ent"
	_ "go-wind-erp/app/core/service/internal/data/ent/runtime"

	dictV1 "go-wind-erp/api/gen/go/dict/service/v1"
	inventoryV1 "go-wind-erp/api/gen/go/inventory/service/v1"
	productV1 "go-wind-erp/api/gen/go/product/service/v1"
	salesV1 "go-wind-erp/api/gen/go/sales/service/v1"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func newTestSQLiteEnv(t *testing.T) (context.Context, *bootstrap.Context, *entCrud.EntClient[*ent.Client]) {
	t.Helper()

	connector, err := sqlite.NewConnector("file::memory:?cache=shared&_fk=1")
	require.NoError(t, err)
	db := sqllib.OpenDB(connector)
	db.SetMaxOpenConns(1)
	drv := entsql.OpenDB(dialect.SQLite, db)
	client := ent.NewClient(ent.Driver(drv))
	t.Cleanup(func() { _ = client.Close() })

	ctx := appViewer.NewSystemViewerContext(context.Background())
	require.NoError(t, client.Schema.Create(ctx))

	bctx := bootstrap.NewContextWithParam(nil, nil, nil, log.NewStdLogger(os.Stderr))
	ec := entCrud.NewEntClient(client, drv)
	return ctx, bctx, ec
}

func TestCustomerRepo_CRUD(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	repo := NewCustomerRepo(bctx, ec)

	// Nil guards
	_, err := repo.Create(ctx, nil)
	require.Error(t, err)
	_, err = repo.Update(ctx, nil)
	require.Error(t, err)
	require.Error(t, repo.Delete(ctx, nil))

	created, err := repo.Create(ctx, &salesV1.CreateCustomerRequest{
		Data: &salesV1.Customer{
			Code: trans.Ptr("CUST-01"),
			Name: trans.Ptr("Acme Corp"),
		},
	})
	require.NoError(t, err)
	id := created.GetId()
	assert.Equal(t, "CUST-01", created.GetCode())

	listResp, err := repo.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, listResp.Items, 1)

	got, err := repo.Get(ctx, &salesV1.GetCustomerRequest{QueryBy: &salesV1.GetCustomerRequest_Id{Id: id}})
	require.NoError(t, err)
	assert.Equal(t, "Acme Corp", got.GetName())

	updated, err := repo.Update(ctx, &salesV1.UpdateCustomerRequest{
		Id: id,
		Data: &salesV1.Customer{
			Id:   trans.Ptr(id),
			Name: trans.Ptr("Acme Updated"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)
	assert.Equal(t, "Acme Updated", updated.GetName())

	n, err := repo.Count(ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, n)

	require.NoError(t, repo.Delete(ctx, &salesV1.DeleteCustomerRequest{QueryBy: &salesV1.DeleteCustomerRequest_Id{Id: id}}))
}

func TestWarehouseRepo_CRUD(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	repo := NewWarehouseRepo(bctx, ec)

	created, err := repo.Create(ctx, &inventoryV1.CreateWarehouseRequest{
		Data: &inventoryV1.Warehouse{
			Code: trans.Ptr("WH-01"),
			Name: trans.Ptr("Main Warehouse"),
		},
	})
	require.NoError(t, err)
	id := created.GetId()

	listResp, err := repo.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, listResp.Items, 1)

	got, err := repo.Get(ctx, &inventoryV1.GetWarehouseRequest{QueryBy: &inventoryV1.GetWarehouseRequest_Id{Id: id}})
	require.NoError(t, err)
	assert.Equal(t, "Main Warehouse", got.GetName())

	updated, err := repo.Update(ctx, &inventoryV1.UpdateWarehouseRequest{
		Id: id,
		Data: &inventoryV1.Warehouse{
			Id:   trans.Ptr(id),
			Name: trans.Ptr("Main Warehouse 2"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)
	assert.Equal(t, "Main Warehouse 2", updated.GetName())

	require.NoError(t, repo.Delete(ctx, &inventoryV1.DeleteWarehouseRequest{QueryBy: &inventoryV1.DeleteWarehouseRequest_Id{Id: id}}))
}

func TestProductRepo_CRUD(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	repo := NewProductRepo(bctx, ec)

	created, err := repo.Create(ctx, &productV1.CreateProductRequest{
		Data: &productV1.Product{
			Code: trans.Ptr("SKU-01"),
			Name: trans.Ptr("Widget"),
		},
	})
	require.NoError(t, err)
	id := created.GetId()

	listResp, err := repo.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, listResp.Items, 1)

	got, err := repo.Get(ctx, &productV1.GetProductRequest{QueryBy: &productV1.GetProductRequest_Id{Id: id}})
	require.NoError(t, err)
	assert.Equal(t, "Widget", got.GetName())

	updated, err := repo.Update(ctx, &productV1.UpdateProductRequest{
		Id: id,
		Data: &productV1.Product{
			Id:   trans.Ptr(id),
			Name: trans.Ptr("Widget Pro"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)
	assert.Equal(t, "Widget Pro", updated.GetName())

	require.NoError(t, repo.Delete(ctx, &productV1.DeleteProductRequest{QueryBy: &productV1.DeleteProductRequest_Id{Id: id}}))
}

func TestLanguageRepo_CRUD(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	repo := NewLanguageRepo(bctx, ec)

	err := repo.Create(ctx, &dictV1.CreateLanguageRequest{
		Data: &dictV1.Language{
			LanguageCode: trans.Ptr("zh-CN"),
			LanguageName: trans.Ptr("Simplified Chinese"),
			NativeName:   trans.Ptr("简体中文"),
		},
	})
	require.NoError(t, err)

	listResp, err := repo.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, listResp.Items, 1)
	id := listResp.Items[0].GetId()

	got, err := repo.Get(ctx, &dictV1.GetLanguageRequest{QueryBy: &dictV1.GetLanguageRequest_Id{Id: id}})
	require.NoError(t, err)
	assert.Equal(t, "zh-CN", got.GetLanguageCode())

	err = repo.Update(ctx, &dictV1.UpdateLanguageRequest{
		Id: id,
		Data: &dictV1.Language{
			Id:           trans.Ptr(id),
			LanguageName: trans.Ptr("中文"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"language_name"}},
	})
	require.NoError(t, err)

	require.NoError(t, repo.Delete(ctx, &dictV1.DeleteLanguageRequest{QueryBy: &dictV1.DeleteLanguageRequest_Id{Id: id}}))
}
