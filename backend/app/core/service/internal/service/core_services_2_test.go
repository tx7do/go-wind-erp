package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	"go-wind-erp/app/core/service/internal/data"

	approvalV1 "go-wind-erp/api/gen/go/approval/service/v1"
	auditV1 "go-wind-erp/api/gen/go/audit/service/v1"
	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
	dictV1 "go-wind-erp/api/gen/go/dict/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
	storageV1 "go-wind-erp/api/gen/go/storage/service/v1"
)

func TestCoreServices_Batch2_AuditAndSystem(t *testing.T) {
	ctx, bctx, ec := newCoreTestEnv(t)

	// ApiService + ApiAuditLogService
	apiRepo := data.NewApiRepo(bctx, ec)
	apiSvc := NewApiService(bctx, apiRepo)
	_, err := apiSvc.Create(ctx, &permissionV1.CreateApiRequest{Data: &permissionV1.Api{Operation: trans.Ptr("op.Ping"), Path: trans.Ptr("/ping"), Method: trans.Ptr("GET")}})
	require.NoError(t, err)
	apiList, err := apiSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, apiList.Items, 1)
	apiID := apiList.Items[0].GetId()
	_, err = apiSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = apiSvc.Get(ctx, &permissionV1.GetApiRequest{QueryBy: &permissionV1.GetApiRequest_Id{Id: apiID}})
	require.NoError(t, err)
	_, err = apiSvc.Update(ctx, &permissionV1.UpdateApiRequest{Id: apiID, Data: &permissionV1.Api{Id: trans.Ptr(apiID), Path: trans.Ptr("/ping2")}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"path"}}})
	require.NoError(t, err)
	_, err = apiSvc.Delete(ctx, &permissionV1.DeleteApiRequest{QueryBy: &permissionV1.DeleteApiRequest_Id{Id: apiID}})
	require.NoError(t, err)

	apiAuditSvc := NewApiAuditLogService(bctx, data.NewApiAuditLogRepo(bctx, ec), apiRepo)
	_, err = apiAuditSvc.Create(ctx, &auditV1.CreateApiAuditLogRequest{Data: &auditV1.ApiAuditLog{HttpMethod: trans.Ptr("GET"), Path: trans.Ptr("/ping"), StatusCode: trans.Ptr(uint32(200))}})
	require.NoError(t, err)
	aaList, err := apiAuditSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, aaList.Items, 1)
	_, err = apiAuditSvc.Get(ctx, &auditV1.GetApiAuditLogRequest{QueryBy: &auditV1.GetApiAuditLogRequest_Id{Id: aaList.Items[0].GetId()}})
	require.NoError(t, err)

	// LoginAuditLogService
	loginAuditSvc := NewLoginAuditLogService(bctx, data.NewLoginAuditLogRepo(bctx, ec))
	_, err = loginAuditSvc.Create(ctx, &auditV1.CreateLoginAuditLogRequest{Data: &auditV1.LoginAuditLog{Username: trans.Ptr("admin"), ActionType: auditV1.LoginAuditLog_LOGIN.Enum(), Status: auditV1.LoginAuditLog_SUCCESS.Enum()}})
	require.NoError(t, err)
	laList, err := loginAuditSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, laList.Items, 1)
	_, err = loginAuditSvc.Get(ctx, &auditV1.GetLoginAuditLogRequest{QueryBy: &auditV1.GetLoginAuditLogRequest_Id{Id: laList.Items[0].GetId()}})
	require.NoError(t, err)

	// OperationAuditLogService
	opAuditSvc := NewOperationAuditLogService(bctx, data.NewOperationAuditLogRepo(bctx, ec))
	_, err = opAuditSvc.Create(ctx, &auditV1.CreateOperationAuditLogRequest{Data: &auditV1.OperationAuditLog{ResourceType: trans.Ptr("USER"), Action: auditV1.OperationAuditLog_CREATE.Enum()}})
	require.NoError(t, err)
	oaList, err := opAuditSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, oaList.Items, 1)
	_, err = opAuditSvc.Get(ctx, &auditV1.GetOperationAuditLogRequest{QueryBy: &auditV1.GetOperationAuditLogRequest_Id{Id: oaList.Items[0].GetId()}})
	require.NoError(t, err)

	// DataAccessAuditLogService
	daAuditSvc := NewDataAccessAuditLogService(bctx, data.NewDataAccessAuditLogRepo(bctx, ec))
	_, err = daAuditSvc.Create(ctx, &auditV1.CreateDataAccessAuditLogRequest{Data: &auditV1.DataAccessAuditLog{TableName: trans.Ptr("sys_users"), AccessType: auditV1.DataAccessAuditLog_SELECT.Enum()}})
	require.NoError(t, err)
	daList, err := daAuditSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, daList.Items, 1)
	_, err = daAuditSvc.Get(ctx, &auditV1.GetDataAccessAuditLogRequest{QueryBy: &auditV1.GetDataAccessAuditLogRequest_Id{Id: daList.Items[0].GetId()}})
	require.NoError(t, err)

	// PermissionAuditLogService
	permAuditSvc := NewPermissionAuditLogService(bctx, data.NewPermissionAuditLogRepo(bctx, ec))
	_, err = permAuditSvc.Create(ctx, &auditV1.CreatePermissionAuditLogRequest{Data: &auditV1.PermissionAuditLog{Action: auditV1.PermissionAuditLog_GRANT.Enum()}})
	require.NoError(t, err)
	paList, err := permAuditSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, paList.Items, 1)
	_, err = permAuditSvc.Get(ctx, &auditV1.GetPermissionAuditLogRequest{QueryBy: &auditV1.GetPermissionAuditLogRequest_Id{Id: paList.Items[0].GetId()}})
	require.NoError(t, err)

	// PolicyEvaluationLogService
	peAuditSvc := NewPolicyEvaluationLogService(bctx, data.NewPolicyEvaluationLogRepo(bctx, ec))
	_, err = peAuditSvc.Create(ctx, &permissionV1.CreatePolicyEvaluationLogRequest{Data: &permissionV1.PolicyEvaluationLog{Result: trans.Ptr(true)}})
	require.NoError(t, err)
	peList, err := peAuditSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, peList.Items, 1)
	_, err = peAuditSvc.Get(ctx, &permissionV1.GetPolicyEvaluationLogRequest{QueryBy: &permissionV1.GetPolicyEvaluationLogRequest_Id{Id: peList.Items[0].GetId()}})
	require.NoError(t, err)

	// LanguageService
	langSvc := NewLanguageService(bctx, data.NewLanguageRepo(bctx, ec))
	_, err = langSvc.Create(ctx, &dictV1.CreateLanguageRequest{Data: &dictV1.Language{LanguageCode: trans.Ptr("de-AT"), LanguageName: trans.Ptr("Austrian German"), NativeName: trans.Ptr("Deutsch (AT)")}})
	require.NoError(t, err)
	lList, err := langSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.NotEmpty(t, lList.Items)
	lID := lList.Items[len(lList.Items)-1].GetId()
	_, err = langSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = langSvc.Get(ctx, &dictV1.GetLanguageRequest{QueryBy: &dictV1.GetLanguageRequest_Id{Id: lID}})
	require.NoError(t, err)
	_, err = langSvc.Update(ctx, &dictV1.UpdateLanguageRequest{Id: lID, Data: &dictV1.Language{Id: trans.Ptr(lID), LanguageName: trans.Ptr("EN")}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"language_name"}}})
	require.NoError(t, err)
	_, err = langSvc.Delete(ctx, &dictV1.DeleteLanguageRequest{QueryBy: &dictV1.DeleteLanguageRequest_Id{Id: lID}})
	require.NoError(t, err)

	// ApprovalFlowService
	afSvc := NewApprovalFlowService(bctx, data.NewApprovalFlowRepo(bctx, ec))
	_, err = afSvc.Create(ctx, &approvalV1.CreateApprovalFlowRequest{
		Data: &approvalV1.ApprovalFlow{
			BizType: trans.Ptr("PURCHASE_ORDER"),
			Name:    trans.Ptr("PO Flow"),
			Status:  trans.Ptr("ON"),
			Steps: []*approvalV1.ApprovalFlowStep{
				{Name: trans.Ptr("L1"), RoleCode: trans.Ptr("manager"), Seq: trans.Ptr(uint32(1))},
			},
		},
	})
	require.NoError(t, err)
	afList, err := afSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, afList.Items, 1)
	afID := afList.Items[0].GetId()
	_, err = afSvc.Get(ctx, &approvalV1.GetApprovalFlowRequest{QueryBy: &approvalV1.GetApprovalFlowRequest_Id{Id: afID}})
	require.NoError(t, err)
	_, err = afSvc.Update(ctx, &approvalV1.UpdateApprovalFlowRequest{
		Data: &approvalV1.ApprovalFlow{
			Id:      trans.Ptr(afID),
			BizType: trans.Ptr("PURCHASE_ORDER"),
			Name:    trans.Ptr("PO Flow 2"),
			Status:  trans.Ptr("ON"),
			Steps: []*approvalV1.ApprovalFlowStep{
				{Name: trans.Ptr("L1"), RoleCode: trans.Ptr("manager"), Seq: trans.Ptr(uint32(1))},
			},
		},
	})
	require.NoError(t, err)
	_, err = afSvc.Delete(ctx, &approvalV1.DeleteApprovalFlowRequest{QueryBy: &approvalV1.DeleteApprovalFlowRequest_Id{Id: afID}})
	require.NoError(t, err)

	// LoginPolicyService
	lpSvc := NewLoginPolicyService(bctx, data.NewLoginPolicyRepo(bctx, ec))
	lpRow, err := ec.Client().LoginPolicy.Create().SetType("WHITE_LIST").SetMethod("IP").SetValue("1.2.3.4").Save(ctx)
	require.NoError(t, err)
	lpList, err := lpSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, lpList.Items, 1)
	_, err = lpSvc.Get(ctx, &authenticationV1.GetLoginPolicyRequest{QueryBy: &authenticationV1.GetLoginPolicyRequest_Id{Id: lpRow.ID}})
	require.NoError(t, err)
	_, err = lpSvc.Delete(ctx, &authenticationV1.DeleteLoginPolicyRequest{QueryBy: &authenticationV1.DeleteLoginPolicyRequest_Id{Id: lpRow.ID}})
	require.NoError(t, err)

	// FileService
	fileSvc := NewFileService(bctx, data.NewFileRepo(bctx, ec), nil)
	provider := storageV1.OSSProvider_MINIO
	_, err = fileSvc.Create(ctx, &storageV1.CreateFileRequest{Data: &storageV1.File{Provider: &provider, BucketName: trans.Ptr("b"), SaveFileName: trans.Ptr("f.txt"), FileName: trans.Ptr("f.txt"), Extension: trans.Ptr(".txt"), Size: trans.Ptr(uint64(10))}})
	require.NoError(t, err)
	fList, err := fileSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, fList.Items, 1)
	fID := fList.Items[0].GetId()
	_, err = fileSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = fileSvc.Get(ctx, &storageV1.GetFileRequest{QueryBy: &storageV1.GetFileRequest_Id{Id: fID}})
	require.NoError(t, err)
	_, err = fileSvc.Update(ctx, &storageV1.UpdateFileRequest{Id: fID, Data: &storageV1.File{Id: trans.Ptr(fID), FileName: trans.Ptr("f2.txt")}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"file_name"}}})
	require.NoError(t, err)
	_, err = fileSvc.Delete(ctx, &storageV1.DeleteFileRequest{QueryBy: &storageV1.DeleteFileRequest_Id{Id: fID}})
	require.NoError(t, err)

	assert.True(t, true)
}
