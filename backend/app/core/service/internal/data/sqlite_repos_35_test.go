package data

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/protobuf/types/known/durationpb"

	approvalV1 "go-wind-erp/api/gen/go/approval/service/v1"
	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestCoreRepos_Batch35_RolePerm_UserOrg_Approval_Auth(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))

	// 1. RolePermissionRepo: BatchCreate, Upsert, ReplacePermissions, CleanByPermissionIDs, RemovePermissions
	rpRepo := NewRolePermissionRepo(bctx, ec)
	tx, err := ec.Client().Tx(tCtx)
	require.NoError(t, err)
	require.NoError(t, rpRepo.BatchCreate(tCtx, tx, nil))
	require.NoError(t, rpRepo.BatchCreate(tCtx, tx, []*permissionV1.RolePermission{
		{
			TenantId:     trans.Ptr(int64(1)),
			RoleId:       trans.Ptr(int64(3501)),
			PermissionId: trans.Ptr(int64(3510)),
			CreatedBy:    trans.Ptr(int64(1)),
		},
		{
			TenantId:     trans.Ptr(int64(1)),
			RoleId:       trans.Ptr(int64(3501)),
			PermissionId: trans.Ptr(int64(3511)),
			CreatedBy:    trans.Ptr(int64(1)),
		},
	}))
	// Upsert missing operatorID -> error
	assert.Error(t, rpRepo.Upsert(tCtx, tx, &permissionV1.RolePermission{
		TenantId:     trans.Ptr(int64(1)),
		RoleId:       trans.Ptr(int64(3501)),
		PermissionId: trans.Ptr(int64(3512)),
	}))
	// Upsert valid
	require.NoError(t, rpRepo.Upsert(tCtx, tx, &permissionV1.RolePermission{
		TenantId:     trans.Ptr(int64(1)),
		RoleId:       trans.Ptr(int64(3501)),
		PermissionId: trans.Ptr(int64(3512)),
		Status:       trans.Ptr(permissionV1.RolePermission_ON),
		Effect:       trans.Ptr(permissionV1.RolePermission_ALLOW),
		Priority:     trans.Ptr(int32(10)),
		CreatedBy:    trans.Ptr(int64(1)),
	}))
	// ReplacePermissions
	require.NoError(t, rpRepo.ReplacePermissions(tCtx, tx, 1, 1, 3501, []int64{3513, 3514}))
	// CleanByPermissionIDs
	require.NoError(t, rpRepo.CleanByPermissionIDs(tCtx, tx, nil))
	require.NoError(t, rpRepo.CleanByPermissionIDs(tCtx, tx, []int64{3513}))
	// ReplacePermissions empty
	require.NoError(t, rpRepo.ReplacePermissions(tCtx, tx, 1, 1, 3501, nil))
	require.NoError(t, tx.Commit())

	// RemovePermissions outside tx
	require.NoError(t, rpRepo.RemovePermissions(tCtx, 1, 3501, []int64{3514}))

	// 2. UserOrgUnitRepo: CleanRelationsByUserIDs, CleanRelationsByOrgUnitID, CleanRelationsByOrgUnitIDs, RemoveOrgUnitsFromUser
	uoRepo := NewUserOrgUnitRepo(bctx, ec)
	tx2, err := ec.Client().Tx(tCtx)
	require.NoError(t, err)
	require.NoError(t, uoRepo.AssignUserOrgUnits(tCtx, tx2, 3501, []*identityV1.UserOrgUnit{
		{TenantId: trans.Ptr(int64(1)), UserId: trans.Ptr(int64(3501)), OrgUnitId: trans.Ptr(int64(3520)), IsPrimary: trans.Ptr(true), CreatedBy: trans.Ptr(int64(1))},
		{TenantId: trans.Ptr(int64(1)), UserId: trans.Ptr(int64(3501)), OrgUnitId: trans.Ptr(int64(3521)), IsPrimary: trans.Ptr(false), CreatedBy: trans.Ptr(int64(1))},
	}))
	require.NoError(t, uoRepo.CleanRelationsByUserIDs(tCtx, tx2, nil))
	require.NoError(t, uoRepo.CleanRelationsByOrgUnitID(tCtx, tx2, 0))
	require.NoError(t, uoRepo.CleanRelationsByOrgUnitIDs(tCtx, tx2, nil))
	require.NoError(t, uoRepo.CleanRelationsByOrgUnitID(tCtx, tx2, 3520))
	require.NoError(t, uoRepo.CleanRelationsByOrgUnitIDs(tCtx, tx2, []int64{3521}))
	require.NoError(t, uoRepo.CleanRelationsByUserIDs(tCtx, tx2, []int64{3501}))
	require.NoError(t, tx2.Commit())
	require.NoError(t, uoRepo.RemoveOrgUnitsFromUser(tCtx, 3501, []int64{3520}))

	// 3. ApprovalFlowRepo: FindActiveSteps, GetStepRole, Get, Delete
	flowRepo := NewApprovalFlowRepo(bctx, ec)
	missing, err := flowRepo.FindActiveSteps(tCtx, "NO_SUCH_BIZ")
	require.NoError(t, err)
	assert.Nil(t, missing)

	roleMissing, err := flowRepo.GetStepRole(tCtx, 99999, 1)
	require.NoError(t, err)
	assert.Empty(t, roleMissing)

	require.NoError(t, flowRepo.Create(tCtx, &approvalV1.ApprovalFlow{
		Name:    trans.Ptr("流程35"),
		BizType: trans.Ptr("BIZ_35"),
		Status:  trans.Ptr("ACTIVE"),
		Steps: []*approvalV1.ApprovalFlowStep{
			{Seq: trans.Ptr(uint32(1)), RoleCode: trans.Ptr("mgr_35")},
			{Seq: trans.Ptr(uint32(2)), RoleCode: trans.Ptr("dir_35")},
		},
	}))
	active, err := flowRepo.FindActiveSteps(tCtx, "BIZ_35")
	require.NoError(t, err)
	require.NotNil(t, active)
	assert.Len(t, active.GetSteps(), 2)

	stepRole, err := flowRepo.GetStepRole(tCtx, active.GetId(), 2)
	require.NoError(t, err)
	assert.Equal(t, "dir_35", stepRole)

	gotFlow, err := flowRepo.Get(tCtx, active.GetId())
	require.NoError(t, err)
	assert.Equal(t, "BIZ_35", gotFlow.GetBizType())

	// 4. ApprovalRequestRepo: Create, AdvanceStep, TransitionStatus, PendingStepsByBizRef
	reqRepo := NewApprovalRequestRepo(bctx, ec)
	created, err := reqRepo.Create(tCtx, &approvalV1.CreateApprovalRequestRequest{
		Data: &approvalV1.ApprovalRequest{
			BizType: trans.Ptr("BIZ_35"),
			BizRef:  trans.Ptr("REF-35"),
			Title:   trans.Ptr("申请35"),
		},
	})
	require.NoError(t, err)
	require.NotNil(t, created)

	cur, total, ok, err := reqRepo.PendingStepsByBizRef(tCtx, "REF-35")
	require.NoError(t, err)
	assert.True(t, ok)
	assert.Equal(t, uint32(1), cur)
	assert.Equal(t, uint32(2), total)

	// AdvanceStep valid & conflict
	require.NoError(t, reqRepo.AdvanceStep(tCtx, created.GetId(), 1, 2, trans.Ptr("lvl1 ok")))
	assert.Error(t, reqRepo.AdvanceStep(tCtx, created.GetId(), 1, 2, trans.Ptr("stale")))

	// TransitionStatus valid & conflict
	updated, err := reqRepo.TransitionStatus(tCtx, created.GetId(),
		approvalV1.ApprovalRequest_PENDING,
		approvalV1.ApprovalRequest_APPROVED,
		trans.Ptr("approved"))
	require.NoError(t, err)
	assert.Equal(t, approvalV1.ApprovalRequest_APPROVED, updated.GetStatus())

	_, err = reqRepo.TransitionStatus(tCtx, created.GetId(),
		approvalV1.ApprovalRequest_PENDING,
		approvalV1.ApprovalRequest_REJECTED,
		trans.Ptr("conflict"))
	assert.Error(t, err)

	_, _, ok, err = reqRepo.PendingStepsByBizRef(tCtx, "REF-35")
	require.NoError(t, err)
	assert.False(t, ok)

	// Delete flow
	require.NoError(t, flowRepo.Delete(tCtx, active.GetId()))

	// 5. Authenticator: BlockToken / UnblockToken by Token and Jti + error paths
	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer rdb.Close()

	authCtx := context.Background()
	authBctx := bootstrap.NewContextWithParam(authCtx, &conf.AppInfo{}, &conf.Bootstrap{
		Data: &conf.Data{Redis: &conf.Data_Redis{Addr: mr.Addr()}},
	}, log.DefaultLogger)
	authOpt := &authenticationV1.AuthenticatorOption{
		Admin: &authenticationV1.AuthenticatorOption_Auth{
			Method:              "HS256",
			Key:                 "admin-secret-key-for-authenticator-35-1234567890",
			AccessTokenExpires:  durationpb.New(time.Hour),
			RefreshTokenExpires: durationpb.New(24 * time.Hour),
		},
		App: &authenticationV1.AuthenticatorOption_Auth{
			Method:              "HS256",
			Key:                 "app-secret-key-for-authenticator-35-1234567890",
			AccessTokenExpires:  durationpb.New(time.Hour),
			RefreshTokenExpires: durationpb.New(24 * time.Hour),
		},
	}
	a := NewAuthenticator(authBctx, authOpt, NewUserTokenCache(authBctx, rdb))
	payload := &authenticationV1.UserTokenPayload{
		UserId:   350,
		TenantId: trans.Ptr(int64(1)),
		Username: trans.Ptr("auth-35"),
	}
	access, _, err := a.CreateUserToken(authCtx, authenticationV1.ClientType_admin, payload)
	require.NoError(t, err)

	// BlockToken by Token
	require.NoError(t, a.BlockToken(authCtx, &authenticationV1.BlockTokenRequest{
		ClientType: authenticationV1.ClientType_admin,
		UserId:     350,
		Target:     &authenticationV1.BlockTokenRequest_Token{Token: access},
		Reason:     "test block",
		Duration:   durationpb.New(5 * time.Minute),
	}))
	// BlockToken by Jti
	require.NoError(t, a.BlockToken(authCtx, &authenticationV1.BlockTokenRequest{
		ClientType: authenticationV1.ClientType_admin,
		UserId:     350,
		Target:     &authenticationV1.BlockTokenRequest_Jti{Jti: payload.GetJti()},
		Reason:     "test block jti",
		Duration:   durationpb.New(5 * time.Minute),
	}))
	// BlockToken not found
	assert.Error(t, a.BlockToken(authCtx, &authenticationV1.BlockTokenRequest{
		ClientType: authenticationV1.ClientType_admin,
		UserId:     350,
		Target:     &authenticationV1.BlockTokenRequest_Jti{Jti: "missing-jti"},
		Duration:   durationpb.New(time.Minute),
	}))
	assert.Error(t, a.BlockToken(authCtx, &authenticationV1.BlockTokenRequest{
		ClientType: authenticationV1.ClientType_admin,
		UserId:     350,
		Target:     &authenticationV1.BlockTokenRequest_Token{Token: "missing-tok"},
		Duration:   durationpb.New(time.Minute),
	}))
	// UnblockToken by Jti (not found + found)
	assert.Error(t, a.UnblockToken(authCtx, &authenticationV1.UnblockTokenRequest{
		ClientType: authenticationV1.ClientType_admin,
		UserId:     350,
		Target:     &authenticationV1.UnblockTokenRequest_Jti{Jti: "missing-jti"},
	}))
	assert.Error(t, a.UnblockToken(authCtx, &authenticationV1.UnblockTokenRequest{
		ClientType: authenticationV1.ClientType_admin,
		UserId:     350,
		Target:     &authenticationV1.UnblockTokenRequest_Token{Token: "missing-tok"},
	}))
	require.NoError(t, a.UnblockToken(authCtx, &authenticationV1.UnblockTokenRequest{
		ClientType: authenticationV1.ClientType_admin,
		UserId:     350,
		Target:     &authenticationV1.UnblockTokenRequest_Token{Token: access},
	}))

	// Re-create & UnblockToken by Jti
	payload2 := &authenticationV1.UserTokenPayload{
		UserId:   351,
		TenantId: trans.Ptr(int64(1)),
		Username: trans.Ptr("auth-35-b"),
	}
	_, _, err = a.CreateUserToken(authCtx, authenticationV1.ClientType_app, payload2)
	require.NoError(t, err)
	require.NoError(t, a.UnblockToken(authCtx, &authenticationV1.UnblockTokenRequest{
		ClientType: authenticationV1.ClientType_app,
		UserId:     351,
		Target:     &authenticationV1.UnblockTokenRequest_Jti{Jti: payload2.GetJti()},
	}))

	// RevokeTokenByJti nil clientType (clears both admin & app)
	require.NoError(t, a.RevokeTokenByJti(authCtx, nil, 351, payload2.GetJti()))
	// RevokeUserToken error paths
	assert.Error(t, a.RevokeUserToken(authCtx, authenticationV1.ClientType_app, 0))
	assert.Error(t, a.VerifyRefreshToken(authCtx, authenticationV1.ClientType_app, 0, "", ""))
	assert.Error(t, a.VerifyRefreshToken(authCtx, authenticationV1.ClientType_app, 351, "", ""))
}
