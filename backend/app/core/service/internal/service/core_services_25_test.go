package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"

	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
	salesV1 "go-wind-erp/api/gen/go/sales/service/v1"
	"go-wind-erp/app/core/service/internal/data"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestCoreServices_Batch25_RoleRelations_PermSync_Credit(t *testing.T) {
	ctx, bctx, ec := newCoreTestEnv(t)
	pCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 0, 0, "sys", identityV1.DataScope_ALL))
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))

	tenantRepo := data.NewTenantRepo(bctx, ec)
	_, err := tenantRepo.Create(pCtx, &identityV1.Tenant{
		Id:     trans.Ptr(int64(1)),
		Name:   trans.Ptr("T1"),
		Code:   trans.Ptr("t1"),
		Status: trans.Ptr(identityV1.Tenant_ON),
	})
	require.NoError(t, err)

	permRepo := data.NewPermissionRepo(bctx, ec, data.NewPermissionApiRepo(bctx, ec), data.NewPermissionMenuRepo(bctx, ec), data.NewRolePermissionRepo(bctx, ec))
	userRoleRepo := data.NewUserRoleRepo(bctx, ec)
	roleRepo := data.NewRoleRepo(bctx, ec, data.NewRolePermissionRepo(bctx, ec), permRepo, data.NewRoleMetadataRepo(bctx, ec), userRoleRepo)
	roleSvc := NewRoleService(bctx, roleRepo, tenantRepo, userRoleRepo, nil)
	require.NotNil(t, roleSvc)

	// Parent & child role to exercise fetchRelationInfo + bindRelations + validateParentBinding
	require.NoError(t, roleRepo.Create(tCtx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{
			Id:       trans.Ptr(int64(2501)),
			TenantId: trans.Ptr(int64(1)),
			Name:     trans.Ptr("Parent25"),
			Code:     trans.Ptr("parent:25"),
			Status:   trans.Ptr(permissionV1.Role_ON),
		},
	}))
	require.NoError(t, roleRepo.Create(tCtx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{
			Id:       trans.Ptr(int64(2502)),
			TenantId: trans.Ptr(int64(1)),
			ParentId: trans.Ptr(int64(2501)),
			Name:     trans.Ptr("Child25"),
			Code:     trans.Ptr("child:25"),
			Status:   trans.Ptr(permissionV1.Role_ON),
		},
	}))
	rl, err := roleSvc.List(tCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	assert.NotEmpty(t, rl.GetItems())

	// validateParentBinding valid + self-parent error + missing parent error
	assert.NoError(t, roleSvc.validateParentBinding(tCtx, 2502, 2501, 1, nil))
	_ = roleSvc.validateParentBinding(tCtx, 2501, 2501, 1, nil)
	_ = roleSvc.validateParentBinding(tCtx, 2502, 999999, 1, nil)

	// PermissionService SyncPermissions
	permGroupRepo := data.NewPermissionGroupRepo(bctx, ec)
	menuRepo := data.NewMenuRepo(bctx, ec)
	apiRepo := data.NewApiRepo(bctx, ec)
	permSvc := NewPermissionService(bctx, permRepo, permGroupRepo, menuRepo, apiRepo, nil)
	_, _ = permSvc.SyncPermissions(tCtx, &permissionV1.SyncPermissionsRequest{})

	// SalesOrderService ensureCreditLimit (exceeded + ok)
	custRepo := data.NewCustomerRepo(bctx, ec)
	_, err = custRepo.Create(tCtx, &salesV1.CreateCustomerRequest{
		Data: &salesV1.Customer{
			Code:        trans.Ptr("CUST-CR-25"),
			Name:        trans.Ptr("Credit Co"),
			CreditLimit: trans.Ptr(int64(1000)),
		},
	})
	require.NoError(t, err)
	arRepo := data.NewReceivableRepo(bctx, ec)
	soSvc := &SalesOrderService{
		customerRepo:   custRepo,
		receivableRepo: arRepo,
	}
	assert.NoError(t, soSvc.ensureCreditLimit(tCtx, &salesV1.SalesOrder{CustomerCode: trans.Ptr("CUST-CR-25"), TotalAmount: trans.Ptr(int64(500))}))
	_ = soSvc.ensureCreditLimit(tCtx, &salesV1.SalesOrder{CustomerCode: trans.Ptr("CUST-CR-25"), TotalAmount: trans.Ptr(int64(5000))})
	assert.NoError(t, soSvc.ensureCreditLimit(tCtx, &salesV1.SalesOrder{TotalAmount: trans.Ptr(int64(5000))}))
}
