package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	dictV1 "go-wind-erp/api/gen/go/dict/service/v1"
	procurementV1 "go-wind-erp/api/gen/go/procurement/service/v1"
)

func TestSupplierRepo_CRUD(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	repo := NewSupplierRepo(bctx, ec)

	created, err := repo.Create(ctx, &procurementV1.CreateSupplierRequest{
		Data: &procurementV1.Supplier{
			Code: trans.Ptr("SUP-01"),
			Name: trans.Ptr("Vendor One"),
		},
	})
	require.NoError(t, err)
	id := created.GetId()

	listResp, err := repo.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, listResp.Items, 1)

	got, err := repo.Get(ctx, &procurementV1.GetSupplierRequest{QueryBy: &procurementV1.GetSupplierRequest_Id{Id: id}})
	require.NoError(t, err)
	assert.Equal(t, "Vendor One", got.GetName())

	updated, err := repo.Update(ctx, &procurementV1.UpdateSupplierRequest{
		Id: id,
		Data: &procurementV1.Supplier{
			Id:   trans.Ptr(id),
			Name: trans.Ptr("Vendor Two"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)
	assert.Equal(t, "Vendor Two", updated.GetName())

	n, err := repo.Count(ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, n)

	require.NoError(t, repo.Delete(ctx, &procurementV1.DeleteSupplierRequest{QueryBy: &procurementV1.DeleteSupplierRequest_Id{Id: id}}))
}

func TestDictTypeAndEntryRepo_CRUD(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	i18nRepo := NewDictEntryI18nRepo(bctx, ec)
	entryRepo := NewDictEntryRepo(bctx, ec, i18nRepo)
	typeRepo := NewDictTypeRepo(bctx, ec, entryRepo)

	// Nil guards & empty list checks (DictType.entries edge is required by schema)
	require.Error(t, typeRepo.Create(ctx, nil))
	require.Error(t, typeRepo.Update(ctx, nil))
	require.Error(t, entryRepo.Create(ctx, nil))
	require.Error(t, entryRepo.Update(ctx, nil))

	types, err := typeRepo.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Empty(t, types.Items)

	_, err = typeRepo.Get(ctx, &dictV1.GetDictTypeRequest{QueryBy: &dictV1.GetDictTypeRequest_Id{Id: 999}})
	require.Error(t, err)

	entries, err := entryRepo.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Empty(t, entries.Items)

	_, err = entryRepo.Get(ctx, &dictV1.GetDictEntryRequest{QueryBy: &dictV1.GetDictEntryRequest_Id{Id: 999}})
	require.Error(t, err)

	require.Error(t, entryRepo.Delete(ctx, 999))
	require.Error(t, typeRepo.Delete(ctx, 999))
}
