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

	storageV1 "go-wind-erp/api/gen/go/storage/service/v1"
	"go-wind-erp/pkg/oss"
)

type fakeFileServiceClient struct {
	storageV1.FileServiceClient
	createErr error
	getResp   *storageV1.File
	getErr    error
}

func (f *fakeFileServiceClient) Create(context.Context, *storageV1.CreateFileRequest, ...grpc.CallOption) (*storageV1.File, error) {
	if f.createErr != nil {
		return nil, f.createErr
	}
	return &storageV1.File{Id: trans.Ptr(int64(1))}, nil
}

func (f *fakeFileServiceClient) Get(context.Context, *storageV1.GetFileRequest, ...grpc.CallOption) (*storageV1.File, error) {
	if f.getErr != nil {
		return nil, f.getErr
	}
	return f.getResp, nil
}

func TestAppFileTransferService(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	_, authCtx := newAppTestCtx(t)

	// parseKey edge cases
	dir, name, ext := parseKey("")
	assert.Equal(t, "", dir)
	assert.Equal(t, "", name)
	assert.Equal(t, "", ext)

	dir, name, ext = parseKey("/folder/sub/")
	assert.Equal(t, "folder/sub", dir)
	assert.Equal(t, "", name)
	assert.Equal(t, "", ext)

	dir, name, ext = parseKey("/a/b/report.PDF")
	assert.Equal(t, "a/b", dir)
	assert.Equal(t, "report", name)
	assert.Equal(t, "pdf", ext)

	dir, name, ext = parseKey("top.txt")
	assert.Equal(t, "", dir)
	assert.Equal(t, "top", name)
	assert.Equal(t, "txt", ext)

	dir, name, ext = parseKey(".env")
	assert.Equal(t, "", dir)
	assert.Equal(t, ".env", name)
	assert.Equal(t, "", ext)

	dir, name, ext = parseKey("README")
	assert.Equal(t, "", dir)
	assert.Equal(t, "README", name)
	assert.Equal(t, "", ext)

	fileCli := &fakeFileServiceClient{}
	svc := NewFileTransferService(bctx, nil, fileCli)
	require.NotNil(t, svc)

	// recordFile success and error
	err := svc.recordFile(authCtx, 1, 42, "report.pdf", minio.UploadInfo{Bucket: "docs", Key: "/a/b/report.pdf", Size: 12}, "https://example.com/report.pdf")
	assert.NoError(t, err)

	fileCli.createErr = errors.New("db error")
	err = svc.recordFile(authCtx, 1, 42, "report.pdf", minio.UploadInfo{Bucket: "docs", Key: "report.pdf", Size: 12}, "https://example.com/report.pdf")
	assert.Error(t, err)
	fileCli.createErr = nil

	// uploadFile guards
	_, err = svc.PostUploadFile(authCtx, nil)
	assert.Error(t, err)
	_, err = svc.PutUploadFile(authCtx, &storageV1.UploadFileRequest{})
	assert.Error(t, err)
	_, err = svc.PostUploadFile(authCtx, &storageV1.UploadFileRequest{
		Source: &storageV1.UploadFileRequest_Presign{Presign: &storageV1.PresignOption{}},
	})
	assert.Error(t, err)

	// directUploadFile validation guards
	_, err = svc.directUploadFile(authCtx, nil)
	assert.Error(t, err)
	_, err = svc.PostUploadFile(authCtx, &storageV1.UploadFileRequest{
		Source: &storageV1.UploadFileRequest_File{File: []byte("abc")},
	})
	assert.Error(t, err)

	req := &storageV1.UploadFileRequest{
		Source:        &storageV1.UploadFileRequest_File{File: []byte("abc")},
		StorageObject: &storageV1.StorageObject{},
	}
	_, err = svc.directUploadFile(authCtx, req)
	assert.Error(t, err) // missing reader in context

	ctxWithReader := oss.WithUploadReader(authCtx, bytes.NewReader([]byte("abc")), 3)
	_, err = svc.directUploadFile(ctxWithReader, req)
	assert.Error(t, err) // missing mime

	req.Mime = trans.Ptr("text/plain")
	_, err = svc.directUploadFile(ctxWithReader, req)
	assert.Error(t, err) // missing source file name

	req.SourceFileName = trans.Ptr("test.txt")
	ctxNoAuth := oss.WithUploadReader(context.Background(), bytes.NewReader([]byte("abc")), 3)
	_, err = svc.directUploadFile(ctxNoAuth, req)
	assert.Error(t, err) // missing auth

	// DownloadFile guards
	_, err = svc.DownloadFile(context.Background(), nil)
	assert.Error(t, err) // missing auth
	_, err = svc.DownloadFile(authCtx, nil)
	assert.Error(t, err) // nil request
	_, err = svc.DownloadFile(authCtx, &storageV1.DownloadFileRequest{})
	assert.Error(t, err) // unknown selector
	_, err = svc.DownloadFile(authCtx, &storageV1.DownloadFileRequest{
		Selector: &storageV1.DownloadFileRequest_StorageObject{StorageObject: &storageV1.StorageObject{}},
	})
	assert.Error(t, err) // storageObject disabled
	_, err = svc.DownloadFile(authCtx, &storageV1.DownloadFileRequest{
		Selector: &storageV1.DownloadFileRequest_DownloadUrl{DownloadUrl: "https://example.com/a.txt"},
	})
	assert.Error(t, err) // downloadUrl disabled

	fileCli.getErr = errors.New("not found")
	_, err = svc.DownloadFile(authCtx, &storageV1.DownloadFileRequest{
		Selector: &storageV1.DownloadFileRequest_FileId{FileId: 99},
	})
	assert.Error(t, err)

	fileCli.getErr = nil
	fileCli.getResp = &storageV1.File{TenantId: trans.Ptr(int64(999))}
	_, err = svc.DownloadFile(authCtx, &storageV1.DownloadFileRequest{
		Selector: &storageV1.DownloadFileRequest_FileId{FileId: 1},
	})
	assert.Error(t, err) // forbidden cross-tenant

	// downloadFileFromURL invalid / blocked URL
	_, err = svc.downloadFileFromURL(authCtx, "http://127.0.0.1:8080/secret")
	assert.Error(t, err)
	_, err = svc.downloadFileFromURL(authCtx, "://bad-url")
	assert.Error(t, err)
}
