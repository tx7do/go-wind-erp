package oss

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"

	storageV1 "go-wind-erp/api/gen/go/storage/service/v1"
)

func newMockS3Client(t *testing.T, handler http.HandlerFunc) (*MinIOClient, *httptest.Server) {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	endpoint := strings.TrimPrefix(srv.URL, "http://")
	mc, err := minio.New(endpoint, &minio.Options{
		Creds:        credentials.NewStaticV4("key", "secret", ""),
		Secure:       false,
		Region:       "us-east-1",
		BucketLookup: minio.BucketLookupPath,
	})
	require.NoError(t, err)

	return &MinIOClient{
		mc:  mc,
		log: log.NewHelper(log.DefaultLogger),
		conf: &conf.OSS{
			Minio: &conf.OSS_MinIO{
				Endpoint:     endpoint,
				UploadHost:   endpoint,
				DownloadHost: endpoint,
				AccessKey:    "key",
				SecretKey:    "secret",
			},
		},
	}, srv
}

func TestUploadContext(t *testing.T) {
	r, sz := UploadReaderFromContext(context.Background())
	assert.Nil(t, r)
	assert.EqualValues(t, 0, sz)

	buf := bytes.NewBufferString("hello")
	ctx := WithUploadReader(context.Background(), buf, 5)
	r2, sz2 := UploadReaderFromContext(ctx)
	assert.Equal(t, buf, r2)
	assert.EqualValues(t, 5, sz2)
}

func TestMinIOClient_MockS3(t *testing.T) {
	bucketExists := true
	cli, _ := newMockS3Client(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodHead:
			if strings.Count(strings.Trim(r.URL.Path, "/"), "/") == 0 {
				if bucketExists {
					w.WriteHeader(http.StatusOK)
				} else {
					w.WriteHeader(http.StatusNotFound)
				}
				return
			}
			w.Header().Set("Content-Type", "text/plain")
			w.Header().Set("Content-Length", "5")
			w.Header().Set("Last-Modified", "Mon, 02 Jan 2006 15:04:05 GMT")
			w.Header().Set("ETag", `"etag123"`)
			w.WriteHeader(http.StatusOK)
		case http.MethodPut:
			w.Header().Set("ETag", `"etag123"`)
			w.WriteHeader(http.StatusOK)
		case http.MethodGet:
			if r.URL.RawQuery != "" && strings.Contains(r.URL.RawQuery, "list-type") {
				w.Header().Set("Content-Type", "application/xml")
				_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><ListBucketResult><Name>files</Name><IsTruncated>false</IsTruncated><Contents><Key>a.txt</Key><Size>5</Size><ETag>"e"</ETag><LastModified>2026-01-01T00:00:00.000Z</LastModified></Contents></ListBucketResult>`))
				return
			}
			w.Header().Set("Content-Type", "text/plain")
			w.Header().Set("Content-Length", "5")
			w.Header().Set("Last-Modified", "Mon, 02 Jan 2006 15:04:05 GMT")
			w.Header().Set("ETag", `"etag123"`)
			_, _ = w.Write([]byte("hello"))
		case http.MethodDelete:
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusOK)
		}
	})
	ctx := context.Background()

	assert.NotNil(t, cli.GetClient())

	// BucketExists true & EnsureBucketExists
	ok, err := cli.BucketExists(ctx, "files")
	require.NoError(t, err)
	assert.True(t, ok)
	require.NoError(t, cli.EnsureBucketExists(ctx, "files"))

	// BucketExists false -> MakeBucket
	bucketExists = false
	require.NoError(t, cli.EnsureBucketExists(ctx, "newbkt"))
	bucketExists = true

	// GetUploadPresignedUrl PUT & POST
	putResp, err := cli.GetUploadPresignedUrl(ctx, &storageV1.GetUploadPresignedUrlRequest{
		Method:        storageV1.GetUploadPresignedUrlRequest_Put,
		ContentType:   trans.Ptr("image/png"),
		ExpireSeconds: trans.Ptr(int32(120)),
	})
	require.NoError(t, err)
	assert.NotEmpty(t, putResp.GetUploadUrl())
	assert.NotEmpty(t, putResp.GetDownloadUrl())

	postResp, err := cli.GetUploadPresignedUrl(ctx, &storageV1.GetUploadPresignedUrlRequest{
		Method:      storageV1.GetUploadPresignedUrlRequest_Post,
		ContentType: trans.Ptr("image/png"),
		BucketName:  trans.Ptr("images"),
	})
	require.NoError(t, err)
	assert.NotEmpty(t, postResp.GetUploadUrl())
	assert.NotEmpty(t, postResp.GetFormData())

	// ListFile
	listResp, err := cli.ListFile(ctx, &storageV1.ListOssFileRequest{
		BucketName: trans.Ptr("files"),
		Recursive:  trans.Ptr(true),
	})
	require.NoError(t, err)
	assert.Contains(t, listResp.GetFiles(), "a.txt")

	// DeleteFile validation & success
	assert.Error(t, cli.DeleteFile(ctx, "", "a.txt"))
	assert.Error(t, cli.DeleteFile(ctx, "files", ""))
	require.NoError(t, cli.DeleteFile(ctx, "files", "a.txt"))

	// UploadFile validation & success
	_, _, _, err = cli.UploadFile(ctx, "files", "a.txt", "text/plain", bytes.NewReader(nil), 0)
	assert.Error(t, err)

	_, path, dlUrl, err := cli.UploadFile(ctx, "", "", "", bytes.NewBufferString("hello"), 5)
	require.NoError(t, err)
	assert.NotEmpty(t, path)
	assert.NotEmpty(t, dlUrl)

	// GetDownloadUrl: direct, presigned, fileId (not implemented), invalid selector
	dlDirect, err := cli.GetDownloadUrl(ctx, &storageV1.GetDownloadInfoRequest{
		Selector: &storageV1.GetDownloadInfoRequest_StorageObject{
			StorageObject: &storageV1.StorageObject{BucketName: trans.Ptr("files"), ObjectName: trans.Ptr("a.txt")},
		},
		PreferPresignedUrl: trans.Ptr(false),
	})
	require.NoError(t, err)
	assert.Equal(t, []byte("hello"), dlDirect.GetFile())

	dlPresigned, err := cli.GetDownloadUrl(ctx, &storageV1.GetDownloadInfoRequest{
		Selector: &storageV1.GetDownloadInfoRequest_StorageObject{
			StorageObject: &storageV1.StorageObject{BucketName: trans.Ptr("files"), ObjectName: trans.Ptr("a.txt")},
		},
		PreferPresignedUrl:   trans.Ptr(true),
		PresignExpireSeconds: trans.Ptr(int32(60)),
		AcceptMime:           trans.Ptr("text/plain"),
	})
	require.NoError(t, err)
	assert.NotEmpty(t, dlPresigned.GetDownloadUrl())

	_, err = cli.GetDownloadUrl(ctx, &storageV1.GetDownloadInfoRequest{
		Selector: &storageV1.GetDownloadInfoRequest_FileId{FileId: 1},
	})
	assert.Error(t, err)

	_, err = cli.GetDownloadUrl(ctx, &storageV1.GetDownloadInfoRequest{})
	assert.Error(t, err)

	// DownloadFile: direct, presigned, fileId, invalid selector
	fDirect, err := cli.DownloadFile(ctx, &storageV1.DownloadFileRequest{
		Selector: &storageV1.DownloadFileRequest_StorageObject{
			StorageObject: &storageV1.StorageObject{BucketName: trans.Ptr("files"), ObjectName: trans.Ptr("a.txt")},
		},
		PreferPresignedUrl: trans.Ptr(false),
		AcceptMime:         trans.Ptr("text/plain"),
	})
	require.NoError(t, err)
	assert.Equal(t, []byte("hello"), fDirect.GetFile())

	fPresigned, err := cli.DownloadFile(ctx, &storageV1.DownloadFileRequest{
		Selector: &storageV1.DownloadFileRequest_StorageObject{
			StorageObject: &storageV1.StorageObject{BucketName: trans.Ptr("files"), ObjectName: trans.Ptr("a.txt")},
		},
		PreferPresignedUrl:   trans.Ptr(true),
		PresignExpireSeconds: trans.Ptr(int32(60)),
	})
	require.NoError(t, err)
	assert.NotEmpty(t, fPresigned.GetDownloadUrl())

	_, err = cli.DownloadFile(ctx, &storageV1.DownloadFileRequest{
		Selector: &storageV1.DownloadFileRequest_FileId{FileId: 1},
	})
	assert.Error(t, err)

	_, err = cli.DownloadFile(ctx, &storageV1.DownloadFileRequest{})
	assert.Error(t, err)
}
