package service

import (
	"testing"

	"github.com/go-kratos/kratos/v2/log"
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

	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	internalMessageV1 "go-wind-erp/api/gen/go/internal_message/service/v1"
	inventoryV1 "go-wind-erp/api/gen/go/inventory/service/v1"
	procurementV1 "go-wind-erp/api/gen/go/procurement/service/v1"
	salesV1 "go-wind-erp/api/gen/go/sales/service/v1"
)

func TestCoreServices_Batch20_Over70(t *testing.T) {
	ctx, bctx, ec := newCoreTestEnv(t)
	userCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 0, 0, "", 0))
	tCtx := appViewer.NewAnonymousTenantViewerContext(ctx, 1, "t1")
	creatorCtx := viewer.WithContext(tCtx, appViewer.NewUserViewer(1, 1, 0, "", 0))
	approverCtx := viewer.WithContext(tCtx, appViewer.NewUserViewer(2, 1, 0, "", 0))

	// --- 1. AuthN authorizeAndEnrichUserTokenPayloadUserTenantRelationOneToOne with backend access perm ---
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
	orgRepo := data.NewOrgUnitRepo(bctx, ec)
	posRepo := data.NewPositionRepo(bctx, ec)

	permSvc := NewPermissionService(bctx, permRepo, data.NewPermissionGroupRepo(bctx, ec), data.NewMenuRepo(bctx, ec), data.NewApiRepo(bctx, ec), roleRepo)
	roleSvc := NewRoleService(bctx, roleRepo, tenantRepo, userRoleRepo, userRepo)
	userSvc := NewUserService(bctx, userRepo, roleRepo, credRepo, posRepo, orgRepo, tenantRepo, memRepo, nil, data.NewFileRepo(bctx, ec), nil, nil)
	authSvc := NewAuthenticationService(bctx, nil, credRepo, userRepo, roleRepo, tenantRepo, permRepo)

	// Look up the seeded backend access permission & attach to role 1 -> user 1 passes resolveUserAuthority
	pList, err := permSvc.List(userCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	var accessPermID int64
	for _, p := range pList.Items {
		if p.GetCode() == constants.SystemAccessBackendPermissionCode {
			accessPermID = p.GetId()
		}
	}
	if accessPermID > 0 {
		_, _ = ec.Client().RolePermission.Create().SetRoleID(1).SetPermissionID(accessPermID).SetTenantID(0).Save(userCtx)
	}
	payload := &authenticationV1.UserTokenPayload{}
	_ = authSvc.authorizeAndEnrichUserTokenPayloadUserTenantRelationOneToOne(userCtx, 1, 0, payload)
	// Also test disabled/missing tenant branch
	err = authSvc.authorizeAndEnrichUserTokenPayloadUserTenantRelationOneToOne(userCtx, 1, 99999, &authenticationV1.UserTokenPayload{})
	require.Error(t, err)

	// --- 2. UserService List with Query filter (org_unit_id / position_id / role_id), Update with Password ---
	_, err = userSvc.List(userCtx, &paginationV1.PagingRequest{
		FilteringType: &paginationV1.PagingRequest_Query{Query: `{"role_id":1}`},
	})
	require.NoError(t, err)
	_, err = userSvc.List(userCtx, &paginationV1.PagingRequest{
		FilteringType: &paginationV1.PagingRequest_Query{Query: `{"org_unit_id":1,"position_id":1}`},
	})
	require.NoError(t, err)

	_, err = userSvc.Create(userCtx, &identityV1.CreateUserRequest{
		Data:     &identityV1.User{Username: trans.Ptr("u20"), Nickname: trans.Ptr("U20"), Status: identityV1.User_NORMAL.Enum()},
		Password: trans.Ptr("InitPass123!"),
	})
	require.NoError(t, err)
	uL, err := userSvc.List(userCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	var u20ID int64
	for _, u := range uL.Items {
		if u.GetUsername() == "u20" {
			u20ID = u.GetId()
		}
	}
	require.NotZero(t, u20ID)
	_, err = userSvc.Update(userCtx, &identityV1.UpdateUserRequest{
		Id:         u20ID,
		Data:       &identityV1.User{Id: trans.Ptr(u20ID), Nickname: trans.Ptr("U20v2")},
		Password:   trans.Ptr("UpdPass123!"),
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"nickname"}},
	})
	require.NoError(t, err)

	// --- 3. OrgUnitService, PositionService, RoleService, InternalMessageService relation enrichment ---
	orgSvc := NewOrgUnitService(bctx, orgRepo, userRepo)
	_, err = orgSvc.Create(userCtx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{Name: trans.Ptr("Root20"), LeaderId: trans.Ptr(int64(1))},
	})
	require.NoError(t, err)
	oList, err := orgSvc.List(userCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.NotEmpty(t, oList.Items)

	posSvc := NewPositionService(bctx, posRepo, orgRepo)
	_, err = posSvc.Create(userCtx, &identityV1.CreatePositionRequest{
		Data: &identityV1.Position{Name: trans.Ptr("Mgr20"), Code: trans.Ptr("MGR-20"), OrgUnitId: trans.Ptr(oList.Items[0].GetId())},
	})
	require.NoError(t, err)
	posList, err := posSvc.List(userCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.NotEmpty(t, posList.Items)

	_, err = roleSvc.List(userCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)

	recRepo := data.NewInternalMessageRecipientRepo(bctx, ec)
	msgRepo := data.NewInternalMessageRepo(bctx, ec, recRepo)
	catRepo := data.NewInternalMessageCategoryRepo(bctx, ec)
	imSvc := NewInternalMessageService(bctx, msgRepo, catRepo, recRepo, userRepo)
	err = catRepo.Create(userCtx, &internalMessageV1.CreateInternalMessageCategoryRequest{
		Data: &internalMessageV1.InternalMessageCategory{Name: trans.Ptr("Cat20"), Code: trans.Ptr("cat20")},
	})
	require.NoError(t, err)
	cList, err := catRepo.List(userCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = imSvc.CreateMessage(userCtx, &internalMessageV1.CreateInternalMessageRequest{
		Data: &internalMessageV1.InternalMessage{
			Title:      trans.Ptr("CatMsg20"),
			Content:    trans.Ptr("body"),
			CategoryId: trans.Ptr(cList.Items[0].GetId()),
			SenderId:   trans.Ptr(int64(1)),
		},
	})
	require.NoError(t, err)
	mList, err := imSvc.ListMessage(userCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.NotEmpty(t, mList.Items)
	_, err = imSvc.UpdateMessage(userCtx, nil)
	require.Error(t, err)
	_, err = imSvc.DeleteMessage(userCtx, nil)
	require.Error(t, err)
	_, err = imSvc.RevokeMessage(userCtx, nil)
	require.Error(t, err)

	// --- 4. StockPicking Validate on OUTGOING picking + CreateSalesReturn & CreatePurchaseReturn happy path ---
	locRepo := data.NewLocationRepo(bctx, ec)
	require.NoError(t, locRepo.CreateSupplierLocation(tCtx))
	require.NoError(t, locRepo.CreateCustomerLocation(tCtx))
	require.NoError(t, locRepo.CreateInventoryLossLocation(tCtx))
	whSvc := NewWarehouseService(bctx, data.NewWarehouseRepo(bctx, ec), locRepo)
	_, err = whSvc.Create(tCtx, &inventoryV1.CreateWarehouseRequest{Data: &inventoryV1.Warehouse{Code: trans.Ptr("WH-20"), Name: trans.Ptr("WH20")}})
	require.NoError(t, err)

	poRepo := data.NewPurchaseOrderRepo(bctx, ec)
	soRepo := data.NewSalesOrderRepo(bctx, ec)
	aprRepo := data.NewApprovalRequestRepo(bctx, ec)
	apRepo := data.NewPayableRepo(bctx, ec)
	arRepo := data.NewReceivableRepo(bctx, ec)
	sqRepo := data.NewStockQuantRepo(bctx, ec)
	spRepo := data.NewStockPickingRepo(bctx, ec, data.NewStockMoveRepo(bctx, ec))
	accRepo := data.NewAccountRepo(bctx, ec)
	accRepo.SeedIfEmpty(tCtx)
	jRepo := data.NewJournalRepo(bctx, ec, accRepo)
	jp := newJournalPoster(jRepo, log.NewHelper(log.DefaultLogger))
	bg := NewBillingGuard(bctx, data.NewSubscriptionRepo(bctx, ec), data.NewPlanRepo(bctx, ec), nil, poRepo, soRepo)
	poSvc := NewPurchaseOrderService(bctx, poRepo, aprRepo, apRepo, bg, sqRepo, locRepo, spRepo)
	soSvc := NewSalesOrderService(bctx, soRepo, aprRepo, arRepo, data.NewCustomerRepo(bctx, ec), bg, locRepo, spRepo, jp)
	pickingSvc := NewStockPickingService(bctx, spRepo, sqRepo, data.NewStockMoveLineRepo(bctx, ec), data.NewStockLotRepo(bctx, ec), jp, poRepo, soRepo, arRepo, apRepo, aprRepo, locRepo, msgRepo, recRepo)

	// PO inbound -> validate (now stock=10, po.received=10)
	_, err = poSvc.Create(creatorCtx, &procurementV1.CreatePurchaseOrderRequest{
		Data: &procurementV1.PurchaseOrder{
			SupplierCode: trans.Ptr("S20"), WarehouseCode: trans.Ptr("WH-20"),
			Items: []*procurementV1.PurchaseOrderItem{{SkuCode: trans.Ptr("SKU-20"), Quantity: trans.Ptr(int64(10)), UnitPrice: trans.Ptr(int64(20))}},
		},
	})
	require.NoError(t, err)
	poList, err := poSvc.List(tCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	poID := poList.Items[0].GetId()
	_, err = poSvc.Submit(creatorCtx, &procurementV1.SubmitPurchaseOrderRequest{Id: poID})
	require.NoError(t, err)
	_, err = poSvc.Approve(approverCtx, &procurementV1.ApprovePurchaseOrderRequest{Id: poID})
	require.NoError(t, err)
	pkL, err := pickingSvc.List(tCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	inID := pkL.Items[0].GetId()
	_, err = pickingSvc.Confirm(tCtx, &inventoryV1.ConfirmStockPickingRequest{Id: inID})
	require.NoError(t, err)
	_, err = pickingSvc.Validate(tCtx, &inventoryV1.ValidateStockPickingRequest{Id: inID})
	require.NoError(t, err)

	// SO outbound -> validate (now stock=6, so.fulfilled=4)
	_, err = soSvc.Create(creatorCtx, &salesV1.CreateSalesOrderRequest{
		Data: &salesV1.SalesOrder{
			CustomerCode: trans.Ptr("C20"), WarehouseCode: trans.Ptr("WH-20"),
			Items: []*salesV1.SalesOrderItem{{SkuCode: trans.Ptr("SKU-20"), Quantity: trans.Ptr(int64(4)), UnitPrice: trans.Ptr(int64(50))}},
		},
	})
	require.NoError(t, err)
	soList, err := soSvc.List(tCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	soID := soList.Items[0].GetId()
	_, err = soSvc.Submit(creatorCtx, &salesV1.SubmitSalesOrderRequest{Id: soID})
	require.NoError(t, err)
	_, err = soSvc.Approve(approverCtx, &salesV1.ApproveSalesOrderRequest{Id: soID})
	require.NoError(t, err)
	pkL2, err := pickingSvc.List(tCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	var outID int64
	for _, p := range pkL2.Items {
		if p.GetId() != inID {
			outID = p.GetId()
		}
	}
	require.NotZero(t, outID)
	_, err = pickingSvc.Confirm(tCtx, &inventoryV1.ConfirmStockPickingRequest{Id: outID})
	require.NoError(t, err)
	_, err = pickingSvc.Validate(tCtx, &inventoryV1.ValidateStockPickingRequest{Id: outID})
	require.NoError(t, err)

	// CreateSalesReturn & CreatePurchaseReturn happy path!
	poDTO, err := poRepo.Get(tCtx, &procurementV1.GetPurchaseOrderRequest{QueryBy: &procurementV1.GetPurchaseOrderRequest_Id{Id: poID}})
	require.NoError(t, err)
	_, err = pickingSvc.CreatePurchaseReturn(tCtx, &inventoryV1.CreatePurchaseReturnRequest{
		PurchaseOrderId: poID,
		Items:           []*inventoryV1.PurchaseReturnItem{{PurchaseOrderItemId: poDTO.GetItems()[0].GetId(), Quantity: 1}},
	})
	require.NoError(t, err)

	soDTO, err := soRepo.Get(tCtx, &salesV1.GetSalesOrderRequest{QueryBy: &salesV1.GetSalesOrderRequest_Id{Id: soID}})
	require.NoError(t, err)
	_, err = pickingSvc.CreateSalesReturn(tCtx, &inventoryV1.CreateSalesReturnRequest{
		SalesOrderId: soID,
		Items:        []*inventoryV1.SalesReturnItem{{SalesOrderItemId: soDTO.GetItems()[0].GetId(), Quantity: 1}},
	})
	require.NoError(t, err)
}
