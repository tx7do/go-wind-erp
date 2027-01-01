package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"

	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestCoreRepos_MenuUserRelationsAndMoveLine(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))

	// 1. MenuRepo full CRUD + tree travel
	menuRepo := NewMenuRepo(bctx, ec)
	require.NoError(t, menuRepo.Create(tCtx, &permissionV1.CreateMenuRequest{
		Data: &permissionV1.Menu{
			Name:   trans.Ptr("Root13"),
			Path:   trans.Ptr("/root13"),
			Type:   trans.Ptr(permissionV1.Menu_CATALOG),
			Status: trans.Ptr(permissionV1.Menu_ON),
			Meta:   &permissionV1.MenuMeta{Title: trans.Ptr("根菜单")},
		},
	}))
	ml, err := menuRepo.List(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)}, true)
	require.NoError(t, err)
	require.NotEmpty(t, ml.GetItems())
	rootID := ml.GetItems()[0].GetId()
	require.NoError(t, menuRepo.Create(tCtx, &permissionV1.CreateMenuRequest{
		Data: &permissionV1.Menu{
			ParentId: trans.Ptr(rootID),
			Name:     trans.Ptr("Child13"),
			Path:     trans.Ptr("/root13/child"),
			Type:     trans.Ptr(permissionV1.Menu_MENU),
			Status:   trans.Ptr(permissionV1.Menu_ON),
			Meta:     &permissionV1.MenuMeta{Title: trans.Ptr("子菜单")},
		},
	}))
	_, err = menuRepo.List(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)}, true)
	require.NoError(t, err)
	_, err = menuRepo.List(tCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))}, false)
	require.NoError(t, err)
	ok, err := menuRepo.IsExist(tCtx, rootID)
	require.NoError(t, err)
	assert.True(t, ok)
	_, err = menuRepo.Get(tCtx, &permissionV1.GetMenuRequest{QueryBy: &permissionV1.GetMenuRequest_Id{Id: rootID}})
	require.NoError(t, err)
	_, err = menuRepo.Count(tCtx, nil)
	require.NoError(t, err)
	require.NoError(t, menuRepo.Update(tCtx, &permissionV1.UpdateMenuRequest{
		Id:   rootID,
		Data: &permissionV1.Menu{Name: trans.Ptr("Root13-Up"), Meta: &permissionV1.MenuMeta{Title: trans.Ptr("根菜单改")}},
	}))
	require.NoError(t, menuRepo.Delete(tCtx, &permissionV1.DeleteMenuRequest{QueryBy: &permissionV1.DeleteMenuRequest_Id{Id: rootID}}))

	// 2. UserRoleRepo
	urRepo := NewUserRoleRepo(bctx, ec)
	require.NoError(t, urRepo.AssignRolesToUser(tCtx, 501, []*permissionV1.UserRole{
		{UserId: trans.Ptr(int64(501)), RoleId: trans.Ptr(int64(601))},
		{UserId: trans.Ptr(int64(501)), RoleId: trans.Ptr(int64(602))},
	}))
	rIDs, err := urRepo.ListRoleIDs(tCtx, 501, true)
	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{601, 602}, rIDs)
	_, err = urRepo.ListByUserID(tCtx, 501, true)
	require.NoError(t, err)
	_, err = urRepo.ListUserIDs(tCtx, 601, true)
	require.NoError(t, err)
	_, err = urRepo.ListUserIDsByRoleIDs(tCtx, []int64{601, 602}, true)
	require.NoError(t, err)
	require.NoError(t, urRepo.RemoveRolesFromUser(tCtx, 501, []int64{602}))
	tx, err := ec.Client().Tx(tCtx)
	require.NoError(t, err)
	require.NoError(t, urRepo.CleanRelationsByRoleID(tCtx, tx, 601))
	require.NoError(t, urRepo.CleanRelationsByUserID(tCtx, tx, 501))
	require.NoError(t, tx.Commit())

	// 3. UserOrgUnitRepo & UserPositionRepo
	uoRepo := NewUserOrgUnitRepo(bctx, ec)
	tx, err = ec.Client().Tx(tCtx)
	require.NoError(t, err)
	require.NoError(t, uoRepo.AssignUserOrgUnits(tCtx, tx, 501, []*identityV1.UserOrgUnit{
		{UserId: trans.Ptr(int64(501)), OrgUnitId: trans.Ptr(int64(701))},
	}))
	require.NoError(t, tx.Commit())
	_, err = uoRepo.ListOrgUnitIDs(tCtx, 501, true)
	require.NoError(t, err)
	_, err = uoRepo.ListUserIDs(tCtx, 701, true)
	require.NoError(t, err)
	_, err = uoRepo.ListUserIDsByOrgUnitIDs(tCtx, []int64{701}, true)
	require.NoError(t, err)
	require.NoError(t, uoRepo.RemoveOrgUnitsFromUser(tCtx, 501, []int64{701}))

	upRepo := NewUserPositionRepo(bctx, ec)
	tx, err = ec.Client().Tx(tCtx)
	require.NoError(t, err)
	require.NoError(t, upRepo.AssignUserPositions(tCtx, tx, 501, []*identityV1.UserPosition{
		{UserId: trans.Ptr(int64(501)), PositionId: trans.Ptr(int64(801))},
	}))
	require.NoError(t, tx.Commit())
	_, err = upRepo.ListPositionIDs(tCtx, 501, true)
	require.NoError(t, err)
	_, err = upRepo.ListUserIDs(tCtx, 801, true)
	require.NoError(t, err)
	_, err = upRepo.ListUserIDsByPositionIDs(tCtx, []int64{801}, true)
	require.NoError(t, err)
	require.NoError(t, upRepo.RemovePositionsFromUser(tCtx, 501, []int64{801}))

	// 4. StockMoveLineRepo
	mlRepo := NewStockMoveLineRepo(bctx, ec)
	_, err = mlRepo.CountAll(tCtx)
	require.NoError(t, err)
	_, err = mlRepo.MovementTrend(tCtx)
	require.NoError(t, err)
	_, err = mlRepo.CogsByMonth(tCtx, []int64{1, 2})
	require.NoError(t, err)
}
