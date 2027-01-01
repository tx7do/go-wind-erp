package service

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/protobuf/types/known/emptypb"
)

func TestAdminServices_ConstructorsAndInit(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)

	assert.NotNil(t, NewDataAccessAuditLogService(bctx, nil))
	assert.NotNil(t, NewFileService(bctx, nil))
	assert.NotNil(t, NewLanguageService(bctx, nil))
	assert.NotNil(t, NewLocationService(bctx, nil))
	assert.NotNil(t, NewLoginAuditLogService(bctx, nil))
	assert.NotNil(t, NewLoginPolicyService(bctx, nil))
	assert.NotNil(t, NewMenuService(bctx, nil))
	assert.NotNil(t, NewOperationAuditLogService(bctx, nil))
	assert.NotNil(t, NewOrgUnitService(bctx, nil, nil))
	assert.NotNil(t, NewPermissionAuditLogService(bctx, nil))
	assert.NotNil(t, NewPermissionGroupService(bctx, nil, nil))
	assert.NotNil(t, NewPolicyEvaluationLogService(bctx, nil))
	assert.NotNil(t, NewPositionService(bctx, nil, nil))
	assert.NotNil(t, NewSupplierService(bctx, nil))
	assert.NotNil(t, NewPurchaseOrderService(bctx, nil))
	assert.NotNil(t, NewProductService(bctx, nil))
	assert.NotNil(t, NewRoleService(bctx, nil, nil))
	assert.NotNil(t, NewCustomerService(bctx, nil))
	assert.NotNil(t, NewSalesOrderService(bctx, nil))
	assert.NotNil(t, NewStockLotService(bctx, nil))
	assert.NotNil(t, NewStockPickingService(bctx, nil))
	assert.NotNil(t, NewStockQuantService(bctx, nil))
	assert.NotNil(t, NewTaskService(bctx, nil))
	assert.NotNil(t, NewTenantService(bctx, nil, nil, nil, nil, nil))
	assert.NotNil(t, NewWarehouseService(bctx, nil))
	assert.NotNil(t, NewAccountingService(bctx, nil))
	assert.NotNil(t, NewApprovalFlowService(bctx, nil))
	assert.NotNil(t, NewApprovalRequestService(bctx, nil))
	assert.NotNil(t, NewBillingService(bctx, nil))
	assert.NotNil(t, NewPlanAdminService(bctx, nil))
	assert.NotNil(t, NewPayableService(bctx, nil))
	assert.NotNil(t, NewPaymentService(bctx, nil))
	assert.NotNil(t, NewReceivableService(bctx, nil))
	assert.NotNil(t, NewReceiptService(bctx, nil))
	assert.NotNil(t, NewFinanceReportService(bctx, nil))
	assert.NotNil(t, NewInternalMessageCategoryService(bctx, nil))
	assert.NotNil(t, NewInternalMessageRecipientService(bctx, nil, nil))
	assert.NotNil(t, NewInternalMessageService(bctx, nil, nil, nil, nil, nil, 0))

	authSvc := NewAuthenticationService(bctx, nil, nil, nil)
	assert.NotNil(t, authSvc)
	_, err := authSvc.WhoAmI(context.Background(), &emptypb.Empty{})
	assert.Error(t, err)
}
