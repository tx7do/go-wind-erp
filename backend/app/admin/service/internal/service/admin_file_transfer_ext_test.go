package service

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/grpc"

	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
	storageV1 "go-wind-erp/api/gen/go/storage/service/v1"
	"go-wind-erp/pkg/middleware/auth"
	"go-wind-erp/pkg/oss"
)

type fakeAdminFileClient struct {
	storageV1.FileServiceClient
	createErr error
	getResp   *storageV1.File
	getErr    error
}

func (f *fakeAdminFileClient) Create(context.Context, *storageV1.CreateFileRequest, ...grpc.CallOption) (*storageV1.File, error) {
	if f.createErr != nil {
		return nil, f.createErr
	}
	return &storageV1.File{Id: trans.Ptr(int64(1))}, nil
}

func (f *fakeAdminFileClient) Get(context.Context, *storageV1.GetFileRequest, ...grpc.CallOption) (*storageV1.File, error) {
	if f.getErr != nil {
		return nil, f.getErr
	}
	return f.getResp, nil
}

func TestAdminFileTransferService_Ext(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	authCtx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId:   10,
		TenantId: trans.Ptr(int64(1)),
		Username: trans.Ptr("admin"),
	})

	cli := &fakeAdminFileClient{}
	svc := NewFileTransferService(bctx, nil, cli)
	require.NotNil(t, svc)

	// recordFile success & error
	f, err := svc.recordFile(authCtx, 1, 10, "doc.pdf", minio.UploadInfo{Bucket: "docs", Key: "/a/doc.pdf", Size: 10}, "https://example.com/doc.pdf")
	assert.NoError(t, err)
	assert.NotNil(t, f)

	cli.createErr = errors.New("db error")
	_, err = svc.recordFile(authCtx, 1, 10, "doc.pdf", minio.UploadInfo{Bucket: "docs", Key: "doc.pdf", Size: 10}, "https://example.com/doc.pdf")
	assert.Error(t, err)
	cli.createErr = nil

	// UploadFile branches
	_, err = svc.UploadFile(authCtx, &storageV1.UploadFileRequest{})
	assert.Error(t, err)
	_, err = svc.UploadFile(authCtx, &storageV1.UploadFileRequest{
		Source: &storageV1.UploadFileRequest_Presign{Presign: &storageV1.PresignOption{}},
	})
	assert.Error(t, err)
	_, err = svc.directUploadFile(authCtx, nil)
	assert.Error(t, err)
	_, err = svc.directUploadFile(authCtx, &storageV1.UploadFileRequest{StorageObject: &storageV1.StorageObject{}})
	assert.Error(t, err)

	req := &storageV1.UploadFileRequest{
		Source:        &storageV1.UploadFileRequest_File{File: []byte("hi")},
		StorageObject: &storageV1.StorageObject{},
	}
	ctxR := oss.WithUploadReader(authCtx, bytes.NewReader([]byte("hi")), 2)
	_, err = svc.directUploadFile(ctxR, req)
	assert.Error(t, err) // missing mime
	req.Mime = trans.Ptr("text/plain")
	_, err = svc.directUploadFile(ctxR, req)
	assert.Error(t, err) // missing source file name
	req.SourceFileName = trans.Ptr("a.txt")
	_, err = svc.directUploadFile(oss.WithUploadReader(context.Background(), bytes.NewReader([]byte("hi")), 2), req)
	assert.Error(t, err) // missing auth

	// DownloadFile branches
	_, err = svc.DownloadFile(authCtx, &storageV1.DownloadFileRequest{})
	assert.Error(t, err)
	_, err = svc.DownloadFile(authCtx, &storageV1.DownloadFileRequest{
		Selector: &storageV1.DownloadFileRequest_StorageObject{StorageObject: &storageV1.StorageObject{}},
	})
	assert.Error(t, err)
	_, err = svc.DownloadFile(authCtx, &storageV1.DownloadFileRequest{
		Selector: &storageV1.DownloadFileRequest_DownloadUrl{DownloadUrl: "https://example.com/a.txt"},
	})
	assert.Error(t, err)

	cli.getErr = errors.New("nf")
	_, err = svc.DownloadFile(authCtx, &storageV1.DownloadFileRequest{
		Selector: &storageV1.DownloadFileRequest_FileId{FileId: 99},
	})
	assert.Error(t, err)

	cli.getErr = nil
	cli.getResp = &storageV1.File{TenantId: trans.Ptr(int64(999))}
	_, err = svc.DownloadFile(authCtx, &storageV1.DownloadFileRequest{
		Selector: &storageV1.DownloadFileRequest_FileId{FileId: 1},
	})
	assert.Error(t, err)

	// downloadFileFromURL invalid / blocked
	_, err = svc.downloadFileFromURL(authCtx, "http://127.0.0.1:8080/secret")
	assert.Error(t, err)
	_, err = svc.downloadFileFromURL(authCtx, "://bad")
	assert.Error(t, err)
}
