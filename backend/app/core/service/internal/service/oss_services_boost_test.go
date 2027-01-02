package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	approvalV1 "go-wind-erp/api/gen/go/approval/service/v1"
	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
	dictV1 "go-wind-erp/api/gen/go/dict/service/v1"
	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	"go-wind-erp/app/core/service/internal/data"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestOSS_DictLoginPolicyAndNotifier_Boost(t *testing.T) {
	ctx, bctx, ec := newCoreTestEnv(t)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))

	// ── DictTypeService & DictEntryService ──
	deRepo := data.NewDictEntryRepo(bctx, ec, data.NewDictEntryI18nRepo(bctx, ec))
	dtRepo := data.NewDictTypeRepo(bctx, ec, deRepo)
	dtSvc := NewDictTypeService(bctx, dtRepo)
	deSvc := NewDictEntryService(bctx, deRepo)

	_, err := dtSvc.Create(tCtx, nil)
	assert.Error(t, err)
	_, err = dtSvc.Update(tCtx, nil)
	assert.Error(t, err)

	_, err = dtSvc.Create(tCtx, &dictV1.CreateDictTypeRequest{
		Data: &dictV1.DictType{TypeCode: trans.Ptr("STATUS"), IsEnabled: trans.Ptr(true)},
	})
	require.NoError(t, err)

	dtCnt, err := dtSvc.Count(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Equal(t, int64(1), dtCnt.GetCount())

	dtList, err := dtSvc.List(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	require.Len(t, dtList.Items, 1)
	dtID := dtList.Items[0].GetId()

	dtGot, err := dtSvc.Get(tCtx, &dictV1.GetDictTypeRequest{QueryBy: &dictV1.GetDictTypeRequest_Id{Id: dtID}})
	require.NoError(t, err)
	assert.Equal(t, "STATUS", dtGot.GetTypeCode())

	_, err = dtSvc.Update(tCtx, &dictV1.UpdateDictTypeRequest{
		Id:   dtID,
		Data: &dictV1.DictType{TypeCode: trans.Ptr("STATUS")},
	})
	require.NoError(t, err)

	_, err = deSvc.Create(tCtx, nil)
	assert.Error(t, err)
	_, err = deSvc.Update(tCtx, nil)
	assert.Error(t, err)
	_, err = deSvc.ListByTypeCode(tCtx, &dictV1.ListDictEntryByTypeCodeRequest{})
	assert.Error(t, err)

	_, err = deSvc.Create(tCtx, &dictV1.CreateDictEntryRequest{
		Data: &dictV1.DictEntry{TypeId: trans.Ptr(dtID), EntryValue: trans.Ptr("ACTIVE"), IsEnabled: trans.Ptr(true)},
	})
	require.NoError(t, err)

	deCnt, err := deSvc.Count(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Equal(t, int64(1), deCnt.GetCount())

	deList, err := deSvc.List(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	require.Len(t, deList.Items, 1)
	deID := deList.Items[0].GetId()

	_, err = deSvc.Update(tCtx, &dictV1.UpdateDictEntryRequest{
		Id:   deID,
		Data: &dictV1.DictEntry{EntryValue: trans.Ptr("ACTIVE_2")},
	})
	require.NoError(t, err)

	byCode, err := deSvc.ListByTypeCode(tCtx, &dictV1.ListDictEntryByTypeCodeRequest{TypeCode: "STATUS"})
	require.NoError(t, err)
	assert.Len(t, byCode.Items, 1)

	_, err = deSvc.Delete(tCtx, &dictV1.DeleteDictEntryRequest{Ids: []int64{deID}})
	require.NoError(t, err)
	_, err = dtSvc.Delete(tCtx, &dictV1.DeleteDictTypeRequest{Ids: []int64{dtID}})
	require.NoError(t, err)

	// ── LoginPolicyService ──
	lpSvc := NewLoginPolicyService(bctx, data.NewLoginPolicyRepo(bctx, ec))
	_, err = lpSvc.Create(tCtx, nil)
	assert.Error(t, err)
	_, err = lpSvc.Update(tCtx, nil)
	assert.Error(t, err)
	_, err = lpSvc.Delete(tCtx, nil)
	assert.Error(t, err)

	_, err = lpSvc.Create(tCtx, &authenticationV1.CreateLoginPolicyRequest{
		Data: &authenticationV1.LoginPolicy{TargetId: trans.Ptr(int64(1))},
	})
	require.NoError(t, err)

	lpList, err := lpSvc.List(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	require.Len(t, lpList.Items, 1)
	lpID := lpList.Items[0].GetId()

	_, err = lpSvc.Get(tCtx, &authenticationV1.GetLoginPolicyRequest{QueryBy: &authenticationV1.GetLoginPolicyRequest_Id{Id: lpID}})
	require.NoError(t, err)
	_, err = lpSvc.Update(tCtx, &authenticationV1.UpdateLoginPolicyRequest{Id: lpID, Data: &authenticationV1.LoginPolicy{TargetId: trans.Ptr(int64(2))}})
	require.NoError(t, err)
	_, err = lpSvc.Delete(tCtx, &authenticationV1.DeleteLoginPolicyRequest{QueryBy: &authenticationV1.DeleteLoginPolicyRequest_Id{Id: lpID}})
	require.NoError(t, err)

	// ── approvalNotifier (all 4 methods + nil guards) ──
	recRepo := data.NewInternalMessageRecipientRepo(bctx, ec)
	msgRepo := data.NewInternalMessageRepo(bctx, ec, recRepo)
	notifier := &approvalNotifier{
		messageRepo:   msgRepo,
		recipientRepo: recRepo,
		log:           bctx.NewLoggerHelper("approval_notify_test"),
	}
	var nilNotifier *approvalNotifier
	require.NoError(t, nilNotifier.notifyResolved(tCtx, &approvalV1.ApprovalRequest{}, true))
	require.NoError(t, nilNotifier.notifyStepApprovers(tCtx, &approvalV1.ApprovalRequest{}, 1, 2, nil))
	require.NoError(t, nilNotifier.notifyReplenishmentDraft(tCtx, &approvalV1.ApprovalRequest{}, "PO-1"))
	require.NoError(t, nilNotifier.notifyPOAutoCompleted(tCtx, "PO-1", 0))

	req := &approvalV1.ApprovalRequest{
		Title:       trans.Ptr("PO Approval"),
		BizType:     trans.Ptr("PO"),
		BizRef:      trans.Ptr("PO:1"),
		ApplicantId: trans.Ptr(int64(10)),
	}
	require.NoError(t, notifier.notifyResolved(tCtx, req, true))
	require.NoError(t, notifier.notifyResolved(tCtx, req, false))
	require.NoError(t, notifier.notifyStepApprovers(tCtx, req, 2, 3, []int64{10, 20, 30}))
	require.NoError(t, notifier.notifyReplenishmentDraft(tCtx, req, "PO-99"))
	require.NoError(t, notifier.notifyPOAutoCompleted(tCtx, "PO-99", 10))
}
