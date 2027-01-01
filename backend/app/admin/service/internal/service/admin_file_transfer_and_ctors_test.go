package service

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
)

func TestAdminFileTransferHelpersAndConstructors(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)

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

	dir, name, ext = parseKey(".env")
	assert.Equal(t, "", dir)
	assert.Equal(t, ".env", name)
	assert.Equal(t, "", ext)

	dir, name, ext = parseKey("README")
	assert.Equal(t, "", dir)
	assert.Equal(t, "README", name)
	assert.Equal(t, "", ext)

	// FileTransferService guards & mimeTypeToBucketName
	ft := NewFileTransferService(bctx, nil, nil)
	assert.NotNil(t, ft)
	assert.NotEmpty(t, ft.mimeTypeToBucketName("image/png"))
	assert.NotEmpty(t, ft.mimeTypeToBucketName("video/mp4"))
	assert.NotEmpty(t, ft.mimeTypeToBucketName("audio/mpeg"))
	assert.NotEmpty(t, ft.mimeTypeToBucketName("application/pdf"))
	assert.NotEmpty(t, ft.mimeTypeToBucketName("application/octet-stream"))
	_, err := ft.UploadFile(context.Background(), nil)
	assert.Error(t, err)
	_, err = ft.DownloadFile(context.Background(), nil)
	assert.Error(t, err)

	// Constructors currently at 0%
	assert.NotNil(t, NewAccountingService(bctx, nil))
	assert.NotNil(t, NewRouterService(bctx, nil, nil, nil, nil))
	assert.NotNil(t, NewApiAuditLogService(bctx, nil, nil))
	assert.NotNil(t, NewApprovalFlowService(bctx, nil))
	assert.NotNil(t, NewApprovalRequestService(bctx, nil))
	assert.NotNil(t, NewBillingService(bctx, nil))
	assert.NotNil(t, NewPlanAdminService(bctx, nil))
	assert.NotNil(t, NewDataAccessAuditLogService(bctx, nil))
	assert.NotNil(t, NewDictEntryService(bctx, nil))
	assert.NotNil(t, NewDictTypeService(bctx, nil))
	assert.NotNil(t, NewFileService(bctx, nil))
	assert.NotNil(t, NewPayableService(bctx, nil))
	assert.NotNil(t, NewPaymentService(bctx, nil))
	assert.NotNil(t, NewReceivableService(bctx, nil))
	assert.NotNil(t, NewReceiptService(bctx, nil))
	assert.NotNil(t, NewFinanceReportService(bctx, nil))
	assert.NotNil(t, NewInternalMessageCategoryService(bctx, nil))
	assert.NotNil(t, NewInternalMessageRecipientService(bctx, nil, nil))
	assert.NotNil(t, NewInternalMessageService(bctx, nil, nil, nil, nil, nil, 0))
}
