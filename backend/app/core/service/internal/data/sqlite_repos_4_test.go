package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	approvalV1 "go-wind-erp/api/gen/go/approval/service/v1"
	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
	internalMessageV1 "go-wind-erp/api/gen/go/internal_message/service/v1"
	storageV1 "go-wind-erp/api/gen/go/storage/service/v1"
)

func TestApprovalFlowRepo_CRUD(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	repo := NewApprovalFlowRepo(bctx, ec)

	require.Error(t, repo.Create(ctx, nil))
	require.Error(t, repo.Update(ctx, nil))

	err := repo.Create(ctx, &approvalV1.ApprovalFlow{
		BizType: trans.Ptr("PURCHASE_ORDER"),
		Name:    trans.Ptr("PO Approval"),
		Status:  trans.Ptr("ENABLED"),
		Steps: []*approvalV1.ApprovalFlowStep{
			{Name: trans.Ptr("Manager"), RoleCode: trans.Ptr("manager"), Seq: trans.Ptr(uint32(1))},
		},
	})
	require.NoError(t, err)

	listResp, err := repo.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, listResp.Items, 1)
	id := listResp.Items[0].GetId()

	got, err := repo.Get(ctx, id)
	require.NoError(t, err)
	assert.Equal(t, "PO Approval", got.GetName())
	require.Len(t, got.Steps, 1)

	err = repo.Update(ctx, &approvalV1.ApprovalFlow{
		Id:      trans.Ptr(id),
		BizType: trans.Ptr("PURCHASE_ORDER"),
		Name:    trans.Ptr("PO Approval V2"),
		Status:  trans.Ptr("ENABLED"),
		Steps: []*approvalV1.ApprovalFlowStep{
			{Name: trans.Ptr("Lead"), RoleCode: trans.Ptr("lead"), Seq: trans.Ptr(uint32(1))},
			{Name: trans.Ptr("Director"), RoleCode: trans.Ptr("director"), Seq: trans.Ptr(uint32(2))},
		},
	})
	require.NoError(t, err)

	require.NoError(t, repo.Delete(ctx, id))
}

func TestLoginPolicyRepo_CRUD(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	repo := NewLoginPolicyRepo(bctx, ec)

	require.Error(t, repo.Create(ctx, nil))
	require.Error(t, repo.Update(ctx, nil))

	typ := authenticationV1.LoginPolicy_WHITELIST
	method := authenticationV1.LoginPolicy_IP
	// Verify repo.Create maps proto WHITELIST -> ent WHITE_LIST cleanly
	require.NoError(t, repo.Create(ctx, &authenticationV1.CreateLoginPolicyRequest{
		Data: &authenticationV1.LoginPolicy{
			Type:   &typ,
			Method: &method,
			Value:  trans.Ptr("10.0.0.1"),
		},
	}))

	listResp, err := repo.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, listResp.Items, 1)
	id := listResp.Items[0].GetId()
	assert.Equal(t, authenticationV1.LoginPolicy_WHITELIST, listResp.Items[0].GetType())

	got, err := repo.Get(ctx, &authenticationV1.GetLoginPolicyRequest{QueryBy: &authenticationV1.GetLoginPolicyRequest_Id{Id: id}})
	require.NoError(t, err)
	assert.Equal(t, "10.0.0.1", got.GetValue())

	require.NoError(t, repo.Update(ctx, &authenticationV1.UpdateLoginPolicyRequest{
		Id: id,
		Data: &authenticationV1.LoginPolicy{
			Id:    trans.Ptr(id),
			Value: trans.Ptr("10.0.0.2"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"value"}},
	}))

	n, err := repo.Count(ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, n)

	require.NoError(t, repo.Delete(ctx, &authenticationV1.DeleteLoginPolicyRequest{QueryBy: &authenticationV1.DeleteLoginPolicyRequest_Id{Id: id}}))
}

func TestFileRepo_CRUD(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	repo := NewFileRepo(bctx, ec)

	_, err := repo.Create(ctx, nil)
	require.Error(t, err)
	require.Error(t, repo.Update(ctx, nil))

	provider := storageV1.OSSProvider_MINIO
	_, err = repo.Create(ctx, &storageV1.CreateFileRequest{
		Data: &storageV1.File{
			Provider:     &provider,
			BucketName:   trans.Ptr("files"),
			SaveFileName: trans.Ptr("a.txt"),
			FileName:     trans.Ptr("a.txt"),
			Extension:    trans.Ptr(".txt"),
			Size:         trans.Ptr(uint64(123)),
		},
	})
	require.NoError(t, err)

	listResp, err := repo.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, listResp.Items, 1)
	id := listResp.Items[0].GetId()

	got, err := repo.Get(ctx, &storageV1.GetFileRequest{QueryBy: &storageV1.GetFileRequest_Id{Id: id}})
	require.NoError(t, err)
	assert.Equal(t, "a.txt", got.GetFileName())

	require.NoError(t, repo.Update(ctx, &storageV1.UpdateFileRequest{
		Id: id,
		Data: &storageV1.File{
			Id:       trans.Ptr(id),
			FileName: trans.Ptr("b.txt"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"file_name"}},
	}))

	n, err := repo.Count(ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, n)

	require.NoError(t, repo.Delete(ctx, &storageV1.DeleteFileRequest{QueryBy: &storageV1.DeleteFileRequest_Id{Id: id}}))
}

func TestInternalMessageCategoryRepo_CRUD(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	repo := NewInternalMessageCategoryRepo(bctx, ec)

	require.Error(t, repo.Create(ctx, nil))
	require.Error(t, repo.Update(ctx, nil))

	require.NoError(t, repo.Create(ctx, &internalMessageV1.CreateInternalMessageCategoryRequest{
		Data: &internalMessageV1.InternalMessageCategory{
			Name: trans.Ptr("System"),
			Code: trans.Ptr("sys"),
		},
	}))

	listResp, err := repo.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, listResp.Items, 1)
	id := listResp.Items[0].GetId()

	got, err := repo.Get(ctx, &internalMessageV1.GetInternalMessageCategoryRequest{QueryBy: &internalMessageV1.GetInternalMessageCategoryRequest_Id{Id: id}})
	require.NoError(t, err)
	assert.Equal(t, "System", got.GetName())

	require.NoError(t, repo.Update(ctx, &internalMessageV1.UpdateInternalMessageCategoryRequest{
		Id: id,
		Data: &internalMessageV1.InternalMessageCategory{
			Id:   trans.Ptr(id),
			Name: trans.Ptr("Alerts"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	}))

	n, err := repo.Count(ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, n)

	require.NoError(t, repo.Delete(ctx, &internalMessageV1.DeleteInternalMessageCategoryRequest{QueryBy: &internalMessageV1.DeleteInternalMessageCategoryRequest_Id{Id: id}}))
}
