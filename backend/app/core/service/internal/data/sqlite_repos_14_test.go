package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"

	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestCoreRepos_RolePermAndMetadata(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))

	// 1. RolePermissionRepo
	rpRepo := NewRolePermissionRepo(bctx, ec)
	tx, err := ec.Client().Tx(tCtx)
	require.NoError(t, err)
	require.NoError(t, rpRepo.AssignPermissions(tCtx, tx, 1, 1, 100, []int64{200, 201}))
	require.NoError(t, tx.Commit())

	pIDs, err := rpRepo.ListPermissionIDs(tCtx, 100)
	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{200, 201}, pIDs)
	_, err = rpRepo.ListPermissionIDsByRoleIDs(tCtx, []int64{100})
	require.NoError(t, err)
	_, err = rpRepo.ListPermissionsByRoleID(tCtx, 100)
	require.NoError(t, err)
	require.NoError(t, rpRepo.RemovePermissions(tCtx, 1, 100, []int64{201}))
	tx, err = ec.Client().Tx(tCtx)
	require.NoError(t, err)
	require.NoError(t, rpRepo.CleanByPermissionIDs(tCtx, tx, []int64{200}))
	require.NoError(t, tx.Commit())

	// 2. PermissionApiRepo
	paRepo := NewPermissionApiRepo(bctx, ec)
	require.NoError(t, paRepo.AssignApis(tCtx, 300, []int64{400, 401}))
	require.NoError(t, paRepo.AssignApi(tCtx, 300, 402))
	aIDs, err := paRepo.ListApiIDs(tCtx, []int64{300})
	require.NoError(t, err)
	assert.Len(t, aIDs, 3)
	require.NoError(t, paRepo.DeleteByPermissionIDs(tCtx, []int64{300}))
	require.NoError(t, paRepo.AssignApi(tCtx, 301, 403))
	require.NoError(t, paRepo.Delete(tCtx, 301))
	require.NoError(t, paRepo.Truncate(tCtx))

	// 3. PermissionMenuRepo
	pmRepo := NewPermissionMenuRepo(bctx, ec)
	require.NoError(t, pmRepo.AssignMenus(tCtx, 300, []int64{500, 501}))
	require.NoError(t, pmRepo.AssignMenu(tCtx, 300, 502))
	mIDs, err := pmRepo.ListMenuIDs(tCtx, []int64{300})
	require.NoError(t, err)
	assert.Len(t, mIDs, 3)
	require.NoError(t, pmRepo.DeleteByPermissionIDs(tCtx, []int64{300}))
	require.NoError(t, pmRepo.AssignMenu(tCtx, 301, 503))
	require.NoError(t, pmRepo.Delete(tCtx, 301))
	require.NoError(t, pmRepo.Truncate(tCtx))

	// 4. RoleMetadataRepo
	rmRepo := NewRoleMetadataRepo(bctx, ec)
	tx, err = ec.Client().Tx(tCtx)
	require.NoError(t, err)
	require.NoError(t, rmRepo.Create(tCtx, tx, &permissionV1.RoleMetadata{
		RoleId:          trans.Ptr(int64(100)),
		IsTemplate:      trans.Ptr(true),
		TemplateVersion: trans.Ptr(int32(1)),
	}))
	require.NoError(t, tx.Commit())
	ok, err := rmRepo.IsExistByRoleID(tCtx, 100)
	require.NoError(t, err)
	assert.True(t, ok)
	isTpl, err := rmRepo.IsTemplateRole(tCtx, 100)
	require.NoError(t, err)
	assert.True(t, isTpl)
	rm, err := rmRepo.Get(tCtx, 100)
	require.NoError(t, err)
	assert.Equal(t, int64(100), rm.GetRoleId())
	tx, err = ec.Client().Tx(tCtx)
	require.NoError(t, err)
	require.NoError(t, rmRepo.UpgradeTemplateVersion(tCtx, tx, 100))
	require.NoError(t, tx.Commit())
}
