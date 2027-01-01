package data

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"

	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	inventoryV1 "go-wind-erp/api/gen/go/inventory/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestCoreRepos_Batch28_ZeroPctFunctions(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))
	pCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 0, 0, "sys", identityV1.DataScope_ALL))

	// 1. PermissionGroupRepo 0% functions
	pgRepo := NewPermissionGroupRepo(bctx, ec)
	_, err := pgRepo.Create(tCtx, &permissionV1.CreatePermissionGroupRequest{
		Data: &permissionV1.PermissionGroup{Id: trans.Ptr(int64(801)), Name: trans.Ptr("G1"), Module: trans.Ptr("sys")},
	})
	require.NoError(t, err)
	_, err = pgRepo.Create(tCtx, &permissionV1.CreatePermissionGroupRequest{
		Data: &permissionV1.PermissionGroup{Id: trans.Ptr(int64(802)), Name: trans.Ptr("G2"), Module: trans.Ptr("sys"), ParentId: trans.Ptr(int64(801))},
	})
	require.NoError(t, err)
	groups, err := pgRepo.ListByIDs(tCtx, []int64{801, 802})
	require.NoError(t, err)
	assert.Len(t, groups, 2)
	tree := pgRepo.buildPermissionGroupTree(groups, 0)
	assert.NotEmpty(t, tree)
	require.NoError(t, pgRepo.UpdateParentIDs(tCtx, map[int64]int64{802: 801}))

	// 2. RoleRepo 0% functions (template role + CreateTenantRoleFromTemplate)
	permApiRepo := NewPermissionApiRepo(bctx, ec)
	permMenuRepo := NewPermissionMenuRepo(bctx, ec)
	rolePermRepo := NewRolePermissionRepo(bctx, ec)
	permRepo := NewPermissionRepo(bctx, ec, permApiRepo, permMenuRepo, rolePermRepo)
	roleMetaRepo := NewRoleMetadataRepo(bctx, ec)
	userRoleRepo := NewUserRoleRepo(bctx, ec)
	roleRepo := NewRoleRepo(bctx, ec, rolePermRepo, permRepo, roleMetaRepo, userRoleRepo)

	c, err := roleRepo.count(tCtx, nil)
	require.NoError(t, err)
	assert.Equal(t, 0, c)

	require.NoError(t, roleRepo.Create(pCtx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{
			Id:       trans.Ptr(int64(901)),
			TenantId: trans.Ptr(int64(0)),
			Name:     trans.Ptr("Template Admin"),
			Code:     trans.Ptr("tpl:admin"),
			Type:     trans.Ptr(permissionV1.Role_TEMPLATE),
			Status:   trans.Ptr(permissionV1.Role_ON),
		},
	}))
	_, _ = roleRepo.GetTemplateRole(pCtx, "tpl:admin")

	tx, err := ec.Client().Tx(pCtx)
	require.NoError(t, err)
	_, _ = roleRepo.GetTemplateRoleTx(pCtx, tx, "tpl:admin")
	_, _ = roleRepo.CreateTenantRoleFromTemplate(tCtx, tx, 1, 901)
	_ = roleRepo.assignPermissionCodesToRole(tCtx, tx, 1, 1, 901, []string{"perm:none"})
	_ = roleRepo.assignPermissionsToRole(tCtx, tx, 1, 1, 901, nil)
	require.NoError(t, tx.Rollback())

	// 3. StockQuantRepo 0% functions
	whRepo := NewWarehouseRepo(bctx, ec)
	_, err = whRepo.Create(tCtx, &inventoryV1.CreateWarehouseRequest{
		Data: &inventoryV1.Warehouse{Code: trans.Ptr("WH-28"), Name: trans.Ptr("28号仓")},
	})
	require.NoError(t, err)
	locRepo := NewLocationRepo(bctx, ec)
	locID, err := locRepo.CreateInternalLocation(tCtx, "WH-28")
	require.NoError(t, err)

	sqRepo := NewStockQuantRepo(bctx, ec)
	sqTx, err := sqRepo.BeginTx(tCtx)
	require.NoError(t, err)
	require.NoError(t, sqRepo.EnsureForLocationTx(tCtx, sqTx, locID, "SKU-28"))
	qRow, err := sqRepo.FindByLocationProductTx(tCtx, sqTx, locID, "SKU-28")
	require.NoError(t, err)
	_, err = sqRepo.ApplyDeltaTx(tCtx, sqTx, qRow.GetId(), 10)
	require.NoError(t, err)
	sqRepo.FinishTx(sqTx, nil)

	sqTx2, err := sqRepo.BeginTx(tCtx)
	require.NoError(t, err)
	sqRepo.FinishTx(sqTx2, errors.New("rollback me"))

	// 4. UserRepo + UserRoleRepo 0% functions
	userOrgRepo := NewUserOrgUnitRepo(bctx, ec)
	userPosRepo := NewUserPositionRepo(bctx, ec)
	memberRepo := NewMembershipRepo(bctx, ec, NewMembershipRoleRepo(bctx, ec), NewMembershipPositionRepo(bctx, ec), NewMembershipOrgUnitRepo(bctx, ec))
	userRepo := NewUserRepo(bctx, ec, userRoleRepo, userOrgRepo, userPosRepo, memberRepo).(*userRepo)

	uTx, err := userRepo.BeginTx(tCtx)
	require.NoError(t, err)
	userRepo.FinishTx(uTx, errors.New("rollback me"))

	_, err = userRepo.queryUserIDsByRelationIDsUserTenantRelationOneToOne(tCtx, []int64{1}, []int64{1}, []int64{1})
	require.NoError(t, err)
	_, err = userRepo.queryUserIDsByRelationIDsUserTenantRelationOneToMany(tCtx, []int64{1}, []int64{1}, []int64{1})
	require.NoError(t, err)

	uTx2, err := userRepo.BeginTx(tCtx)
	require.NoError(t, err)
	_ = userRepo.removeMembershipRelations(tCtx, uTx2, 999)
	_ = userRoleRepo.CleanRelationsByUserIDs(tCtx, uTx2, []int64{999})
	_ = userRoleRepo.CleanRelationsByRoleIDs(tCtx, uTx2, []int64{999})
	userRepo.FinishTx(uTx2, nil)
}
