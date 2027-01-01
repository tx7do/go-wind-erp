package data

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
)

func TestAdminDataConstructors(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	bctxNil := bootstrap.NewContextWithParam(context.Background(), nil, nil, log.DefaultLogger)

	assert.NotNil(t, NewClientType())
	rdb, cleanup, err := NewRedisClient(bctxNil)
	assert.NoError(t, err)
	assert.Nil(t, rdb)
	cleanup()
	assert.Nil(t, NewDiscovery(bctxNil))
	assert.NotNil(t, NewAuthorizer())

	// All gRPC client factories return nil gracefully when discovery is nil.
	assert.NotNil(t, NewAuthenticationServiceClient(bctx, nil))
	assert.NotNil(t, NewUserCredentialServiceClient(bctx, nil))
	assert.NotNil(t, NewLoginPolicyServiceClient(bctx, nil))
	assert.NotNil(t, NewUserServiceClient(bctx, nil))
	assert.NotNil(t, NewTenantServiceClient(bctx, nil))
	assert.NotNil(t, NewRoleServiceClient(bctx, nil))
	assert.NotNil(t, NewOrgUnitServiceClient(bctx, nil))
	assert.NotNil(t, NewPositionServiceClient(bctx, nil))
	assert.NotNil(t, NewInternalMessageCategoryServiceClient(bctx, nil))
	assert.NotNil(t, NewInternalMessageServiceClient(bctx, nil))
	assert.NotNil(t, NewInternalMessageRecipientServiceClient(bctx, nil))
	assert.NotNil(t, NewFileServiceClient(bctx, nil))
	assert.NotNil(t, NewPermissionGroupServiceClient(bctx, nil))
	assert.NotNil(t, NewPermissionServiceClient(bctx, nil))
	assert.NotNil(t, NewApiServiceClient(bctx, nil))
	assert.NotNil(t, NewMenuServiceClient(bctx, nil))
	assert.NotNil(t, NewPermissionAuditLogServiceClient(bctx, nil))
	assert.NotNil(t, NewPolicyEvaluationLogServiceClient(bctx, nil))
	assert.NotNil(t, NewApiAuditLogServiceClient(bctx, nil))
	assert.NotNil(t, NewDataAccessAuditLogServiceClient(bctx, nil))
	assert.NotNil(t, NewLoginAuditLogServiceClient(bctx, nil))
	assert.NotNil(t, NewOperationAuditLogServiceClient(bctx, nil))
	assert.NotNil(t, NewDictEntryServiceClient(bctx, nil))
	assert.NotNil(t, NewDictTypeServiceClient(bctx, nil))
	assert.NotNil(t, NewLanguageServiceClient(bctx, nil))
	assert.NotNil(t, NewTaskServiceClient(bctx, nil))
	assert.NotNil(t, NewWarehouseServiceClient(bctx, nil))
	assert.NotNil(t, NewLocationServiceClient(bctx, nil))
	assert.NotNil(t, NewStockQuantServiceClient(bctx, nil))
	assert.NotNil(t, NewStockLotServiceClient(bctx, nil))
	assert.NotNil(t, NewStockPickingServiceClient(bctx, nil))
	assert.NotNil(t, NewApprovalRequestServiceClient(bctx, nil))
	assert.NotNil(t, NewApprovalFlowServiceClient(bctx, nil))
	assert.NotNil(t, NewSupplierServiceClient(bctx, nil))
	assert.NotNil(t, NewPurchaseOrderServiceClient(bctx, nil))
	assert.NotNil(t, NewPayableServiceClient(bctx, nil))
	assert.NotNil(t, NewPaymentServiceClient(bctx, nil))
	assert.NotNil(t, NewAccountingServiceClient(bctx, nil))
	assert.NotNil(t, NewReceivableServiceClient(bctx, nil))
	assert.NotNil(t, NewReceiptServiceClient(bctx, nil))
	assert.NotNil(t, NewFinanceReportServiceClient(bctx, nil))
	assert.NotNil(t, NewCustomerServiceClient(bctx, nil))
	assert.NotNil(t, NewBillingServiceClient(bctx, nil))
	assert.NotNil(t, NewPlanAdminServiceClient(bctx, nil))
	assert.NotNil(t, NewSalesOrderServiceClient(bctx, nil))
	assert.NotNil(t, NewProductServiceClient(bctx, nil))
}
