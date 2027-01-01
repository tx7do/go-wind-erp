package service

import (
	"testing"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/password"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"go-wind-erp/app/core/service/internal/data"

	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
	financeV1 "go-wind-erp/api/gen/go/finance/service/v1"
	inventoryV1 "go-wind-erp/api/gen/go/inventory/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
	procurementV1 "go-wind-erp/api/gen/go/procurement/service/v1"
)

func TestCoreServices_Batch14_POReceivableLocationStockPermCred(t *testing.T) {
	ctx, bctx, ec := newCoreTestEnv(t)

	// --- 1. PurchaseOrderService Update & Delete ---
	poRepo := data.NewPurchaseOrderRepo(bctx, ec)
	soRepo := data.NewSalesOrderRepo(bctx, ec)
	aprRepo := data.NewApprovalRequestRepo(bctx, ec)
	apRepo := data.NewPayableRepo(bctx, ec)
	sqRepo := data.NewStockQuantRepo(bctx, ec)
	locRepo := data.NewLocationRepo(bctx, ec)
	spRepo := data.NewStockPickingRepo(bctx, ec, data.NewStockMoveRepo(bctx, ec))
	bg := NewBillingGuard(bctx, data.NewSubscriptionRepo(bctx, ec), data.NewPlanRepo(bctx, ec), nil, poRepo, soRepo)
	poSvc := NewPurchaseOrderService(bctx, poRepo, aprRepo, apRepo, bg, sqRepo, locRepo, spRepo)

	_, err := poSvc.Create(ctx, &procurementV1.CreatePurchaseOrderRequest{
		Data: &procurementV1.PurchaseOrder{
			SupplierCode:  trans.Ptr("SUP-14"),
			WarehouseCode: trans.Ptr("WH-14"),
			Items:         []*procurementV1.PurchaseOrderItem{{SkuCode: trans.Ptr("SKU-14"), Quantity: trans.Ptr(int64(5)), UnitPrice: trans.Ptr(int64(10))}},
		},
	})
	require.NoError(t, err)
	poList, err := poSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, poList.Items, 1)
	poID := poList.Items[0].GetId()
	_, err = poSvc.Update(ctx, nil)
	require.Error(t, err)
	_, err = poSvc.Update(ctx, &procurementV1.UpdatePurchaseOrderRequest{
		Id: poID,
		Data: &procurementV1.PurchaseOrder{
			Id:            trans.Ptr(poID),
			SupplierCode:  trans.Ptr("SUP-14"),
			WarehouseCode: trans.Ptr("WH-14"),
			Remark:        trans.Ptr("updated"),
			Items:         []*procurementV1.PurchaseOrderItem{{SkuCode: trans.Ptr("SKU-14"), Quantity: trans.Ptr(int64(5)), UnitPrice: trans.Ptr(int64(10))}},
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"remark"}},
	})
	require.NoError(t, err)
	_, err = poSvc.Delete(ctx, nil)
	require.Error(t, err)
	_, err = poSvc.Delete(ctx, &procurementV1.DeletePurchaseOrderRequest{QueryBy: &procurementV1.DeletePurchaseOrderRequest_Id{Id: poID}})
	require.NoError(t, err)

	// --- 2. ReceivableService AgingReport/Cancel/Delete + ReceiptService Create/Apply/Reject ---
	accRepo := data.NewAccountRepo(bctx, ec)
	accRepo.SeedIfEmpty(ctx)
	jRepo := data.NewJournalRepo(bctx, ec, accRepo)
	jp := newJournalPoster(jRepo, log.NewHelper(log.DefaultLogger))
	arRepo := data.NewReceivableRepo(bctx, ec)
	rcRepo := data.NewReceiptRepo(bctx, ec)
	arSvc := NewReceivableService(bctx, arRepo)
	rcSvc := NewReceiptService(bctx, rcRepo, arRepo, aprRepo, jp)

	due := timestamppb.New(time.Now().Add(7 * 24 * time.Hour))
	_, err = arSvc.Create(ctx, &financeV1.CreateReceivableRequest{
		Data: &financeV1.Receivable{CustomerCode: trans.Ptr("CUST-14"), Amount: trans.Ptr(int64(200)), DueDate: due},
	})
	require.NoError(t, err)
	_, err = arSvc.Create(ctx, &financeV1.CreateReceivableRequest{
		Data: &financeV1.Receivable{CustomerCode: trans.Ptr("CUST-14B"), Amount: trans.Ptr(int64(50)), DueDate: due},
	})
	require.NoError(t, err)
	arList, err := arSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, arList.Items, 2)
	arID, arCancelID := arList.Items[0].GetId(), arList.Items[1].GetId()
	_, err = arSvc.AgingReport(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	_, err = arSvc.Cancel(ctx, nil)
	require.Error(t, err)
	_, err = arSvc.Cancel(ctx, &financeV1.CancelReceivableRequest{Id: arCancelID})
	require.NoError(t, err)

	_, err = rcSvc.Create(ctx, nil)
	require.Error(t, err)
	_, err = rcSvc.Create(ctx, &financeV1.CreateReceiptRequest{
		Data: &financeV1.Receipt{ReceivableId: trans.Ptr(arID), Amount: trans.Ptr(int64(80)), Method: financeV1.Receipt_BANK_TRANSFER.Enum()},
	})
	require.NoError(t, err)
	rcList, err := rcSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, rcList.Items, 1)
	_ = rcSvc.ApplyApproved(ctx, rcList.Items[0].GetId())
	_ = rcSvc.RejectApplied(ctx, 99999)

	// --- 3. LocationService CRUD ---
	locSvc := NewLocationService(bctx, locRepo)
	_, err = locSvc.Create(ctx, nil)
	require.Error(t, err)
	_, err = locSvc.Create(ctx, &inventoryV1.CreateLocationRequest{
		Data: &inventoryV1.StockLocation{Name: trans.Ptr("Bin-A"), Usage: inventoryV1.StockLocation_INTERNAL.Enum()},
	})
	require.NoError(t, err)
	lList, err := locSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.NotEmpty(t, lList.Items)
	locID := lList.Items[0].GetId()
	gotLoc, err := locSvc.Get(ctx, &inventoryV1.GetLocationRequest{QueryBy: &inventoryV1.GetLocationRequest_Id{Id: locID}})
	require.NoError(t, err)
	assert.Equal(t, "Bin-A", gotLoc.GetName())
	_, err = locSvc.Update(ctx, nil)
	require.Error(t, err)
	_, err = locSvc.Update(ctx, &inventoryV1.UpdateLocationRequest{
		Id:         locID,
		Data:       &inventoryV1.StockLocation{Id: trans.Ptr(locID), Name: trans.Ptr("Bin-A2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)
	_, err = locSvc.Delete(ctx, nil)
	require.Error(t, err)
	_, err = locSvc.Delete(ctx, &inventoryV1.DeleteLocationRequest{QueryBy: &inventoryV1.DeleteLocationRequest_Id{Id: locID}})
	require.NoError(t, err)

	// --- 4. StockQuantService.GetMovementTrend ---
	sqSvc := NewStockQuantService(bctx, sqRepo, data.NewStockMoveLineRepo(bctx, ec), data.NewWarehouseRepo(bctx, ec))
	trend, err := sqSvc.GetMovementTrend(ctx, &inventoryV1.GetMovementTrendRequest{})
	require.NoError(t, err)
	assert.NotNil(t, trend)

	// --- 5. PermissionService.ListPermissionCodesByIds ---
	permApiRepo := data.NewPermissionApiRepo(bctx, ec)
	permMenuRepo := data.NewPermissionMenuRepo(bctx, ec)
	rolePermRepo := data.NewRolePermissionRepo(bctx, ec)
	permRepo := data.NewPermissionRepo(bctx, ec, permApiRepo, permMenuRepo, rolePermRepo)
	roleMetaRepo := data.NewRoleMetadataRepo(bctx, ec)
	userRoleRepo := data.NewUserRoleRepo(bctx, ec)
	roleRepo := data.NewRoleRepo(bctx, ec, rolePermRepo, permRepo, roleMetaRepo, userRoleRepo)
	permSvc := NewPermissionService(bctx, permRepo, data.NewPermissionGroupRepo(bctx, ec), data.NewMenuRepo(bctx, ec), data.NewApiRepo(bctx, ec), roleRepo)
	codesResp, err := permSvc.ListPermissionCodesByIds(ctx, &permissionV1.ListPermissionCodesByIdsRequest{PermissionIds: []int64{1, 2}})
	require.NoError(t, err)
	assert.NotNil(t, codesResp)

	// --- 6. UserCredentialService.ResetCredential ---
	credCrypto, err := password.CreateCrypto("bcrypt")
	require.NoError(t, err)
	credRepo := data.NewUserCredentialRepo(bctx, ec, credCrypto)
	ucSvc := NewUserCredentialService(bctx, credRepo)
	_, err = ucSvc.Create(ctx, &authenticationV1.CreateUserCredentialRequest{
		Data: &authenticationV1.UserCredential{
			UserId:         trans.Ptr(int64(1)),
			IdentityType:   authenticationV1.UserCredential_USERNAME.Enum(),
			Identifier:     trans.Ptr("rstuser"),
			CredentialType: authenticationV1.UserCredential_PASSWORD_HASH.Enum(),
			Credential:     trans.Ptr("OldPass123!"),
			Status:         authenticationV1.UserCredential_ENABLED.Enum(),
		},
	})
	require.NoError(t, err)
	_, err = ucSvc.ResetCredential(ctx, &authenticationV1.ResetCredentialRequest{
		IdentityType:  authenticationV1.UserCredential_USERNAME,
		Identifier:    "rstuser",
		NewCredential: "ResetPass123!",
	})
	require.NoError(t, err)
}
