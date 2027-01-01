package service

import (
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/password"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	"go-wind-erp/app/core/service/internal/data"
	appViewer "go-wind-erp/pkg/entgo/viewer"

	approvalV1 "go-wind-erp/api/gen/go/approval/service/v1"
	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	inventoryV1 "go-wind-erp/api/gen/go/inventory/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
	procurementV1 "go-wind-erp/api/gen/go/procurement/service/v1"
	salesV1 "go-wind-erp/api/gen/go/sales/service/v1"
)

func TestCoreServices_Batch16_UserApiRoleApprovalReturns(t *testing.T) {
	ctx, bctx, ec := newCoreTestEnv(t)
	userCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 0, 0, "", 0))
	tCtx := appViewer.NewAnonymousTenantViewerContext(ctx, 1, "t1")

	// --- 1. UserService helpers ---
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
	posRepo := data.NewPositionRepo(bctx, ec)
	orgRepo := data.NewOrgUnitRepo(bctx, ec)
	fileRepo := data.NewFileRepo(bctx, ec)

	roleSvc := NewRoleService(bctx, roleRepo, tenantRepo, userRoleRepo, userRepo)
	userSvc := NewUserService(bctx, userRepo, roleRepo, credRepo, posRepo, orgRepo, tenantRepo, memRepo, nil, fileRepo, nil, nil)

	// parseAvatarKey
	f, n, e := parseAvatarKey("")
	assert.Equal(t, "/", f)
	assert.Equal(t, "", n)
	assert.Equal(t, "", e)
	f, n, e = parseAvatarKey("avatars/u1.png")
	assert.Equal(t, "avatars", f)
	assert.Equal(t, "u1", n)
	assert.Equal(t, "png", e)
	f, n, e = parseAvatarKey("avatar")
	assert.Equal(t, "/", f)
	assert.Equal(t, "avatar", n)
	assert.Equal(t, "", e)

	// recordAvatarAsset
	require.NoError(t, userSvc.recordAvatarAsset(userCtx, 1, 1, "me.png", minio.UploadInfo{
		Bucket: "avatars", Key: "2026/me.png", Size: 42,
	}, "https://example.com/avatars/2026/me.png"))

	// queryUserIDsByRelationIDs
	ids, err := userSvc.queryUserIDsByRelationIDs(userCtx, nil, nil, nil)
	require.NoError(t, err)
	assert.Nil(t, ids)
	_, err = userSvc.queryUserIDsByRelationIDsUserTenantRelationOneToMany(userCtx, nil, nil, nil)
	require.Error(t, err)
	ids, err = userSvc.queryUserIDsByRelationIDs(userCtx, []int64{1}, nil, nil)
	require.NoError(t, err)
	assert.NotNil(t, ids)

	// fetchRelationInfo via List
	uList, err := userSvc.List(userCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.NotEmpty(t, uList.Items)

	// Create org unit + position + user with relations to exercise extractRelationIDs / fetchRelationInfo / bindRelations
	orgSvc := NewOrgUnitService(bctx, orgRepo, userRepo)
	_, err = orgSvc.Create(userCtx, &identityV1.CreateOrgUnitRequest{Data: &identityV1.OrgUnit{Name: trans.Ptr("Dept16")}})
	require.NoError(t, err)
	posSvc := NewPositionService(bctx, posRepo, orgRepo)
	_, err = posSvc.Create(userCtx, &identityV1.CreatePositionRequest{Data: &identityV1.Position{Name: trans.Ptr("Pos16"), Code: trans.Ptr("POS-16")}})
	require.NoError(t, err)
	orgs, err := orgSvc.List(userCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	poss, err := posSvc.List(userCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = userSvc.Create(userCtx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{
			Username:   trans.Ptr("reluser16"),
			Nickname:   trans.Ptr("Rel16"),
			Status:     identityV1.User_NORMAL.Enum(),
			OrgUnitIds: []int64{orgs.Items[0].GetId()},
			PositionIds: []int64{poss.Items[0].GetId()},
			RoleIds:    []int64{1},
		},
		Password: trans.Ptr("Pass12345!"),
	})
	require.NoError(t, err)
	_, err = userSvc.List(userCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)

	// --- 2. RoleService Update/Delete + cycle/parent checks ---
	_, err = roleSvc.Create(userCtx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{Name: trans.Ptr("R16A"), Code: trans.Ptr("r16a"), Status: permissionV1.Role_ON.Enum()},
	})
	require.NoError(t, err)
	_, err = roleSvc.Create(userCtx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{Name: trans.Ptr("R16B"), Code: trans.Ptr("r16b"), Status: permissionV1.Role_ON.Enum()},
	})
	require.NoError(t, err)
	roles, err := roleSvc.List(userCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	var rAID, rBID int64
	for _, r := range roles.Items {
		if r.GetCode() == "r16a" {
			rAID = r.GetId()
		}
		if r.GetCode() == "r16b" {
			rBID = r.GetId()
		}
	}
	require.NotZero(t, rAID)
	require.NotZero(t, rBID)
	// Self-parent rejected
	_, err = roleSvc.Update(userCtx, &permissionV1.UpdateRoleRequest{
		Id:         rAID,
		Data:       &permissionV1.Role{Id: trans.Ptr(rAID), ParentId: trans.Ptr(rAID)},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"parent_id"}},
	})
	require.Error(t, err)
	// Valid parent A -> B
	_, err = roleSvc.Update(userCtx, &permissionV1.UpdateRoleRequest{
		Id:         rBID,
		Data:       &permissionV1.Role{Id: trans.Ptr(rBID), ParentId: trans.Ptr(rAID), Name: trans.Ptr("R16B2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"parent_id", "name"}},
	})
	require.NoError(t, err)
	// Cycle A -> B -> A rejected
	_, err = roleSvc.Update(userCtx, &permissionV1.UpdateRoleRequest{
		Id:         rAID,
		Data:       &permissionV1.Role{Id: trans.Ptr(rAID), ParentId: trans.Ptr(rBID)},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"parent_id"}},
	})
	require.Error(t, err)
	// Delete B then A
	_, err = roleSvc.Delete(userCtx, &permissionV1.DeleteRoleRequest{QueryBy: &permissionV1.DeleteRoleRequest_Id{Id: rBID}})
	require.NoError(t, err)
	_, err = roleSvc.Delete(userCtx, &permissionV1.DeleteRoleRequest{QueryBy: &permissionV1.DeleteRoleRequest_Id{Id: rAID}})
	require.NoError(t, err)

	// --- 3. ApiService.SyncApis ---
	apiRepo := data.NewApiRepo(bctx, ec)
	apiSvc := NewApiService(bctx, apiRepo)
	_, err = apiSvc.SyncApis(userCtx, &permissionV1.SyncApisRequest{
		Apis: []*permissionV1.Api{
			{Path: trans.Ptr("/api/v1/sync1"), Method: trans.Ptr("GET"), Module: trans.Ptr("m")},
		},
	})
	require.NoError(t, err)
	_, err = apiSvc.Create(userCtx, nil)
	require.Error(t, err)
	_, err = apiSvc.Update(userCtx, nil)
	require.Error(t, err)

	// --- 4. Multi-step ApprovalFlow + notifier ---
	recRepo := data.NewInternalMessageRecipientRepo(bctx, ec)
	msgRepo := data.NewInternalMessageRepo(bctx, ec, recRepo)
	afRepo := data.NewApprovalFlowRepo(bctx, ec)
	aprRepo := data.NewApprovalRequestRepo(bctx, ec)
	poRepo := data.NewPurchaseOrderRepo(bctx, ec)
	soRepo := data.NewSalesOrderRepo(bctx, ec)
	apRepo := data.NewPayableRepo(bctx, ec)
	arRepo := data.NewReceivableRepo(bctx, ec)
	sqRepo := data.NewStockQuantRepo(bctx, ec)
	locRepo := data.NewLocationRepo(bctx, ec)
	spRepo := data.NewStockPickingRepo(bctx, ec, data.NewStockMoveRepo(bctx, ec))
	accRepo := data.NewAccountRepo(bctx, ec)
	accRepo.SeedIfEmpty(tCtx)
	jRepo := data.NewJournalRepo(bctx, ec, accRepo)
	jp := newJournalPoster(jRepo, log.NewHelper(log.DefaultLogger))
	bg := NewBillingGuard(bctx, data.NewSubscriptionRepo(bctx, ec), data.NewPlanRepo(bctx, ec), nil, poRepo, soRepo)
	poSvc := NewPurchaseOrderService(bctx, poRepo, aprRepo, apRepo, bg, sqRepo, locRepo, spRepo)
	soSvc := NewSalesOrderService(bctx, soRepo, aprRepo, arRepo, data.NewCustomerRepo(bctx, ec), bg, locRepo, spRepo, jp)
	pmSvc := NewPaymentService(bctx, data.NewPaymentRepo(bctx, ec), apRepo, aprRepo, jp)
	rcSvc := NewReceiptService(bctx, data.NewReceiptRepo(bctx, ec), arRepo, aprRepo, jp)
	aprSvc := NewApprovalRequestService(bctx, aprRepo, afRepo, poSvc, soSvc, pmSvc, rcSvc, msgRepo, recRepo)

	// Seed real lead/director roles & assign to users 2 and 3 in tenant 1
	leadRole, err := ec.Client().Role.Create().SetName("Lead").SetCode("lead").SetTenantID(1).SetStatus("ON").Save(tCtx)
	require.NoError(t, err)
	dirRole, err := ec.Client().Role.Create().SetName("Director").SetCode("director").SetTenantID(1).SetStatus("ON").Save(tCtx)
	require.NoError(t, err)
	_, err = ec.Client().UserRole.Create().SetUserID(2).SetRoleID(leadRole.ID).SetTenantID(1).Save(tCtx)
	require.NoError(t, err)
	_, err = ec.Client().UserRole.Create().SetUserID(3).SetRoleID(dirRole.ID).SetTenantID(1).Save(tCtx)
	require.NoError(t, err)

	// Seed a 2-step approval flow for OTHER biz type
	err = afRepo.Create(tCtx, &approvalV1.ApprovalFlow{
		Name:    trans.Ptr("TwoStep"),
		BizType: trans.Ptr("OTHER"),
		Status:  trans.Ptr("ACTIVE"),
		Steps: []*approvalV1.ApprovalFlowStep{
			{Seq: trans.Ptr(uint32(1)), Name: trans.Ptr("Lead"), RoleCode: trans.Ptr("lead")},
			{Seq: trans.Ptr(uint32(2)), Name: trans.Ptr("Director"), RoleCode: trans.Ptr("director")},
		},
	})
	require.NoError(t, err)
	creatorCtx := viewer.WithContext(tCtx, appViewer.NewUserViewer(1, 1, 0, "", 0))
	step1Ctx := viewer.WithContext(tCtx, appViewer.NewUserViewer(2, 1, 0, "", 0))
	step2Ctx := viewer.WithContext(tCtx, appViewer.NewUserViewer(3, 1, 0, "", 0))

	_, err = aprSvc.Create(creatorCtx, &approvalV1.CreateApprovalRequestRequest{
		Data: &approvalV1.ApprovalRequest{Title: trans.Ptr("TwoStepReq"), BizType: trans.Ptr("OTHER")},
	})
	require.NoError(t, err)
	aList, err := aprSvc.List(tCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, aList.Items, 1)
	reqID := aList.Items[0].GetId()
	// Step 1 approve -> advances to step 2 (or finalizes if flow snapshot not matched)
	_, err = aprSvc.Approve(step1Ctx, &approvalV1.ApproveApprovalRequestRequest{Id: reqID, Comment: trans.Ptr("ok1")})
	require.NoError(t, err)
	_, _ = aprSvc.Approve(step2Ctx, &approvalV1.ApproveApprovalRequestRequest{Id: reqID, Comment: trans.Ptr("ok2")})

	// --- 5. StockPickingService CreateSalesReturn & CreatePurchaseReturn ---
	require.NoError(t, locRepo.CreateSupplierLocation(tCtx))
	require.NoError(t, locRepo.CreateCustomerLocation(tCtx))
	require.NoError(t, locRepo.CreateInventoryLossLocation(tCtx))
	whSvc := NewWarehouseService(bctx, data.NewWarehouseRepo(bctx, ec), locRepo)
	_, err = whSvc.Create(tCtx, &inventoryV1.CreateWarehouseRequest{Data: &inventoryV1.Warehouse{Code: trans.Ptr("WH-RET"), Name: trans.Ptr("Ret WH")}})
	require.NoError(t, err)
	pickingSvc := NewStockPickingService(bctx, spRepo, sqRepo, data.NewStockMoveLineRepo(bctx, ec), data.NewStockLotRepo(bctx, ec), jp, poRepo, soRepo, arRepo, apRepo, aprRepo, locRepo, msgRepo, recRepo)

	_, err = soRepo.Create(tCtx, &salesV1.CreateSalesOrderRequest{
		Data: &salesV1.SalesOrder{
			CustomerCode:  trans.Ptr("CRET"),
			WarehouseCode: trans.Ptr("WH-RET"),
			Items:         []*salesV1.SalesOrderItem{{SkuCode: trans.Ptr("SRET"), Quantity: trans.Ptr(int64(5)), UnitPrice: trans.Ptr(int64(10))}},
		},
	})
	require.NoError(t, err)
	soList, err := soRepo.List(tCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	soID := soList.Items[0].GetId()
	soDTO, err := soRepo.Get(tCtx, &salesV1.GetSalesOrderRequest{QueryBy: &salesV1.GetSalesOrderRequest_Id{Id: soID}})
	require.NoError(t, err)
	soItemID := soDTO.GetItems()[0].GetId()
	// Exceeds fulfilled (0 < 1) -> error
	_, err = pickingSvc.CreateSalesReturn(tCtx, &inventoryV1.CreateSalesReturnRequest{
		SalesOrderId: soID,
		Items:        []*inventoryV1.SalesReturnItem{{SalesOrderItemId: soItemID, Quantity: 1}},
	})
	require.Error(t, err)

	_, err = poRepo.Create(tCtx, &procurementV1.CreatePurchaseOrderRequest{
		Data: &procurementV1.PurchaseOrder{
			SupplierCode:  trans.Ptr("SRET"),
			WarehouseCode: trans.Ptr("WH-RET"),
			Items:         []*procurementV1.PurchaseOrderItem{{SkuCode: trans.Ptr("PRET"), Quantity: trans.Ptr(int64(5)), UnitPrice: trans.Ptr(int64(10))}},
		},
	})
	require.NoError(t, err)
	poList, err := poRepo.List(tCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	poID := poList.Items[0].GetId()
	poDTO, err := poRepo.Get(tCtx, &procurementV1.GetPurchaseOrderRequest{QueryBy: &procurementV1.GetPurchaseOrderRequest_Id{Id: poID}})
	require.NoError(t, err)
	poItemID := poDTO.GetItems()[0].GetId()
	// Exceeds received (0 < 1) -> error
	_, err = pickingSvc.CreatePurchaseReturn(tCtx, &inventoryV1.CreatePurchaseReturnRequest{
		PurchaseOrderId: poID,
		Items:           []*inventoryV1.PurchaseReturnItem{{PurchaseOrderItemId: poItemID, Quantity: 1}},
	})
	require.Error(t, err)
}
