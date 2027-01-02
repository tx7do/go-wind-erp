package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
	procurementV1 "go-wind-erp/api/gen/go/procurement/service/v1"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestSupplierRepo_FullFlow(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))
	repo := NewSupplierRepo(bctx, ec)

	// Guards
	_, err := repo.List(tCtx, nil)
	assert.Error(t, err)
	_, err = repo.Get(tCtx, nil)
	assert.Error(t, err)
	_, err = repo.Create(tCtx, nil)
	assert.Error(t, err)
	_, err = repo.Update(tCtx, nil)
	assert.Error(t, err)
	assert.Error(t, repo.Delete(tCtx, nil))

	// Update with AllowMissing inserts
	created, err := repo.Update(tCtx, &procurementV1.UpdateSupplierRequest{
		Id:           10,
		AllowMissing: trans.Ptr(true),
		Data: &procurementV1.Supplier{
			Id:       trans.Ptr(int64(10)),
			TenantId: trans.Ptr(int64(1)),
			Code:     trans.Ptr("SUP-10"),
			Name:     trans.Ptr("Supplier 10"),
			Enable:   trans.Ptr(true),
		},
	})
	require.NoError(t, err)
	assert.Equal(t, int64(10), created.GetId())

	ok, err := repo.IsExist(tCtx, 10)
	require.NoError(t, err)
	assert.True(t, ok)

	cnt, err := repo.Count(tCtx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, cnt)

	list, err := repo.List(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	require.Len(t, list.Items, 1)

	got, err := repo.Get(tCtx, &procurementV1.GetSupplierRequest{
		QueryBy: &procurementV1.GetSupplierRequest_Id{Id: 10},
	})
	require.NoError(t, err)
	assert.Equal(t, "Supplier 10", got.GetName())

	_, err = repo.Update(tCtx, &procurementV1.UpdateSupplierRequest{
		Id:         10,
		Data:       &procurementV1.Supplier{Name: trans.Ptr("Supplier 10 Updated")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	require.NoError(t, repo.Delete(tCtx, &procurementV1.DeleteSupplierRequest{
		QueryBy: &procurementV1.DeleteSupplierRequest_Id{Id: 10},
	}))
	ok, err = repo.IsExist(tCtx, 10)
	require.NoError(t, err)
	assert.False(t, ok)
}

func TestRoleMetadataRepo_FullFlow(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))
	repo := NewRoleMetadataRepo(bctx, ec)

	roleID := int64(77)
	exist, err := repo.IsExistByRoleID(tCtx, roleID)
	require.NoError(t, err)
	assert.False(t, exist)

	tx, err := ec.Client().Tx(tCtx)
	require.NoError(t, err)
	require.NoError(t, repo.Create(tCtx, tx, &permissionV1.RoleMetadata{
		TenantId:        trans.Ptr(int64(1)),
		RoleId:          trans.Ptr(roleID),
		IsTemplate:      trans.Ptr(true),
		TemplateVersion: trans.Ptr(int32(1)),
	}))
	require.NoError(t, tx.Commit())

	exist, err = repo.IsExistByRoleID(tCtx, roleID)
	require.NoError(t, err)
	assert.True(t, exist)

	isTpl, err := repo.IsTemplateRole(tCtx, roleID)
	require.NoError(t, err)
	assert.True(t, isTpl)

	got, err := repo.Get(tCtx, roleID)
	require.NoError(t, err)
	assert.Equal(t, roleID, got.GetRoleId())

	tx2, err := ec.Client().Tx(tCtx)
	require.NoError(t, err)
	require.NoError(t, repo.UpgradeTemplateVersion(tCtx, tx2, roleID))
	require.NoError(t, tx2.Commit())

	got, err = repo.Get(tCtx, roleID)
	require.NoError(t, err)
	assert.Equal(t, int32(2), got.GetTemplateVersion())
}

func TestPermissionApiAndMenuRepos_FullFlow(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))

	apiRepo := NewPermissionApiRepo(bctx, ec)
	menuRepo := NewPermissionMenuRepo(bctx, ec)

	permID := int64(50)

	// PermissionApiRepo
	require.NoError(t, apiRepo.AssignApi(tCtx, permID, 1))
	require.NoError(t, apiRepo.AssignApis(tCtx, permID, []int64{1, 2}))
	ids, err := apiRepo.ListApiIDs(tCtx, []int64{permID})
	require.NoError(t, err)
	assert.Len(t, ids, 2)

	tx, err := ec.Client().Tx(tCtx)
	require.NoError(t, err)
	require.NoError(t, apiRepo.CleanByPermissionIDs(tCtx, tx, nil))
	require.NoError(t, apiRepo.CleanApis(tCtx, tx, []int64{permID}))
	require.NoError(t, apiRepo.AssignApisWithTx(tCtx, tx, permID, nil))
	require.NoError(t, apiRepo.AssignApisWithTx(tCtx, tx, permID, []int64{3}))
	require.NoError(t, tx.Commit())

	require.NoError(t, apiRepo.DeleteByPermissionIDs(tCtx, []int64{permID}))
	require.NoError(t, apiRepo.AssignApi(tCtx, permID, 4))
	require.NoError(t, apiRepo.Delete(tCtx, permID))
	require.NoError(t, apiRepo.Truncate(tCtx))

	// PermissionMenuRepo
	require.NoError(t, menuRepo.AssignMenu(tCtx, permID, 1))
	require.NoError(t, menuRepo.AssignMenus(tCtx, permID, []int64{1, 2}))
	mids, err := menuRepo.ListMenuIDs(tCtx, []int64{permID})
	require.NoError(t, err)
	assert.Len(t, mids, 2)

	tx2, err := ec.Client().Tx(tCtx)
	require.NoError(t, err)
	require.NoError(t, menuRepo.CleanByPermissionIDs(tCtx, tx2, nil))
	require.NoError(t, menuRepo.CleanMenus(tCtx, tx2, []int64{permID}))
	require.NoError(t, menuRepo.AssignMenusWithTx(tCtx, tx2, permID, nil))
	require.NoError(t, menuRepo.AssignMenusWithTx(tCtx, tx2, permID, []int64{3}))
	require.NoError(t, tx2.Commit())

	require.NoError(t, menuRepo.DeleteByPermissionIDs(tCtx, []int64{permID}))
	require.NoError(t, menuRepo.AssignMenu(tCtx, permID, 4))
	require.NoError(t, menuRepo.Delete(tCtx, permID))
	require.NoError(t, menuRepo.Truncate(tCtx))
}
