package service

import (
	"testing"

	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"

	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	storageV1 "go-wind-erp/api/gen/go/storage/service/v1"
	"go-wind-erp/app/core/service/internal/data"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestOSS_FileTransferService_Boost(t *testing.T) {
	ctx, bctx, ec := newCoreTestEnv(t)
	sysCtx := viewer.WithSystemContext(ctx)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))

	f, name, ext := parseKey("")
	assert.Equal(t, "", f+name+ext)
	f, name, ext = parseKey("/dir/sub/")
	assert.Equal(t, "dir/sub", f)
	f, name, ext = parseKey("/a/b/.env")
	assert.Equal(t, ".env", name)
	assert.Equal(t, "", ext)
	f, name, ext = parseKey("a/b/report.PDF")
	assert.Equal(t, "a/b", f)
	assert.Equal(t, "report", name)
	assert.Equal(t, "pdf", ext)

	ftSvc := NewFileTransferService(bctx, nil, data.NewFileRepo(bctx, ec))
	_, err := ftSvc.UploadFile(tCtx, nil)
	assert.Error(t, err)
	_, err = ftSvc.UploadFile(tCtx, &storageV1.UploadFileRequest{})
	assert.Error(t, err)
	_, err = ftSvc.UploadFile(tCtx, &storageV1.UploadFileRequest{Source: &storageV1.UploadFileRequest_Presign{Presign: &storageV1.PresignOption{}}})
	assert.Error(t, err)
	_, err = ftSvc.UploadFile(tCtx, &storageV1.UploadFileRequest{Source: &storageV1.UploadFileRequest_File{File: []byte("x")}})
	assert.Error(t, err)
	_, err = ftSvc.DownloadFile(tCtx, nil)
	assert.Error(t, err)
	_, err = ftSvc.DownloadFile(tCtx, &storageV1.DownloadFileRequest{})
	assert.Error(t, err)
	_, err = ftSvc.DownloadFile(tCtx, &storageV1.DownloadFileRequest{Selector: &storageV1.DownloadFileRequest_FileId{FileId: 999999}})
	assert.Error(t, err)
	_, err = ftSvc.DownloadFile(tCtx, &storageV1.DownloadFileRequest{Selector: &storageV1.DownloadFileRequest_DownloadUrl{DownloadUrl: "http://127.0.0.1/secret"}})
	assert.Error(t, err)

	err = ftSvc.recordFile(sysCtx, 1, 1, "doc.txt", minio.UploadInfo{Bucket: "b", Key: "dir/doc.txt", Size: 12}, "https://example.com/doc.txt")
	require.NoError(t, err)
}
