package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/password"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	"go-wind-erp/app/core/service/internal/data"

	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
)

func TestCoreServices_Batch6_RBACAndUsers(t *testing.T) {
	ctx, bctx, ec := newCoreTestEnv(t)

	// Shared RBAC repos
	permApiRepo := data.NewPermissionApiRepo(bctx, ec)
	permMenuRepo := data.NewPermissionMenuRepo(bctx, ec)
	rolePermRepo := data.NewRolePermissionRepo(bctx, ec)
	permRepo := data.NewPermissionRepo(bctx, ec, permApiRepo, permMenuRepo, rolePermRepo)
	permGroupRepo := data.NewPermissionGroupRepo(bctx, ec)
	roleMetaRepo := data.NewRoleMetadataRepo(bctx, ec)
	userRoleRepo := data.NewUserRoleRepo(bctx, ec)
	roleRepo := data.NewRoleRepo(bctx, ec, rolePermRepo, permRepo, roleMetaRepo, userRoleRepo)
	menuRepo := data.NewMenuRepo(bctx, ec)
	apiRepo := data.NewApiRepo(bctx, ec)
	tenantRepo := data.NewTenantRepo(bctx, ec)
	userOrgUnitRepo := data.NewUserOrgUnitRepo(bctx, ec)
	userPosRepo := data.NewUserPositionRepo(bctx, ec)
	memOrgRepo := data.NewMembershipOrgUnitRepo(bctx, ec)
	memPosRepo := data.NewMembershipPositionRepo(bctx, ec)
	memRoleRepo := data.NewMembershipRoleRepo(bctx, ec)
	memRepo := data.NewMembershipRepo(bctx, ec, memRoleRepo, memPosRepo, memOrgRepo)
	userRepo := data.NewUserRepo(bctx, ec, userRoleRepo, userOrgUnitRepo, userPosRepo, memRepo)
	credCrypto, err := password.CreateCrypto("bcrypt")
	require.NoError(t, err)
	credRepo := data.NewUserCredentialRepo(bctx, ec, credCrypto)

	// PermissionService (seeds default permissions!)
	permSvc := NewPermissionService(bctx, permRepo, permGroupRepo, menuRepo, apiRepo, roleRepo)
	perms, err := permSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.NotEmpty(t, perms.Items)
	_, err = permSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = permSvc.Get(ctx, &permissionV1.GetPermissionRequest{QueryBy: &permissionV1.GetPermissionRequest_Id{Id: perms.Items[0].GetId()}})
	require.NoError(t, err)
	_, err = permSvc.Create(ctx, &permissionV1.CreatePermissionRequest{Data: &permissionV1.Permission{Name: trans.Ptr("CustomPerm"), Code: trans.Ptr("custom:read"), Status: permissionV1.Permission_ON.Enum()}})
	require.NoError(t, err)

	// RoleService (seeds default roles!)
	roleSvc := NewRoleService(bctx, roleRepo, tenantRepo, userRoleRepo, userRepo)
	roles, err := roleSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.NotEmpty(t, roles.Items)
	_, err = roleSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = roleSvc.Get(ctx, &permissionV1.GetRoleRequest{QueryBy: &permissionV1.GetRoleRequest_Id{Id: roles.Items[0].GetId()}})
	require.NoError(t, err)

	// Create/Update (with nil UpdateMask!)/Delete custom role
	_, err = roleSvc.Create(ctx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{Name: trans.Ptr("SalesRep"), Code: trans.Ptr("custom:sales"), Status: permissionV1.Role_ON.Enum()},
	})
	require.NoError(t, err)
	rolesAfter, err := roleSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	var customRoleID int64
	for _, r := range rolesAfter.Items {
		if r.GetCode() == "custom:sales" {
			customRoleID = r.GetId()
			break
		}
	}
	require.NotZero(t, customRoleID)
	_, err = roleSvc.Update(ctx, &permissionV1.UpdateRoleRequest{
		Id:   customRoleID,
		Data: &permissionV1.Role{Id: trans.Ptr(customRoleID), Name: trans.Ptr("Sales Rep 2")},
	})
	require.NoError(t, err)
	_, err = roleSvc.Update(ctx, &permissionV1.UpdateRoleRequest{
		Id:         customRoleID,
		Data:       &permissionV1.Role{Id: trans.Ptr(customRoleID), Name: trans.Ptr("Sales Rep 3")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)
	_, err = roleSvc.Delete(ctx, &permissionV1.DeleteRoleRequest{QueryBy: &permissionV1.DeleteRoleRequest_Id{Id: customRoleID}})
	require.NoError(t, err)

	// UserCredentialService
	credSvc := NewUserCredentialService(bctx, credRepo)
	_, err = credSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = credSvc.Get(ctx, &authenticationV1.GetUserCredentialRequest{QueryBy: &authenticationV1.GetUserCredentialRequest_Id{Id: 999}})
	require.Error(t, err)

	// UserService
	userSvc := NewUserService(
		bctx, userRepo, roleRepo, credRepo,
		data.NewPositionRepo(bctx, ec), data.NewOrgUnitRepo(bctx, ec),
		tenantRepo, memRepo, nil, nil, nil, nil,
	)
	users, err := userSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.NotEmpty(t, users.Items)
	uCnt, err := userSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Greater(t, uCnt.GetCount(), int64(0))
	_, err = userSvc.Get(ctx, &identityV1.GetUserRequest{QueryBy: &identityV1.GetUserRequest_Id{Id: users.Items[0].GetId()}})
	require.NoError(t, err)
	_, err = userSvc.UserExists(ctx, &identityV1.UserExistsRequest{QueryBy: &identityV1.UserExistsRequest_Username{Username: users.Items[0].GetUsername()}})
	require.Error(t, err)
	_, err = permSvc.SyncPermissions(ctx, &permissionV1.SyncPermissionsRequest{})
	require.Error(t, err)
}
