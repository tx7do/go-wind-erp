package service

import (
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/password"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	"go-wind-erp/app/core/service/internal/data"
	appViewer "go-wind-erp/pkg/entgo/viewer"

	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
	billingV1 "go-wind-erp/api/gen/go/billing/service/v1"
	dictV1 "go-wind-erp/api/gen/go/dict/service/v1"
	financeV1 "go-wind-erp/api/gen/go/finance/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
	taskV1 "go-wind-erp/api/gen/go/task/service/v1"
)

type fakeTaskScheduler struct {
	types   []string
	removed []string
	cleared bool
}

func (f *fakeTaskScheduler) TaskTypeExists(taskType string) bool {
	for _, t := range f.types {
		if t == taskType {
			return true
		}
	}
	return false
}
func (f *fakeTaskScheduler) GetRegisteredTaskTypes() []string                       { return f.types }
func (f *fakeTaskScheduler) NewTask(string, any, ...asynq.Option) error               { return nil }
func (f *fakeTaskScheduler) NewWaitResultTask(string, any, ...asynq.Option) error     { return nil }
func (f *fakeTaskScheduler) NewPeriodicTask(string, string, any, ...asynq.Option) (string, error) {
	return "periodic-1", nil
}
func (f *fakeTaskScheduler) RemovePeriodicTask(id string) error {
	f.removed = append(f.removed, id)
	return nil
}
func (f *fakeTaskScheduler) RemoveAllPeriodicTask() { f.cleared = true }

func TestCoreServices_Batch13_TaskBillingMenuCredDict(t *testing.T) {
	ctx, bctx, ec := newCoreTestEnv(t)

	// --- 1. TaskService with fake scheduler ---
	taskRepo := data.NewTaskRepo(bctx, ec)
	taskSvc := NewTaskService(bctx, taskRepo, nil)

	// Before registering scheduler -> 503
	_, err := taskSvc.ListTaskTypeName(ctx, &emptypb.Empty{})
	require.Error(t, err)
	_, err = taskSvc.StopAllTask(ctx, &emptypb.Empty{})
	require.Error(t, err)
	_, err = taskSvc.RestartAllTask(ctx, &emptypb.Empty{})
	require.Error(t, err)

	fakeSched := &fakeTaskScheduler{types: []string{"backup"}}
	taskSvc.RegisterTaskScheduler(fakeSched)

	typesResp, err := taskSvc.ListTaskTypeName(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	assert.Equal(t, []string{"backup"}, typesResp.GetTypeNames())

	tCtx := appViewer.NewAnonymousTenantViewerContext(ctx, 1, "t1")
	_, err = taskSvc.Create(tCtx, &taskV1.CreateTaskRequest{
		Data: &taskV1.Task{
			Type:     taskV1.Task_PERIODIC.Enum(),
			TypeName: trans.Ptr("backup"),
			CronSpec: trans.Ptr("0 * * * *"),
			Enable:   trans.Ptr(true),
		},
	})
	require.NoError(t, err)

	resp, err := taskSvc.ControlTask(tCtx, &taskV1.ControlTaskRequest{TypeName: "backup", ControlType: taskV1.ControlTaskRequest_Start})
	require.NoError(t, err)
	assert.NotNil(t, resp)
	resp, err = taskSvc.ControlTask(tCtx, &taskV1.ControlTaskRequest{TypeName: "backup", ControlType: taskV1.ControlTaskRequest_Stop})
	require.NoError(t, err)
	assert.NotNil(t, resp)
	resp, err = taskSvc.ControlTask(tCtx, &taskV1.ControlTaskRequest{TypeName: "backup", ControlType: taskV1.ControlTaskRequest_Restart})
	require.NoError(t, err)
	assert.NotNil(t, resp)
	_, err = taskSvc.ControlTask(tCtx, &taskV1.ControlTaskRequest{TypeName: "backup", ControlType: taskV1.ControlTaskRequest_ControlType(99)})
	require.Error(t, err)

	_, err = taskSvc.StartAllTask(tCtx, &emptypb.Empty{})
	require.NoError(t, err)
	_, err = taskSvc.StopAllTask(tCtx, &emptypb.Empty{})
	require.NoError(t, err)
	assert.NotEmpty(t, fakeSched.removed)
	_, err = taskSvc.RestartAllTask(tCtx, &emptypb.Empty{})
	require.NoError(t, err)

	// --- 2. PlanAdminService Update & Delete ---
	planRepo := data.NewPlanRepo(bctx, ec)
	subRepo := data.NewSubscriptionRepo(bctx, ec)
	planSvc := NewPlanAdminService(bctx, planRepo)
	_, err = planSvc.Create(ctx, &billingV1.CreatePlanRequest{
		Data: &billingV1.Plan{
			Code:             trans.Ptr("TEMP"),
			Name:             trans.Ptr("Temp Plan"),
			MaxUsers:         trans.Ptr(int64(5)),
			MaxOrdersMonthly: trans.Ptr(int64(50)),
		},
	})
	require.NoError(t, err)
	pList, err := planSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	var tempPlanID int64
	for _, p := range pList.Items {
		if p.GetCode() == "TEMP" {
			tempPlanID = p.GetId()
		}
	}
	require.NotZero(t, tempPlanID)
	_, err = planSvc.Update(ctx, &billingV1.UpdatePlanRequest{
		Data:       &billingV1.Plan{Id: trans.Ptr(tempPlanID), Name: trans.Ptr("Temp v2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)
	_, err = planSvc.Delete(ctx, &billingV1.DeletePlanRequest{QueryBy: &billingV1.DeletePlanRequest_Id{Id: tempPlanID}})
	require.NoError(t, err)

	// --- 3. MenuService Update & Delete ---
	menuRepo := data.NewMenuRepo(bctx, ec)
	menuSvc := NewMenuService(bctx, menuRepo)
	_, err = menuSvc.Create(ctx, &permissionV1.CreateMenuRequest{
		Data: &permissionV1.Menu{Name: trans.Ptr("M1"), Path: trans.Ptr("/m1"), Component: trans.Ptr("LAYOUT")},
	})
	require.NoError(t, err)
	mList, err := menuSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.NotEmpty(t, mList.Items)
	mID := mList.Items[0].GetId()
	_, err = menuSvc.Update(ctx, nil)
	require.Error(t, err)
	_, err = menuSvc.Update(ctx, &permissionV1.UpdateMenuRequest{
		Id:         mID,
		Data:       &permissionV1.Menu{Id: trans.Ptr(mID), Name: trans.Ptr("M1-v2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)
	_, err = menuSvc.Delete(ctx, &permissionV1.DeleteMenuRequest{QueryBy: &permissionV1.DeleteMenuRequest_Id{Id: mID}})
	require.NoError(t, err)

	// --- 4. LoginPolicyService Create & Update ---
	lpRepo := data.NewLoginPolicyRepo(bctx, ec)
	lpSvc := NewLoginPolicyService(bctx, lpRepo)
	_, err = lpSvc.Create(ctx, nil)
	require.Error(t, err)
	_, err = lpSvc.Update(ctx, nil)
	require.Error(t, err)
	_, err = lpSvc.Create(ctx, &authenticationV1.CreateLoginPolicyRequest{
		Data: &authenticationV1.LoginPolicy{
			TargetId: trans.Ptr(int64(1)),
			Type:     authenticationV1.LoginPolicy_BLACKLIST.Enum(),
			Method:   authenticationV1.LoginPolicy_IP.Enum(),
			Value:    trans.Ptr("1.2.3.4"),
		},
	})
	require.NoError(t, err)

	// --- 5. PaymentService.RejectApplied ---
	accRepo := data.NewAccountRepo(bctx, ec)
	jRepo := data.NewJournalRepo(bctx, ec, accRepo)
	jp := newJournalPoster(jRepo, log.NewHelper(log.DefaultLogger))
	apRepo := data.NewPayableRepo(bctx, ec)
	pmRepo := data.NewPaymentRepo(bctx, ec)
	pmSvc := NewPaymentService(bctx, pmRepo, apRepo, data.NewApprovalRequestRepo(bctx, ec), jp)
	_ = pmSvc.RejectApplied(ctx, 99999)

	// --- 6. UserCredentialService.ChangeCredential ---
	credCrypto, err := password.CreateCrypto("bcrypt")
	require.NoError(t, err)
	credRepo := data.NewUserCredentialRepo(bctx, ec, credCrypto)
	ucSvc := NewUserCredentialService(bctx, credRepo)
	_, err = ucSvc.Create(ctx, &authenticationV1.CreateUserCredentialRequest{
		Data: &authenticationV1.UserCredential{
			UserId:         trans.Ptr(int64(1)),
			IdentityType:   authenticationV1.UserCredential_USERNAME.Enum(),
			Identifier:     trans.Ptr("chguser"),
			CredentialType: authenticationV1.UserCredential_PASSWORD_HASH.Enum(),
			Credential:     trans.Ptr("OldPass123!"),
			Status:         authenticationV1.UserCredential_ENABLED.Enum(),
		},
	})
	require.NoError(t, err)
	_, err = ucSvc.ChangeCredential(ctx, &authenticationV1.ChangeCredentialRequest{
		IdentityType:  authenticationV1.UserCredential_USERNAME,
		Identifier:    "chguser",
		OldCredential: "OldPass123!",
		NewCredential: "NewPass123!",
	})
	require.NoError(t, err)

	// --- 7. DictTypeService.Count, DictEntryService.Count/Delete ---
	deRepo := data.NewDictEntryRepo(bctx, ec, data.NewDictEntryI18nRepo(bctx, ec))
	dtRepo := data.NewDictTypeRepo(bctx, ec, deRepo)
	dtSvc := NewDictTypeService(bctx, dtRepo)
	deSvc := NewDictEntryService(bctx, deRepo)
	_, err = dtSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = deSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = deSvc.Delete(ctx, &dictV1.DeleteDictEntryRequest{Ids: []int64{99999}})
	require.NoError(t, err)

	_ = subRepo
	// --- 8. NewLoggingContactSender ---
	sender := NewLoggingContactSender(bctx)
	require.NoError(t, sender.Send(ctx, "a@b.com", "123456"))

	// Silence unused import warning for financeV1 if needed
	_ = financeV1.Payment_BANK_TRANSFER
}
