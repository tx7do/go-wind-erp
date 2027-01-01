package service

import (
	"testing"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/password"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"go-wind-erp/app/core/service/internal/data"
	appViewer "go-wind-erp/pkg/entgo/viewer"

	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
	dictV1 "go-wind-erp/api/gen/go/dict/service/v1"
	financeV1 "go-wind-erp/api/gen/go/finance/service/v1"
	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
)

func TestCoreServices_Batch12_FinanceRoleCredTenantDict(t *testing.T) {
	ctx, bctx, ec := newCoreTestEnv(t)

	// --- 1. Payable, Payment, Receivable, Receipt, FinanceReport.GetPartnerStatement ---
	accRepo := data.NewAccountRepo(bctx, ec)
	accRepo.SeedIfEmpty(ctx)
	jRepo := data.NewJournalRepo(bctx, ec, accRepo)
	jp := newJournalPoster(jRepo, log.NewHelper(log.DefaultLogger))
	arRepo := data.NewReceivableRepo(bctx, ec)
	apRepo := data.NewPayableRepo(bctx, ec)
	rcRepo := data.NewReceiptRepo(bctx, ec)
	pmRepo := data.NewPaymentRepo(bctx, ec)
	aprRepo := data.NewApprovalRequestRepo(bctx, ec)

	arSvc := NewReceivableService(bctx, arRepo)
	apSvc := NewPayableService(bctx, apRepo)
	pmSvc := NewPaymentService(bctx, pmRepo, apRepo, aprRepo, jp)
	frSvc := NewFinanceReportService(bctx, data.NewSalesOrderRepo(bctx, ec), data.NewStockPickingRepo(bctx, ec, data.NewStockMoveRepo(bctx, ec)), data.NewStockMoveLineRepo(bctx, ec), jRepo, arRepo, apRepo, rcRepo, pmRepo, data.NewProductRepo(bctx, ec), data.NewCustomerRepo(bctx, ec))

	due := timestamppb.New(time.Now().Add(7 * 24 * time.Hour))
	_, err := arSvc.Create(ctx, &financeV1.CreateReceivableRequest{
		Data: &financeV1.Receivable{CustomerCode: trans.Ptr("CUST-STMT"), Amount: trans.Ptr(int64(500)), DueDate: due},
	})
	require.NoError(t, err)
	_, err = apSvc.Create(ctx, &financeV1.CreatePayableRequest{
		Data: &financeV1.Payable{SupplierCode: trans.Ptr("SUP-STMT"), Amount: trans.Ptr(int64(300)), DueDate: due},
	})
	require.NoError(t, err)

	apList, err := apSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, apList.Items, 1)
	apID := apList.Items[0].GetId()

	_, err = apSvc.AgingReport(ctx, &emptypb.Empty{})
	require.NoError(t, err)

	// Create payment for AP and apply it
	_, err = pmSvc.Create(ctx, &financeV1.CreatePaymentRequest{
		Data: &financeV1.Payment{PayableId: trans.Ptr(apID), Amount: trans.Ptr(int64(100)), Method: financeV1.Payment_BANK_TRANSFER.Enum()},
	})
	require.NoError(t, err)
	pmList, err := pmSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, pmList.Items, 1)
	_ = pmSvc.ApplyApproved(ctx, pmList.Items[0].GetId())

	// Cancel + Delete a second AP
	_, err = apSvc.Create(ctx, &financeV1.CreatePayableRequest{
		Data: &financeV1.Payable{SupplierCode: trans.Ptr("SUP-DEL"), Amount: trans.Ptr(int64(50)), DueDate: due},
	})
	require.NoError(t, err)
	apList2, err := apSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	var apDelID int64
	for _, it := range apList2.Items {
		if it.GetId() != apID {
			apDelID = it.GetId()
		}
	}
	require.NotZero(t, apDelID)
	_, err = apSvc.Delete(ctx, &financeV1.DeletePayableRequest{QueryBy: &financeV1.DeletePayableRequest_Id{Id: apDelID}})
	require.NoError(t, err)
	// Cancel a fresh pending-unpaid AP
	_, err = apSvc.Create(ctx, &financeV1.CreatePayableRequest{
		Data: &financeV1.Payable{SupplierCode: trans.Ptr("SUP-CXL"), Amount: trans.Ptr(int64(40)), DueDate: due},
	})
	require.NoError(t, err)
	apList3, err := apSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	var apCxlID int64
	for _, it := range apList3.Items {
		if it.GetId() != apID {
			apCxlID = it.GetId()
		}
	}
	require.NotZero(t, apCxlID)
	_, err = apSvc.Cancel(ctx, &financeV1.CancelPayableRequest{Id: apCxlID})
	require.NoError(t, err)
	// Deleting a cancelled AP is rejected
	_, err = apSvc.Delete(ctx, &financeV1.DeletePayableRequest{QueryBy: &financeV1.DeletePayableRequest_Id{Id: apCxlID}})
	require.Error(t, err)

	// FinanceReport.GetPartnerStatement
	_, err = frSvc.GetPartnerStatement(ctx, nil)
	require.Error(t, err)
	_, err = frSvc.GetPartnerStatement(ctx, &financeV1.GetPartnerStatementRequest{PartnerCode: trans.Ptr("X"), PartnerType: trans.Ptr("BAD")})
	require.Error(t, err)
	cStmt, err := frSvc.GetPartnerStatement(ctx, &financeV1.GetPartnerStatementRequest{PartnerCode: trans.Ptr("CUST-STMT"), PartnerType: trans.Ptr("CUSTOMER")})
	require.NoError(t, err)
	assert.NotNil(t, cStmt)
	sStmt, err := frSvc.GetPartnerStatement(ctx, &financeV1.GetPartnerStatementRequest{PartnerCode: trans.Ptr("SUP-STMT"), PartnerType: trans.Ptr("SUPPLIER")})
	require.NoError(t, err)
	assert.NotNil(t, sStmt)

	// --- 2. Role, UserCredential, Tenant.SelfRegisterTenant ---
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

	_ = NewPermissionService(bctx, permRepo, data.NewPermissionGroupRepo(bctx, ec), data.NewMenuRepo(bctx, ec), data.NewApiRepo(bctx, ec), roleRepo)
	roleSvc := NewRoleService(bctx, roleRepo, tenantRepo, userRoleRepo, userRepo)
	_ = NewUserService(bctx, userRepo, roleRepo, credRepo, data.NewPositionRepo(bctx, ec), data.NewOrgUnitRepo(bctx, ec), tenantRepo, memRepo, nil, nil, nil, nil)

	rList, err := roleSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.NotEmpty(t, rList.Items)
	rID := rList.Items[0].GetId()
	rCode := rList.Items[0].GetCode()

	platCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 0, 0, "", 0))
	_, err = roleSvc.ListRoleIdsByCodes(platCtx, &permissionV1.ListRoleIdsByCodesRequest{RoleCodes: []string{rCode}})
	require.Error(t, err) // platform context has no tenant scope
	tenantCtx := appViewer.NewAnonymousTenantViewerContext(ctx, 1, "t1")
	idsResp, err := roleSvc.ListRoleIdsByCodes(tenantCtx, &permissionV1.ListRoleIdsByCodesRequest{RoleCodes: []string{rCode}})
	require.NoError(t, err)
	assert.NotNil(t, idsResp)
	_ = rID

	_, err = roleSvc.ListPermissionIds(platCtx, nil)
	require.Error(t, err)
	_, err = roleSvc.ListPermissionIds(platCtx, &permissionV1.ListPermissionIdsRequest{QueryBy: &permissionV1.ListPermissionIdsRequest_RoleId{RoleId: rID}})
	require.NoError(t, err)
	_, err = roleSvc.ListPermissionIds(tenantCtx, &permissionV1.ListPermissionIdsRequest{QueryBy: &permissionV1.ListPermissionIdsRequest_RoleCode{RoleCode: rCode}})
	require.NoError(t, err)
	_, err = roleSvc.ListPermissionIds(tenantCtx, &permissionV1.ListPermissionIdsRequest{RoleIds: []int64{rID}, RoleCodes: []string{rCode}})
	require.NoError(t, err)

	_, err = roleSvc.ListPermissionIds(platCtx, &permissionV1.ListPermissionIdsRequest{QueryBy: &permissionV1.ListPermissionIdsRequest_UserId{UserId: 1}})
	require.NoError(t, err)
	urResp, err := roleSvc.ListUserRoleIDs(platCtx, &permissionV1.ListUserRoleIDsRequest{QueryBy: &permissionV1.ListUserRoleIDsRequest_UserId{UserId: 1}})
	require.NoError(t, err)
	assert.NotEmpty(t, urResp.GetRoleIds())

	_, err = roleSvc.AssignRolesToUser(platCtx, nil)
	require.Error(t, err)
	_, err = roleSvc.AssignRolesToUser(platCtx, &permissionV1.AssignRolesToUserRequest{UserId: 1, RoleIds: []int64{rID}})
	require.NoError(t, err)

	// UserCredentialService
	ucSvc := NewUserCredentialService(bctx, credRepo)
	_, err = ucSvc.Create(ctx, &authenticationV1.CreateUserCredentialRequest{
		Data: &authenticationV1.UserCredential{
			UserId:         trans.Ptr(int64(1)),
			IdentityType:   authenticationV1.UserCredential_EMAIL.Enum(),
			Identifier:     trans.Ptr("cred@example.com"),
			CredentialType: authenticationV1.UserCredential_PASSWORD_HASH.Enum(),
			Credential:     trans.Ptr("CredPass123!"),
			Status:         authenticationV1.UserCredential_ENABLED.Enum(),
		},
	})
	require.NoError(t, err)
	gotUC, err := ucSvc.GetByIdentifier(ctx, &authenticationV1.GetUserCredentialByIdentifierRequest{
		IdentityType: authenticationV1.UserCredential_EMAIL,
		Identifier:   "cred@example.com",
	})
	require.NoError(t, err)
	assert.Equal(t, int64(1), gotUC.GetUserId())
	_, err = ucSvc.VerifyCredential(ctx, &authenticationV1.VerifyCredentialRequest{
		IdentityType: authenticationV1.UserCredential_EMAIL,
		Identifier:   "cred@example.com",
		Credential:   "CredPass123!",
	})
	require.NoError(t, err)
	_, err = ucSvc.Update(ctx, &authenticationV1.UpdateUserCredentialRequest{
		Id:         gotUC.GetId(),
		Data:       &authenticationV1.UserCredential{Id: gotUC.GetId(), Status: authenticationV1.UserCredential_DISABLED.Enum()},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"status"}},
	})
	require.NoError(t, err)
	_, err = ucSvc.Delete(ctx, &authenticationV1.DeleteUserCredentialRequest{QueryBy: &authenticationV1.DeleteUserCredentialRequest_Id{Id: gotUC.GetId()}})
	require.NoError(t, err)

	// TenantService.SelfRegisterTenant
	locRepo := data.NewLocationRepo(bctx, ec)
	whSvc := NewWarehouseService(bctx, data.NewWarehouseRepo(bctx, ec), locRepo)
	prodSvc := NewProductService(bctx, data.NewProductRepo(bctx, ec))
	supSvc := NewSupplierService(bctx, data.NewSupplierRepo(bctx, ec))
	custSvc := NewCustomerService(bctx, data.NewCustomerRepo(bctx, ec))
	tenantSvc := NewTenantService(bctx, tenantRepo, userRepo, credRepo, roleRepo, locRepo, whSvc, prodSvc, supSvc, custSvc)

	_, err = tenantSvc.SelfRegisterTenant(ctx, nil)
	require.Error(t, err)
	_, err = tenantSvc.SelfRegisterTenant(ctx, &identityV1.SelfRegisterTenantRequest{TenantName: "A", TenantCode: "a", AdminUsername: "u", Password: "123"})
	require.Error(t, err)
	_, err = tenantSvc.SelfRegisterTenant(ctx, &identityV1.SelfRegisterTenantRequest{
		TenantName:    "SelfCo",
		TenantCode:    "self-co",
		AdminUsername: "owner",
		Password:      "OwnerPass123!",
	})
	require.NoError(t, err)

	// --- 3. DictTypeService.Delete & DictEntryService.ListByTypeCode ---
	deRepo := data.NewDictEntryRepo(bctx, ec, data.NewDictEntryI18nRepo(bctx, ec))
	dtRepo := data.NewDictTypeRepo(bctx, ec, deRepo)
	dtSvc := NewDictTypeService(bctx, dtRepo)
	deSvc := NewDictEntryService(bctx, deRepo)

	_, err = deSvc.ListByTypeCode(ctx, &dictV1.ListDictEntryByTypeCodeRequest{TypeCode: ""})
	require.Error(t, err)
	_, err = deSvc.ListByTypeCode(ctx, &dictV1.ListDictEntryByTypeCodeRequest{TypeCode: "COLOR"})
	require.NoError(t, err)
	_, err = dtSvc.Delete(ctx, nil)
	require.Error(t, err)
	_, err = dtSvc.Delete(ctx, &dictV1.DeleteDictTypeRequest{Ids: []int64{99999}})
	require.NoError(t, err)
}
