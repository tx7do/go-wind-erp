package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
	storageV1 "go-wind-erp/api/gen/go/storage/service/v1"
	"go-wind-erp/pkg/middleware/auth"
)

type stubFileServiceClient struct {
	storageV1.FileServiceClient
	created *storageV1.CreateFileRequest
	updated *storageV1.UpdateFileRequest
}

func (s *stubFileServiceClient) Create(_ context.Context, req *storageV1.CreateFileRequest, _ ...grpc.CallOption) (*storageV1.File, error) {
	s.created = req
	return req.GetData(), nil
}

func (s *stubFileServiceClient) Update(_ context.Context, req *storageV1.UpdateFileRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	s.updated = req
	return &emptypb.Empty{}, nil
}

func TestFileService_CreateStripsStorageLocationFields(t *testing.T) {
	client := &stubFileServiceClient{}
	svc := &FileService{fileServiceClient: client}

	_, err := svc.Create(context.Background(), nil)
	assert.Error(t, err)

	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 7})
	req := &storageV1.CreateFileRequest{
		Data: &storageV1.File{
			Id:            trans.Ptr(int64(99)),
			BucketName:    trans.Ptr("evil-bucket"),
			FileDirectory: trans.Ptr("other-tenant/"),
			SaveFileName:  trans.Ptr("secret.pdf"),
			LinkUrl:       trans.Ptr("https://evil"),
			TenantId:      trans.Ptr(int64(123)),
		},
	}
	_, err = svc.Create(ctx, req)
	require.NoError(t, err)
	require.NotNil(t, client.created)
	d := client.created.Data
	assert.Nil(t, d.Id)
	assert.Nil(t, d.BucketName)
	assert.Nil(t, d.FileDirectory)
	assert.Nil(t, d.SaveFileName)
	assert.Nil(t, d.LinkUrl)
	assert.Nil(t, d.TenantId)
	assert.Equal(t, int64(7), d.GetCreatedBy())
}

func TestFileService_UpdateStripsStorageLocationFieldsAndMask(t *testing.T) {
	client := &stubFileServiceClient{}
	svc := &FileService{fileServiceClient: client}

	_, err := svc.Update(context.Background(), nil)
	assert.Error(t, err)

	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 8})
	req := &storageV1.UpdateFileRequest{
		Id: 42,
		Data: &storageV1.File{
			FileName:      trans.Ptr("renamed.pdf"),
			BucketName:    trans.Ptr("evil-bucket"),
			FileDirectory: trans.Ptr("other-tenant/"),
			SaveFileName:  trans.Ptr("secret.pdf"),
			Size:          trans.Ptr(uint64(10)),
			ContentHash:   trans.Ptr("abc"),
			TenantId:      trans.Ptr(int64(999)),
		},
		UpdateMask: &fieldmaskpb.FieldMask{
			Paths: []string{"file_name", "bucket_name", "fileDirectory", "save_file_name", "provider", "size", "contentHash", "tenant_id"},
		},
	}
	_, err = svc.Update(ctx, req)
	require.NoError(t, err)
	require.NotNil(t, client.updated)
	d := client.updated.Data
	assert.Equal(t, int64(42), d.GetId())
	assert.Equal(t, "renamed.pdf", d.GetFileName())
	assert.Nil(t, d.BucketName)
	assert.Nil(t, d.FileDirectory)
	assert.Nil(t, d.SaveFileName)
	assert.Nil(t, d.Size)
	assert.Nil(t, d.ContentHash)
	assert.Nil(t, d.TenantId)
	assert.Equal(t, int64(8), d.GetUpdatedBy())
	assert.ElementsMatch(t, []string{"file_name", "updated_by"}, client.updated.UpdateMask.Paths)
}
