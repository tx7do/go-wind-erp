package server

import (
	"bytes"
	"context"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"strings"
	"testing"

	"github.com/go-kratos/kratos/v2/middleware"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	storageV1 "go-wind-erp/api/gen/go/storage/service/v1"
)

func newMultipartUploadReq(t *testing.T, fields map[string]string, fileName, contentType, content string) *http.Request {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for k, v := range fields {
		require.NoError(t, mw.WriteField(k, v))
	}
	h := make(textproto.MIMEHeader)
	h.Set("Content-Disposition", `form-data; name="file"; filename="`+fileName+`"`)
	h.Set("Content-Type", contentType)
	fw, err := mw.CreatePart(h)
	require.NoError(t, err)
	_, err = fw.Write([]byte(content))
	require.NoError(t, err)
	require.NoError(t, mw.Close())

	req := httptest.NewRequest(http.MethodPost, "/admin/v1/file/upload", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	return req
}

func TestApplyUploadFileFormMeta(t *testing.T) {
	// Default values from FileHeader
	srv := khttp.NewServer(khttp.Address("127.0.0.1:0"))
	var tested int
	srv.Route("/").POST("/test-meta-default", func(ctx khttp.Context) error {
		tested++
		_, fh, err := ctx.Request().FormFile("file")
		require.NoError(t, err)
		var in storageV1.UploadFileRequest
		require.NoError(t, applyUploadFileFormMeta(ctx, &in, fh))
		assert.Equal(t, "doc.txt", in.GetSourceFileName())
		assert.Equal(t, "text/plain", in.GetMime())
		assert.EqualValues(t, 5, in.GetSize())
		return ctx.Result(200, "ok")
	})

	req := newMultipartUploadReq(t, nil, "doc.txt", "text/plain", "hello")
	req.URL.Path = "/test-meta-default"
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	assert.Equal(t, 1, tested)
	assert.Equal(t, 200, rec.Code)

	// Explicit form fields + valid storageObject JSON
	srv.Route("/").POST("/test-meta-explicit", func(ctx khttp.Context) error {
		tested++
		_, fh, err := ctx.Request().FormFile("file")
		require.NoError(t, err)
		var in storageV1.UploadFileRequest
		require.NoError(t, applyUploadFileFormMeta(ctx, &in, fh))
		assert.Equal(t, "custom.bin", in.GetSourceFileName())
		assert.Equal(t, "application/octet-stream", in.GetMime())
		assert.EqualValues(t, 99, in.GetSize())
		require.NotNil(t, in.GetStorageObject())
		assert.Equal(t, "images", in.GetStorageObject().GetBucketName())
		return ctx.Result(200, "ok")
	})
	req2 := newMultipartUploadReq(t, map[string]string{
		"sourceFileName": "custom.bin",
		"mime":           "application/octet-stream",
		"size":           "99",
		"storageObject":  `{"bucketName":"images"}`,
	}, "doc.txt", "text/plain", "hello")
	req2.URL.Path = "/test-meta-explicit"
	rec2 := httptest.NewRecorder()
	srv.ServeHTTP(rec2, req2)
	assert.Equal(t, 2, tested)
	assert.Equal(t, 200, rec2.Code)

	// Invalid storageObject JSON returns error
	srv.Route("/").POST("/test-meta-badjson", func(ctx khttp.Context) error {
		tested++
		_, fh, err := ctx.Request().FormFile("file")
		require.NoError(t, err)
		var in storageV1.UploadFileRequest
		err = applyUploadFileFormMeta(ctx, &in, fh)
		assert.Error(t, err)
		return ctx.Result(400, "bad")
	})
	req3 := newMultipartUploadReq(t, map[string]string{
		"storageObject": `{not-json`,
	}, "doc.txt", "text/plain", "hello")
	req3.URL.Path = "/test-meta-badjson"
	rec3 := httptest.NewRecorder()
	srv.ServeHTTP(rec3, req3)
	assert.Equal(t, 3, tested)
}

func TestFileTransferHandlers_MiddlewareShortCircuit(t *testing.T) {
	// Verify route registration, upload body guard, and middleware execution order
	srv := khttp.NewServer(
		khttp.Address("127.0.0.1:0"),
		khttp.Middleware(func(h middleware.Handler) middleware.Handler {
			return func(ctx context.Context, req interface{}) (interface{}, error) {
				return nil, storageV1.ErrorUploadFailed("short-circuit")
			}
		}),
	)
	registerFileTransferServiceHandler(srv, nil)

	// Upload POST hits middleware short-circuit cleanly without calling nil svc
	req := httptest.NewRequest(http.MethodPost, "/admin/v1/file/upload", strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	assert.Equal(t, 500, rec.Code)

	// Upload PUT
	reqPut := httptest.NewRequest(http.MethodPut, "/admin/v1/file/upload", strings.NewReader(`{}`))
	reqPut.Header.Set("Content-Type", "application/json")
	recPut := httptest.NewRecorder()
	srv.ServeHTTP(recPut, reqPut)
	assert.Equal(t, 500, recPut.Code)

	// Download GET
	reqDl := httptest.NewRequest(http.MethodGet, "/admin/v1/file/download?fileId=1", nil)
	recDl := httptest.NewRecorder()
	srv.ServeHTTP(recDl, reqDl)
	assert.Equal(t, 500, recDl.Code)
}

func TestDownloadFileHandler_Branches(t *testing.T) {
	var resp *storageV1.DownloadFileResponse
	srv := khttp.NewServer(
		khttp.Address("127.0.0.1:0"),
		khttp.Middleware(func(h middleware.Handler) middleware.Handler {
			return func(ctx context.Context, req interface{}) (interface{}, error) {
				return resp, nil
			}
		}),
	)
	registerFileTransferServiceHandler(srv, nil)

	// Empty file bytes -> JSON 200
	resp = &storageV1.DownloadFileResponse{}
	req := httptest.NewRequest(http.MethodGet, "/admin/v1/file/download?fileId=1", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	assert.Equal(t, 200, rec.Code)

	// Full download 200 (default mime & filename)
	resp = &storageV1.DownloadFileResponse{
		Content: &storageV1.DownloadFileResponse_File{File: []byte("0123456789")},
	}
	reqFull := httptest.NewRequest(http.MethodGet, "/admin/v1/file/download?fileId=1", nil)
	recFull := httptest.NewRecorder()
	srv.ServeHTTP(recFull, reqFull)
	assert.Equal(t, 200, recFull.Code)
	assert.Equal(t, "0123456789", recFull.Body.String())
	assert.Equal(t, "application/octet-stream", recFull.Header().Get("Content-Type"))

	// Range 206 (closed range)
	reqR1 := httptest.NewRequest(http.MethodGet, "/admin/v1/file/download?fileId=1", nil)
	reqR1.Header.Set("Range", "bytes=2-5")
	recR1 := httptest.NewRecorder()
	srv.ServeHTTP(recR1, reqR1)
	assert.Equal(t, 206, recR1.Code)
	assert.Equal(t, "2345", recR1.Body.String())

	// Range 206 (open-ended range)
	reqR2 := httptest.NewRequest(http.MethodGet, "/admin/v1/file/download?fileId=1", nil)
	reqR2.Header.Set("Range", "bytes=7-")
	recR2 := httptest.NewRecorder()
	srv.ServeHTTP(recR2, reqR2)
	assert.Equal(t, 206, recR2.Code)
	assert.Equal(t, "789", recR2.Body.String())

	// Range 416 (start >= total)
	reqR3 := httptest.NewRequest(http.MethodGet, "/admin/v1/file/download?fileId=1", nil)
	reqR3.Header.Set("Range", "bytes=99-")
	recR3 := httptest.NewRecorder()
	srv.ServeHTTP(recR3, reqR3)
	assert.Equal(t, 416, recR3.Code)

	// Invalid Range cases -> 400
	for _, hdr := range []string{"bytes=bad", "bytes=abc-2", "bytes=5-2"} {
		reqBad := httptest.NewRequest(http.MethodGet, "/admin/v1/file/download?fileId=1", nil)
		reqBad.Header.Set("Range", hdr)
		recBad := httptest.NewRecorder()
		srv.ServeHTTP(recBad, reqBad)
		assert.Equal(t, 400, recBad.Code, hdr)
	}
}
