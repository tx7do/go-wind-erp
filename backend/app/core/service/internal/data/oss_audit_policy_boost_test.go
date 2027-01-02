package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	auditV1 "go-wind-erp/api/gen/go/audit/service/v1"
	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestOSS_DataAccessAndPolicyLog_Boost(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))

	// ── DataAccessAuditLogRepo ──
	daRepo := NewDataAccessAuditLogRepo(bctx, ec)
	_, err := daRepo.List(tCtx, nil)
	assert.Error(t, err)
	_, err = daRepo.Get(tCtx, nil)
	assert.Error(t, err)
	assert.Error(t, daRepo.Create(tCtx, nil))

	require.NoError(t, daRepo.Create(tCtx, &auditV1.CreateDataAccessAuditLogRequest{
		Data: &auditV1.DataAccessAuditLog{
			TenantId:   trans.Ptr(int64(1)),
			UserId:     trans.Ptr(int64(1)),
			Username:   trans.Ptr("alice"),
			DataSource: trans.Ptr("pg"),
			TableName:  trans.Ptr("sal_orders"),
			Success:    trans.Ptr(true),
		},
	}))
	dcnt, err := daRepo.Count(tCtx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, dcnt)
	dlist, err := daRepo.List(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	require.Len(t, dlist.Items, 1)
	ok, err := daRepo.IsExist(tCtx, dlist.Items[0].GetId())
	require.NoError(t, err)
	assert.True(t, ok)
	_, err = daRepo.Get(tCtx, &auditV1.GetDataAccessAuditLogRequest{QueryBy: &auditV1.GetDataAccessAuditLogRequest_Id{Id: dlist.Items[0].GetId()}})
	require.NoError(t, err)

	// ── PolicyEvaluationLogRepo ──
	peRepo := NewPolicyEvaluationLogRepo(bctx, ec)
	_, err = peRepo.List(tCtx, nil)
	assert.Error(t, err)
	_, err = peRepo.Get(tCtx, nil)
	assert.Error(t, err)
	assert.Error(t, peRepo.Create(tCtx, nil))

	require.NoError(t, peRepo.Create(tCtx, &permissionV1.CreatePolicyEvaluationLogRequest{
		Data: &permissionV1.PolicyEvaluationLog{
			TenantId:      trans.Ptr(int64(1)),
			UserId:        trans.Ptr(int64(1)),
			MembershipId:  trans.Ptr(int64(1)),
			PermissionId:  trans.Ptr(int64(1)),
			RequestPath:   trans.Ptr("/api/v1/orders"),
			RequestMethod: trans.Ptr("GET"),
			Result:        trans.Ptr(true),
		},
	}))
	pcnt, err := peRepo.Count(tCtx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, pcnt)
	plist, err := peRepo.List(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	require.Len(t, plist.Items, 1)
	ok, err = peRepo.IsExist(tCtx, plist.Items[0].GetId())
	require.NoError(t, err)
	assert.True(t, ok)
	_, err = peRepo.Get(tCtx, &permissionV1.GetPolicyEvaluationLogRequest{QueryBy: &permissionV1.GetPolicyEvaluationLogRequest_Id{Id: plist.Items[0].GetId()}})
	require.NoError(t, err)
}
