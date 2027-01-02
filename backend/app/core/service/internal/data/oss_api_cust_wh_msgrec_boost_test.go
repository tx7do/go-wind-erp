package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	internalMessageV1 "go-wind-erp/api/gen/go/internal_message/service/v1"
	inventoryV1 "go-wind-erp/api/gen/go/inventory/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
	salesV1 "go-wind-erp/api/gen/go/sales/service/v1"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestOSS_ApiCustWhMsgRec_Boost(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	sysCtx := viewer.WithSystemContext(ctx)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))

	// ── ApiRepo ──
	apiRepo := NewApiRepo(bctx, ec)
	_, err := apiRepo.List(tCtx, nil)
	assert.Error(t, err)
	_, err = apiRepo.Get(tCtx, nil)
	assert.Error(t, err)
	assert.Error(t, apiRepo.Create(tCtx, nil))
	assert.Error(t, apiRepo.Update(tCtx, nil))
	assert.Error(t, apiRepo.Delete(tCtx, nil))
	_, err = apiRepo.GetApiByEndpoint(tCtx, "", "")
	assert.Error(t, err)
	_, err = apiRepo.GetApiByIDs(tCtx, nil)
	assert.Error(t, err)
	require.NoError(t, apiRepo.BatchCreate(tCtx, nil))

	require.NoError(t, apiRepo.BatchCreate(tCtx, []*permissionV1.Api{
		{Id: trans.Ptr(int64(1)), Path: trans.Ptr("/api/v1/orders"), Method: trans.Ptr("GET"), Module: trans.Ptr("sales")},
	}))
	require.NoError(t, apiRepo.Update(tCtx, &permissionV1.UpdateApiRequest{
		Id:           2,
		AllowMissing: trans.Ptr(true),
		Data:         &permissionV1.Api{Id: trans.Ptr(int64(2)), Path: trans.Ptr("/api/v1/items"), Method: trans.Ptr("POST"), Module: trans.Ptr("sales")},
	}))
	acnt, err := apiRepo.Count(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Equal(t, int64(2), acnt.GetCount())
	_, err = apiRepo.List(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	_, err = apiRepo.Get(tCtx, &permissionV1.GetApiRequest{QueryBy: &permissionV1.GetApiRequest_Id{Id: 1}})
	require.NoError(t, err)
	_, err = apiRepo.GetApiByEndpoint(tCtx, "/api/v1/orders", "GET")
	require.NoError(t, err)
	_, err = apiRepo.GetApiByEndpoint(tCtx, "/nope", "GET")
	assert.Error(t, err)
	apis, err := apiRepo.GetApiByIDs(tCtx, []int64{1, 2})
	require.NoError(t, err)
	assert.Len(t, apis, 2)
	require.NoError(t, apiRepo.Update(tCtx, &permissionV1.UpdateApiRequest{
		Id:         1,
		Data:       &permissionV1.Api{Description: trans.Ptr("list orders")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"description"}},
	}))
	require.NoError(t, apiRepo.Delete(tCtx, &permissionV1.DeleteApiRequest{QueryBy: &permissionV1.DeleteApiRequest_Id{Id: 1}}))
	require.NoError(t, apiRepo.Truncate(tCtx))

	// ── CustomerRepo ──
	custRepo := NewCustomerRepo(bctx, ec)
	_, err = custRepo.List(tCtx, nil)
	assert.Error(t, err)
	_, err = custRepo.Get(tCtx, nil)
	assert.Error(t, err)
	_, err = custRepo.Create(tCtx, nil)
	assert.Error(t, err)
	_, err = custRepo.Update(tCtx, nil)
	assert.Error(t, err)
	assert.Error(t, custRepo.Delete(tCtx, nil))

	_, err = custRepo.Update(tCtx, &salesV1.UpdateCustomerRequest{
		Id:           10,
		AllowMissing: trans.Ptr(true),
		Data:         &salesV1.Customer{Id: trans.Ptr(int64(10)), TenantId: trans.Ptr(int64(1)), Code: trans.Ptr("C-10"), Name: trans.Ptr("Cust 10"), Enable: trans.Ptr(true)},
	})
	require.NoError(t, err)
	ccnt, err := custRepo.Count(tCtx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, ccnt)
	_, err = custRepo.List(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	_, err = custRepo.Get(tCtx, &salesV1.GetCustomerRequest{QueryBy: &salesV1.GetCustomerRequest_Id{Id: 10}})
	require.NoError(t, err)
	cGot, err := custRepo.GetByCode(tCtx, "C-10")
	require.NoError(t, err)
	require.NotNil(t, cGot)
	cMiss, err := custRepo.GetByCode(tCtx, "NOPE")
	require.NoError(t, err)
	assert.Nil(t, cMiss)
	_, err = custRepo.Update(tCtx, &salesV1.UpdateCustomerRequest{
		Id:         10,
		Data:       &salesV1.Customer{Name: trans.Ptr("Cust 10 Upd")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)
	require.NoError(t, custRepo.Delete(tCtx, &salesV1.DeleteCustomerRequest{QueryBy: &salesV1.DeleteCustomerRequest_Id{Id: 10}}))

	// ── WarehouseRepo ──
	whRepo := NewWarehouseRepo(bctx, ec)
	_, err = whRepo.List(tCtx, nil)
	assert.Error(t, err)
	_, err = whRepo.Get(tCtx, nil)
	assert.Error(t, err)
	_, err = whRepo.Create(tCtx, nil)
	assert.Error(t, err)
	_, err = whRepo.Update(tCtx, nil)
	assert.Error(t, err)
	assert.Error(t, whRepo.Delete(tCtx, nil))

	_, err = whRepo.Update(tCtx, &inventoryV1.UpdateWarehouseRequest{
		Id:           20,
		AllowMissing: trans.Ptr(true),
		Data:         &inventoryV1.Warehouse{Id: trans.Ptr(int64(20)), TenantId: trans.Ptr(int64(1)), Code: trans.Ptr("WH-20"), Name: trans.Ptr("WH 20"), Enable: trans.Ptr(true)},
	})
	require.NoError(t, err)
	wcnt, err := whRepo.Count(tCtx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, wcnt)
	_, err = whRepo.List(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	_, err = whRepo.Get(tCtx, &inventoryV1.GetWarehouseRequest{QueryBy: &inventoryV1.GetWarehouseRequest_Id{Id: 20}})
	require.NoError(t, err)
	_, err = whRepo.Update(tCtx, &inventoryV1.UpdateWarehouseRequest{
		Id:         20,
		Data:       &inventoryV1.Warehouse{Name: trans.Ptr("WH 20 Upd")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)
	require.NoError(t, whRepo.Delete(tCtx, &inventoryV1.DeleteWarehouseRequest{QueryBy: &inventoryV1.DeleteWarehouseRequest_Id{Id: 20}}))

	// ── InternalMessageRecipientRepo ──
	recRepo := NewInternalMessageRecipientRepo(bctx, ec)
	_, err = recRepo.List(sysCtx, &paginationV1.PagingRequest{})
	assert.Error(t, err)
	_, err = recRepo.Get(sysCtx, &internalMessageV1.GetInternalMessageRecipientRequest{})
	assert.Error(t, err)
	_, err = recRepo.Create(tCtx, nil)
	assert.Error(t, err)
	assert.Error(t, recRepo.Update(sysCtx, &internalMessageV1.UpdateInternalMessageRecipientRequest{Data: &internalMessageV1.InternalMessageRecipient{}}))
	assert.Error(t, recRepo.Delete(tCtx, 0))
	assert.Error(t, recRepo.MarkNotificationsStatus(tCtx, &internalMessageV1.MarkNotificationsStatusRequest{}))

	rec, err := recRepo.Create(tCtx, &internalMessageV1.InternalMessageRecipient{
		TenantId:        trans.Ptr(int64(1)),
		MessageId:       trans.Ptr(int64(99)),
		RecipientUserId: trans.Ptr(int64(1)),
		Status:          internalMessageV1.InternalMessageRecipient_SENT.Enum(),
	})
	require.NoError(t, err)
	ok, err := recRepo.IsExist(tCtx, rec.GetId())
	require.NoError(t, err)
	assert.True(t, ok)
	rcnt, err := recRepo.Count(tCtx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, rcnt)
	_, err = recRepo.List(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	_, err = recRepo.Get(tCtx, &internalMessageV1.GetInternalMessageRecipientRequest{QueryBy: &internalMessageV1.GetInternalMessageRecipientRequest_Id{Id: rec.GetId()}})
	require.NoError(t, err)
	require.NoError(t, recRepo.Update(tCtx, &internalMessageV1.UpdateInternalMessageRecipientRequest{
		Id:         rec.GetId(),
		Data:       &internalMessageV1.InternalMessageRecipient{Status: internalMessageV1.InternalMessageRecipient_RECEIVED.Enum()},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"status"}},
	}))
	require.NoError(t, recRepo.MarkNotificationsStatus(tCtx, &internalMessageV1.MarkNotificationsStatusRequest{
		RecipientIds: []int64{rec.GetId()},
		NewStatus:    internalMessageV1.InternalMessageRecipient_READ,
	}))
	require.NoError(t, recRepo.MarkNotificationAsRead(tCtx, &internalMessageV1.MarkNotificationAsReadRequest{
		RecipientIds: []int64{rec.GetId()},
	}))
	require.NoError(t, recRepo.DeleteNotificationFromInbox(tCtx, &internalMessageV1.DeleteNotificationFromInboxRequest{
		RecipientIds: []int64{rec.GetId()},
	}))
	rec2, err := recRepo.Create(tCtx, &internalMessageV1.InternalMessageRecipient{
		TenantId:        trans.Ptr(int64(1)),
		MessageId:       trans.Ptr(int64(100)),
		RecipientUserId: trans.Ptr(int64(1)),
		Status:          internalMessageV1.InternalMessageRecipient_SENT.Enum(),
	})
	require.NoError(t, err)
	require.NoError(t, recRepo.RevokeMessage(tCtx, &internalMessageV1.RevokeMessageRequest{MessageId: 100}))
	assert.NoError(t, recRepo.Delete(tCtx, rec2.GetId()))
}
