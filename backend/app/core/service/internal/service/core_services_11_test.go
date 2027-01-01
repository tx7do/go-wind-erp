package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/password"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/emptypb"

	"go-wind-erp/app/core/service/internal/data"
	appViewer "go-wind-erp/pkg/entgo/viewer"

	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
)

func TestCoreServices_Batch11_Authentication(t *testing.T) {
	ctx, bctx, ec := newCoreTestEnv(t)

	permApiRepo := data.NewPermissionApiRepo(bctx, ec)
	permMenuRepo := data.NewPermissionMenuRepo(bctx, ec)
	rolePermRepo := data.NewRolePermissionRepo(bctx, ec)
	permRepo := data.NewPermissionRepo(bctx, ec, permApiRepo, permMenuRepo, rolePermRepo)
	roleMetaRepo := data.NewRoleMetadataRepo(bctx, ec)
	userRoleRepo := data.NewUserRoleRepo(bctx, ec)
	roleRepo := data.NewRoleRepo(bctx, ec, rolePermRepo, permRepo, roleMetaRepo, userRoleRepo)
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
	tenantRepo := data.NewTenantRepo(bctx, ec)

	// Seed default user (id=1)
	_ = NewUserService(bctx, userRepo, roleRepo, credRepo, data.NewPositionRepo(bctx, ec), data.NewOrgUnitRepo(bctx, ec), tenantRepo, memRepo, nil, nil, nil, nil)

	// Create an active tenant for RegisterUser
	_, err = tenantRepo.Create(ctx, &identityV1.Tenant{
		Name:   trans.Ptr("AuthTenant"),
		Code:   trans.Ptr("auth-t"),
		Status: identityV1.Tenant_ON.Enum(),
		Type:   identityV1.Tenant_PAID.Enum(),
	})
	require.NoError(t, err)

	authSvc := NewAuthenticationService(bctx, nil, credRepo, userRepo, roleRepo, tenantRepo, permRepo)

	// normalizeLoginVerifyError
	assert.True(t, authenticationV1.IsInvalidPassword(normalizeLoginVerifyError(authenticationV1.ErrorUserNotFound("x"))))
	assert.True(t, authenticationV1.IsInvalidPassword(normalizeLoginVerifyError(authenticationV1.ErrorUserFreeze("x"))))
	assert.True(t, authenticationV1.IsInvalidPassword(normalizeLoginVerifyError(authenticationV1.ErrorInvalidPassword("x"))))
	otherErr := authenticationV1.ErrorBadRequest("other")
	assert.Equal(t, otherErr, normalizeLoginVerifyError(otherErr))

	// containsPermission
	assert.True(t, containsPermission([]string{"a", "b"}, "b"))
	assert.False(t, containsPermission([]string{"a", "b"}, "c"))

	// Invalid grant type & client_credentials rejected
	_, err = authSvc.Login(ctx, &authenticationV1.LoginRequest{GrantType: authenticationV1.GrantType_client_credentials})
	require.Error(t, err)
	_, err = authSvc.Login(ctx, &authenticationV1.LoginRequest{GrantType: authenticationV1.GrantType(999)})
	require.Error(t, err)
	_, err = authSvc.RefreshToken(ctx, &authenticationV1.LoginRequest{GrantType: authenticationV1.GrantType_password})
	require.Error(t, err)

	// Login with unknown tenant rejected
	_, err = authSvc.Login(ctx, &authenticationV1.LoginRequest{
		GrantType:  authenticationV1.GrantType_password,
		TenantCode: trans.Ptr("no-such-tenant"),
		Identifier: &authenticationV1.LoginRequest_Username{Username: "nobody"},
		Password:   trans.Ptr("wrong"),
	})
	require.Error(t, err)

	// Login with valid tenant but wrong credentials -> normalized invalid password
	_, err = authSvc.Login(ctx, &authenticationV1.LoginRequest{
		GrantType:  authenticationV1.GrantType_password,
		TenantCode: trans.Ptr("auth-t"),
		Identifier: &authenticationV1.LoginRequest_Username{Username: "nobody"},
		Password:   trans.Ptr("wrong"),
	})
	require.Error(t, err)

	// RegisterUser nil guard
	_, err = authSvc.RegisterUser(ctx, nil)
	require.Error(t, err)

	// RegisterUser happy path in tenant
	regResp, err := authSvc.RegisterUser(ctx, &authenticationV1.RegisterUserRequest{
		TenantCode: "auth-t",
		Username:   "newuser",
		Password:   "Secret123!",
		Email:      trans.Ptr("newuser@example.com"),
	})
	require.NoError(t, err)
	assert.NotZero(t, regResp.GetUserId())

	// WhoAmI without viewer -> 401
	_, err = authSvc.WhoAmI(ctx, &emptypb.Empty{})
	require.Error(t, err)

	// WhoAmI with viewer -> returns user
	uCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(regResp.GetUserId(), 1, 0, "", 0))
	whoResp, err := authSvc.WhoAmI(uCtx, &emptypb.Empty{})
	require.NoError(t, err)
	assert.Equal(t, regResp.GetUserId(), whoResp.GetUserId())
	assert.Equal(t, "newuser", whoResp.GetUsername())

	// RevokeTokenById nil guard
	_, err = authSvc.RevokeTokenById(ctx, nil)
	require.Error(t, err)
}
