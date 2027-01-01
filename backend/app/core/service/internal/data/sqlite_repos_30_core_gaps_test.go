package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestCoreRepos_Batch30_User_Perm_Role_Cred_Gaps(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))

	// 1. UserRepo remaining branches
	userRoleRepo := NewUserRoleRepo(bctx, ec)
	userOrgRepo := NewUserOrgUnitRepo(bctx, ec)
	userPosRepo := NewUserPositionRepo(bctx, ec)
	memberRepo := NewMembershipRepo(bctx, ec, NewMembershipRoleRepo(bctx, ec), NewMembershipPositionRepo(bctx, ec), NewMembershipOrgUnitRepo(bctx, ec))
	userRepo := NewUserRepo(bctx, ec, userRoleRepo, userOrgRepo, userPosRepo, memberRepo)

	assert.Error(t, userRepo.Update(tCtx, nil))
	// AllowMissing creates user
	require.NoError(t, userRepo.Update(tCtx, &identityV1.UpdateUserRequest{
		Id:           1001,
		AllowMissing: trans.Ptr(true),
		Data: &identityV1.User{
			Id:       trans.Ptr(int64(1001)),
			Username: trans.Ptr("u30_missing"),
			Nickname: trans.Ptr("U30"),
			Status:   trans.Ptr(identityV1.User_NORMAL),
			RoleIds:  []int64{10},
		},
	}))
	// Update with UpdateMask blacklisting protected fields
	require.NoError(t, userRepo.Update(tCtx, &identityV1.UpdateUserRequest{
		Id: 1001,
		Data: &identityV1.User{
			Nickname:    trans.Ptr("U30-New"),
			RoleIds:     []int64{10, 11},
			OrgUnitIds:  []int64{20},
			PositionIds: []int64{30},
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"nickname", "role_ids", "status", "locked_until"}},
	}))
	// List with paging & filter
	ul, err := userRepo.List(tCtx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
		FilteringType: &paginationV1.PagingRequest_FilterExpr{
			FilterExpr: &paginationV1.FilterExpr{
				Type: paginationV1.ExprType_AND,
				Conditions: []*paginationV1.FilterCondition{
					{Field: "role_ids", Op: paginationV1.Operator_IN, Values: []string{"10"}},
				},
			},
		},
	})
	require.NoError(t, err)
	assert.NotNil(t, ul)
	// Delete by username
	require.NoError(t, userRepo.Delete(tCtx, &identityV1.DeleteUserRequest{
		QueryBy: &identityV1.DeleteUserRequest_Username{Username: "u30_missing"},
	}))

	// 2. PermissionRepo remaining branches
	permApiRepo := NewPermissionApiRepo(bctx, ec)
	permMenuRepo := NewPermissionMenuRepo(bctx, ec)
	rolePermRepo := NewRolePermissionRepo(bctx, ec)
	permRepo := NewPermissionRepo(bctx, ec, permApiRepo, permMenuRepo, rolePermRepo)

	_, err = permRepo.List(tCtx, nil, nil)
	assert.Error(t, err)
	_, err = permRepo.Get(tCtx, nil)
	assert.Error(t, err)
	assert.Error(t, permRepo.Create(tCtx, nil))
	assert.Error(t, permRepo.Update(tCtx, nil))
	assert.Error(t, permRepo.Delete(tCtx, nil))

	require.NoError(t, permRepo.Create(tCtx, &permissionV1.CreatePermissionRequest{
		Data: &permissionV1.Permission{
			Id:      trans.Ptr(int64(1101)),
			Name:    trans.Ptr("P30"),
			Code:    trans.Ptr("p:30"),
			GroupId: trans.Ptr(int64(50)),
			Status:  trans.Ptr(permissionV1.Permission_ON),
			ApiIds:  []int64{1, 2},
			MenuIds: []int64{3},
		},
	}))
	_, err = permRepo.Count(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	_, _ = permRepo.List(tCtx, &paginationV1.PagingRequest{
		Page:      trans.Ptr(uint32(1)),
		PageSize:  trans.Ptr(uint32(10)),
		FieldMask: &fieldmaskpb.FieldMask{Paths: []string{"id", "name", "menu_id", "api_id"}},
	}, []int64{1101})
	ok, err := permRepo.IsExist(tCtx, 1101)
	require.NoError(t, err)
	assert.True(t, ok)
	_, err = permRepo.Get(tCtx, &permissionV1.GetPermissionRequest{QueryBy: &permissionV1.GetPermissionRequest_Id{Id: 1101}})
	require.NoError(t, err)
	_, err = permRepo.Get(tCtx, &permissionV1.GetPermissionRequest{QueryBy: &permissionV1.GetPermissionRequest_Code{Code: "p:30"}})
	require.NoError(t, err)
	_, err = permRepo.GetPermissionCodesByIDs(tCtx, []int64{1101})
	require.NoError(t, err)
	require.NoError(t, permRepo.Update(tCtx, &permissionV1.UpdatePermissionRequest{
		Id:         1101,
		Data:       &permissionV1.Permission{Name: trans.Ptr("P30-Up")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name", "api_ids", "menu_ids"}},
	}))
	_, _ = permRepo.ListPermissionResources(tCtx, &permissionV1.ListPermissionResourcesRequest{})
	require.NoError(t, permRepo.Delete(tCtx, &permissionV1.DeletePermissionRequest{
		QueryBy: &permissionV1.DeletePermissionRequest_GroupId{GroupId: 50},
	}))

	// 3. RoleRepo remaining branches
	roleMetaRepo := NewRoleMetadataRepo(bctx, ec)
	roleRepo := NewRoleRepo(bctx, ec, rolePermRepo, permRepo, roleMetaRepo, userRoleRepo)
	require.NoError(t, roleRepo.Create(tCtx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{
			Id:     trans.Ptr(int64(1201)),
			Name:   trans.Ptr("Role30"),
			Code:   trans.Ptr("role:30"),
			Status: trans.Ptr(permissionV1.Role_ON),
		},
	}))
	_, err = roleRepo.Count(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	_, err = roleRepo.ListRoleCodesByRoleIds(tCtx, []int64{1201})
	require.NoError(t, err)
	_, err = roleRepo.ListRoleIDsByRoleCodes(tCtx, []string{"role:30"})
	require.NoError(t, err)
	_, err = roleRepo.Get(tCtx, &permissionV1.GetRoleRequest{QueryBy: &permissionV1.GetRoleRequest_Code{Code: "role:30"}})
	require.NoError(t, err)
	_, err = roleRepo.Get(tCtx, &permissionV1.GetRoleRequest{QueryBy: &permissionV1.GetRoleRequest_Name{Name: "Role30"}})
	require.NoError(t, err)
	// AllowMissing creates 1202
	require.NoError(t, roleRepo.Update(tCtx, &permissionV1.UpdateRoleRequest{
		Id:           1202,
		AllowMissing: trans.Ptr(true),
		Data: &permissionV1.Role{
			Id:     trans.Ptr(int64(1202)),
			Name:   trans.Ptr("Role30B"),
			Code:   trans.Ptr("role:30b"),
			Status: trans.Ptr(permissionV1.Role_ON),
		},
	}))
	_ = roleRepo.Delete(tCtx, &permissionV1.DeleteRoleRequest{
		QueryBy: &permissionV1.DeleteRoleRequest_Code{Code: "role:30b"},
	})

	// 4. UserCredentialRepo remaining branches
	pc := NewPasswordCrypto()
	ucRepo := NewUserCredentialRepo(bctx, ec, pc)
	assert.Error(t, ucRepo.Create(tCtx, nil))
	assert.Error(t, ucRepo.Update(tCtx, nil))
	tx, err := ec.Client().Tx(tCtx)
	require.NoError(t, err)
	require.NoError(t, ucRepo.CreateWithTx(tCtx, tx, &authenticationV1.UserCredential{
		UserId:         trans.Ptr(int64(3001)),
		TenantId:       trans.Ptr(int64(1)),
		IdentityType:   trans.Ptr(authenticationV1.UserCredential_EMAIL),
		Identifier:     trans.Ptr("u30@example.com"),
		CredentialType: trans.Ptr(authenticationV1.UserCredential_PASSWORD_HASH),
		Credential:     trans.Ptr("Init#1234"),
		Status:         trans.Ptr(authenticationV1.UserCredential_ENABLED),
	}))
	require.NoError(t, tx.Commit())

	ucList, err := ucRepo.List(tCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.Len(t, ucList.GetItems(), 1)
	ucID := ucList.GetItems()[0].GetId()

	require.NoError(t, ucRepo.Update(tCtx, &authenticationV1.UpdateUserCredentialRequest{
		Id:   ucID,
		Data: &authenticationV1.UserCredential{Status: trans.Ptr(authenticationV1.UserCredential_DISABLED)},
	}))
	assert.Error(t, ucRepo.ChangeCredential(tCtx, &authenticationV1.ChangeCredentialRequest{
		IdentityType:  authenticationV1.UserCredential_EMAIL,
		Identifier:    "u30@example.com",
		OldCredential: "WrongOld",
		NewCredential: "New#5678",
	}))
	assert.Error(t, ucRepo.ResetCredential(tCtx, &authenticationV1.ResetCredentialRequest{
		IdentityType:  authenticationV1.UserCredential_EMAIL,
		Identifier:    "missing@example.com",
		NewCredential: "New#5678",
	}))
	require.NoError(t, ucRepo.Delete(tCtx, ucID))
}
