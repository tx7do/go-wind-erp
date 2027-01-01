package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"

	auditV1 "go-wind-erp/api/gen/go/audit/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
)

func TestAuditLogRepos_CRUD(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)

	// ApiAuditLogRepo
	apiLog := NewApiAuditLogRepo(bctx, ec)
	require.Error(t, apiLog.Create(ctx, nil))
	require.NoError(t, apiLog.Create(ctx, &auditV1.CreateApiAuditLogRequest{
		Data: &auditV1.ApiAuditLog{
			HttpMethod: trans.Ptr("GET"),
			Path:       trans.Ptr("/v1/items"),
			StatusCode: trans.Ptr(uint32(200)),
		},
	}))
	apiList, err := apiLog.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, apiList.Items, 1)
	gotApi, err := apiLog.Get(ctx, &auditV1.GetApiAuditLogRequest{QueryBy: &auditV1.GetApiAuditLogRequest_Id{Id: apiList.Items[0].GetId()}})
	require.NoError(t, err)
	assert.Equal(t, "/v1/items", gotApi.GetPath())
	n, err := apiLog.Count(ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, n)

	// LoginAuditLogRepo
	loginLog := NewLoginAuditLogRepo(bctx, ec)
	require.Error(t, loginLog.Create(ctx, nil))
	require.NoError(t, loginLog.Create(ctx, &auditV1.CreateLoginAuditLogRequest{
		Data: &auditV1.LoginAuditLog{
			Username:   trans.Ptr("admin"),
			ActionType: auditV1.LoginAuditLog_LOGIN.Enum(),
			Status:     auditV1.LoginAuditLog_SUCCESS.Enum(),
		},
	}))
	loginList, err := loginLog.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, loginList.Items, 1)
	gotLogin, err := loginLog.Get(ctx, &auditV1.GetLoginAuditLogRequest{QueryBy: &auditV1.GetLoginAuditLogRequest_Id{Id: loginList.Items[0].GetId()}})
	require.NoError(t, err)
	assert.Equal(t, "admin", gotLogin.GetUsername())
	n, err = loginLog.Count(ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, n)

	// OperationAuditLogRepo
	opLog := NewOperationAuditLogRepo(bctx, ec)
	require.Error(t, opLog.Create(ctx, nil))
	require.NoError(t, opLog.Create(ctx, &auditV1.CreateOperationAuditLogRequest{
		Data: &auditV1.OperationAuditLog{
			ResourceType: trans.Ptr("USER"),
			Action:       auditV1.OperationAuditLog_CREATE.Enum(),
		},
	}))
	opList, err := opLog.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, opList.Items, 1)
	gotOp, err := opLog.Get(ctx, &auditV1.GetOperationAuditLogRequest{QueryBy: &auditV1.GetOperationAuditLogRequest_Id{Id: opList.Items[0].GetId()}})
	require.NoError(t, err)
	assert.Equal(t, "USER", gotOp.GetResourceType())
	n, err = opLog.Count(ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, n)

	// DataAccessAuditLogRepo
	daLog := NewDataAccessAuditLogRepo(bctx, ec)
	require.Error(t, daLog.Create(ctx, nil))
	require.NoError(t, daLog.Create(ctx, &auditV1.CreateDataAccessAuditLogRequest{
		Data: &auditV1.DataAccessAuditLog{
			TableName:  trans.Ptr("sys_users"),
			AccessType: auditV1.DataAccessAuditLog_SELECT.Enum(),
		},
	}))
	daList, err := daLog.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, daList.Items, 1)
	gotDa, err := daLog.Get(ctx, &auditV1.GetDataAccessAuditLogRequest{QueryBy: &auditV1.GetDataAccessAuditLogRequest_Id{Id: daList.Items[0].GetId()}})
	require.NoError(t, err)
	assert.Equal(t, "sys_users", gotDa.GetTableName())
	n, err = daLog.Count(ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, n)

	// PermissionAuditLogRepo
	permLog := NewPermissionAuditLogRepo(bctx, ec)
	require.Error(t, permLog.Create(ctx, nil))
	require.NoError(t, permLog.Create(ctx, &auditV1.CreatePermissionAuditLogRequest{
		Data: &auditV1.PermissionAuditLog{
			Action: auditV1.PermissionAuditLog_GRANT.Enum(),
		},
	}))
	permList, err := permLog.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, permList.Items, 1)
	_, err = permLog.Get(ctx, &auditV1.GetPermissionAuditLogRequest{QueryBy: &auditV1.GetPermissionAuditLogRequest_Id{Id: permList.Items[0].GetId()}})
	require.NoError(t, err)
	n, err = permLog.Count(ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, n)

	// PolicyEvaluationLogRepo
	peLog := NewPolicyEvaluationLogRepo(bctx, ec)
	require.Error(t, peLog.Create(ctx, nil))
	require.NoError(t, peLog.Create(ctx, &permissionV1.CreatePolicyEvaluationLogRequest{
		Data: &permissionV1.PolicyEvaluationLog{
			Result: trans.Ptr(true),
		},
	}))
	peList, err := peLog.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, peList.Items, 1)
	_, err = peLog.Get(ctx, &permissionV1.GetPolicyEvaluationLogRequest{QueryBy: &permissionV1.GetPolicyEvaluationLogRequest_Id{Id: peList.Items[0].GetId()}})
	require.NoError(t, err)
	n, err = peLog.Count(ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, n)
}
