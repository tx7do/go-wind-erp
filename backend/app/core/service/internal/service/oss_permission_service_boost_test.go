package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"

	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
	"go-wind-erp/app/core/service/internal/data"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestOSS_PermissionService_Boost(t *testing.T) {
	ctx, bctx, ec := newCoreTestEnv(t)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))

	permApiRepo := data.NewPermissionApiRepo(bctx, ec)
	permMenuRepo := data.NewPermissionMenuRepo(bctx, ec)
	rolePermRepo := data.NewRolePermissionRepo(bctx, ec)
	roleMetaRepo := data.NewRoleMetadataRepo(bctx, ec)
	userRoleRepo := data.NewUserRoleRepo(bctx, ec)

	permRepo := data.NewPermissionRepo(bctx, ec, permApiRepo, permMenuRepo, rolePermRepo)
	pgRepo := data.NewPermissionGroupRepo(bctx, ec)
	menuRepo := data.NewMenuRepo(bctx, ec)
	apiRepo := data.NewApiRepo(bctx, ec)
	roleRepo := data.NewRoleRepo(bctx, ec, rolePermRepo, permRepo, roleMetaRepo, userRoleRepo)

	svc := NewPermissionService(bctx, permRepo, pgRepo, menuRepo, apiRepo, roleRepo)

	// Seed an enabled API so appendAPis exercises matching & unmatched paths
	require.NoError(t, apiRepo.Create(tCtx, &permissionV1.CreateApiRequest{
		Data: &permissionV1.Api{
			Operation: trans.Ptr("ListOrders"),
			Path:      trans.Ptr("/admin/v1/orders"),
			Method:    trans.Ptr("GET"),
			Module:    trans.Ptr("sales"),
			Status:    trans.Ptr(permissionV1.Api_ON),
		},
	}))
	require.NoError(t, apiRepo.Create(tCtx, &permissionV1.CreateApiRequest{
		Data: &permissionV1.Api{
			Operation: trans.Ptr("ListItems"),
			Path:      trans.Ptr("/admin/v1/items"),
			Method:    trans.Ptr("GET"),
			Module:    trans.Ptr("inventory"),
			Status:    trans.Ptr(permissionV1.Api_ON),
		},
	}))

	// SyncPermissions guards
	_, err := svc.SyncPermissions(tCtx, nil)
	assert.Error(t, err)

	// SyncPermissions full run
	_, err = svc.SyncPermissions(tCtx, &permissionV1.SyncPermissionsRequest{
		PermissionGroups: []*permissionV1.PermissionGroup{
			{Name: trans.Ptr("Sales"), Module: trans.Ptr("sales"), Status: trans.Ptr(permissionV1.PermissionGroup_ON)},
		},
		Permissions: []*permissionV1.Permission{
			{Name: trans.Ptr("Orders Read"), Code: trans.Ptr("sales:orders:get"), Status: trans.Ptr(permissionV1.Permission_ON)},
		},
	})
	require.NoError(t, err)

	// ListPermissionResources guards
	_, err = svc.ListPermissionResources(tCtx, nil)
	assert.Error(t, err)
	_, err = svc.ListPermissionResources(tCtx, &permissionV1.ListPermissionResourcesRequest{})
	assert.Error(t, err)

	// ListPermissionCodesByIds
	codesResp, err := svc.ListPermissionCodesByIds(tCtx, &permissionV1.ListPermissionCodesByIdsRequest{
		PermissionIds: []int64{1},
	})
	require.NoError(t, err)
	assert.NotNil(t, codesResp)
}
