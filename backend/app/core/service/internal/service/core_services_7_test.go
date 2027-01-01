package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/password"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	"go-wind-erp/app/core/service/internal/data"
	"go-wind-erp/pkg/constants"
	appViewer "go-wind-erp/pkg/entgo/viewer"

	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
)

func TestCoreServices_Batch7_TenantAndUserLifecycle(t *testing.T) {
	ctx, bctx, ec := newCoreTestEnv(t)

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
	locRepo := data.NewLocationRepo(bctx, ec)
	whSvc := NewWarehouseService(bctx, data.NewWarehouseRepo(bctx, ec), locRepo)
	prodSvc := NewProductService(bctx, data.NewProductRepo(bctx, ec))
	supSvc := NewSupplierService(bctx, data.NewSupplierRepo(bctx, ec))
	custSvc := NewCustomerService(bctx, data.NewCustomerRepo(bctx, ec))

	// Seed roles & permissions & default admin user
	permSvc := NewPermissionService(bctx, permRepo, permGroupRepo, menuRepo, apiRepo, roleRepo)
	roleSvc := NewRoleService(bctx, roleRepo, tenantRepo, userRoleRepo, userRepo)
	userSvc := NewUserService(
		bctx, userRepo, roleRepo, credRepo,
		data.NewPositionRepo(bctx, ec), data.NewOrgUnitRepo(bctx, ec),
		tenantRepo, memRepo, nil, nil, nil, nil,
	)

	// PermissionService Update & Delete custom permission
	_, err = permSvc.Create(ctx, &permissionV1.CreatePermissionRequest{
		Data: &permissionV1.Permission{Name: trans.Ptr("TempPerm"), Code: trans.Ptr("temp:op"), Status: permissionV1.Permission_ON.Enum()},
	})
	require.NoError(t, err)
	pList, err := permSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	var tempPermID int64
	for _, p := range pList.Items {
		if p.GetCode() == "temp:op" {
			tempPermID = p.GetId()
			break
		}
	}
	require.NotZero(t, tempPermID)
	_, err = permSvc.Update(ctx, &permissionV1.UpdatePermissionRequest{
		Id:         tempPermID,
		Data:       &permissionV1.Permission{Id: trans.Ptr(tempPermID), Name: trans.Ptr("TempPerm2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)
	_, err = permSvc.Delete(ctx, &permissionV1.DeletePermissionRequest{QueryBy: &permissionV1.DeletePermissionRequest_Id{Id: tempPermID}})
	require.NoError(t, err)

	// RoleService reserved code guard
	_, err = roleSvc.Create(ctx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{Name: trans.Ptr("Evil"), Code: trans.Ptr(constants.PlatformAdminRoleCode), Status: permissionV1.Role_ON.Enum()},
	})
	require.Error(t, err)

	// TenantService full CRUD + domain lookup
	tSvc := NewTenantService(bctx, tenantRepo, userRepo, credRepo, roleRepo, locRepo, whSvc, prodSvc, supSvc, custSvc)
	createdT, err := tSvc.Create(ctx, &identityV1.CreateTenantRequest{
		Data: &identityV1.Tenant{Name: trans.Ptr("TenantOne"), Code: trans.Ptr("t-one"), Domain: trans.Ptr("one.example.com")},
	})
	require.NoError(t, err)
	tID := createdT.GetId()

	tList, err := tSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, tList.Items, 1)
	tCnt, err := tSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, int64(1), tCnt.GetCount())
	_, err = tSvc.Get(ctx, &identityV1.GetTenantRequest{QueryBy: &identityV1.GetTenantRequest_Id{Id: tID}})
	require.NoError(t, err)
	existResp, err := tSvc.TenantExists(ctx, &identityV1.TenantExistsRequest{Code: "t-one", Name: "TenantOne"})
	require.NoError(t, err)
	assert.True(t, existResp.GetExist())
	domResp, err := tSvc.ResolveTenantByDomain(ctx, &identityV1.ResolveTenantByDomainRequest{Domain: "one.example.com"})
	require.NoError(t, err)
	assert.Equal(t, tID, domResp.GetTenantId())
	_, err = tSvc.Update(ctx, &identityV1.UpdateTenantRequest{
		Id:         tID,
		Data:       &identityV1.Tenant{Id: trans.Ptr(tID), Name: trans.Ptr("TenantOneV2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	// CreateTenantWithAdminUser
	_, err = tSvc.CreateTenantWithAdminUser(ctx, &identityV1.CreateTenantWithAdminUserRequest{
		Tenant: &identityV1.Tenant{Name: trans.Ptr("TenantTwo"), Code: trans.Ptr("t-two")},
		User:   &identityV1.User{Username: trans.Ptr("t2admin"), Realname: trans.Ptr("Admin Two")},
		Password: "Password123!",
	})
	require.NoError(t, err)

	// UserService Create / Update / EditUserPassword / UserExists (with tenant viewer) / Delete
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, tID, 0, "", 0))
	createdU, err := userSvc.Create(tCtx, &identityV1.CreateUserRequest{
		Data:     &identityV1.User{Username: trans.Ptr("alice"), Realname: trans.Ptr("Alice"), TenantId: trans.Ptr(tID)},
		Password: trans.Ptr("Pass1234!"),
	})
	require.NoError(t, err)
	uID := createdU.GetId()

	uExist, err := userSvc.UserExists(tCtx, &identityV1.UserExistsRequest{QueryBy: &identityV1.UserExistsRequest_Username{Username: "alice"}})
	require.NoError(t, err)
	assert.True(t, uExist.GetExist())

	_, err = userSvc.Update(tCtx, &identityV1.UpdateUserRequest{
		Id:         uID,
		Data:       &identityV1.User{Id: trans.Ptr(uID), Realname: trans.Ptr("Alice Smith")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"realname"}},
	})
	require.NoError(t, err)

	_, err = userSvc.EditUserPassword(tCtx, &identityV1.EditUserPasswordRequest{UserId: uID, NewPassword: "NewPassword1!"})
	require.NoError(t, err)

	_, err = userSvc.Delete(tCtx, &identityV1.DeleteUserRequest{QueryBy: &identityV1.DeleteUserRequest_Id{Id: uID}})
	require.NoError(t, err)

	// Tenant Delete
	_, err = tSvc.Delete(ctx, &identityV1.DeleteTenantRequest{QueryBy: &identityV1.DeleteTenantRequest_Id{Id: tID}})
	require.NoError(t, err)
}
