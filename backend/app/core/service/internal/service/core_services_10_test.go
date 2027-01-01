package service

import (
	"testing"

	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/password"
	"github.com/tx7do/go-utils/trans"

	"go-wind-erp/app/core/service/internal/data"

	storageV1 "go-wind-erp/api/gen/go/storage/service/v1"
)

func TestCoreServices_Batch10_FileTransferAndDemoData(t *testing.T) {
	ctx, bctx, ec := newCoreTestEnv(t)

	// --- FileTransferService ---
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

	fileRepo := data.NewFileRepo(bctx, ec)
	ftSvc := NewFileTransferService(bctx, nil, fileRepo)

	_, err := ftSvc.UploadFile(ctx, nil)
	require.Error(t, err)
	_, err = ftSvc.UploadFile(ctx, &storageV1.UploadFileRequest{})
	require.Error(t, err)
	_, err = ftSvc.UploadFile(ctx, &storageV1.UploadFileRequest{
		Source: &storageV1.UploadFileRequest_Presign{Presign: &storageV1.PresignOption{}},
	})
	require.Error(t, err)
	_, err = ftSvc.UploadFile(ctx, &storageV1.UploadFileRequest{
		Source: &storageV1.UploadFileRequest_File{File: []byte("abc")},
	})
	require.Error(t, err)
	_, err = ftSvc.UploadFile(ctx, &storageV1.UploadFileRequest{
		StorageObject: &storageV1.StorageObject{BucketName: trans.Ptr("b")},
		Source:        &storageV1.UploadFileRequest_File{File: []byte("abc")},
	})
	require.Error(t, err)

	_, err = ftSvc.DownloadFile(ctx, nil)
	require.Error(t, err)
	_, err = ftSvc.DownloadFile(ctx, &storageV1.DownloadFileRequest{})
	require.Error(t, err)
	_, err = ftSvc.DownloadFile(ctx, &storageV1.DownloadFileRequest{
		Selector: &storageV1.DownloadFileRequest_FileId{FileId: 99999},
	})
	require.Error(t, err)
	// Invalid/private URL rejected by SafeHTTPClient / ValidateURL
	_, err = ftSvc.DownloadFile(ctx, &storageV1.DownloadFileRequest{
		Selector: &storageV1.DownloadFileRequest_DownloadUrl{DownloadUrl: "http://127.0.0.1:1/secret"},
	})
	require.Error(t, err)

	// recordFile directly saves metadata into SQLite
	require.NoError(t, ftSvc.recordFile(ctx, 1, 1, "invoice.pdf", minio.UploadInfo{
		Bucket: "docs",
		Key:    "2026/invoice.pdf",
		Size:   123,
	}, "https://example.com/2026/invoice.pdf"))
	files, err := fileRepo.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Len(t, files.Items, 1)

	// --- DemoDataService ---
	permApiRepo := data.NewPermissionApiRepo(bctx, ec)
	permMenuRepo := data.NewPermissionMenuRepo(bctx, ec)
	rolePermRepo := data.NewRolePermissionRepo(bctx, ec)
	permRepo := data.NewPermissionRepo(bctx, ec, permApiRepo, permMenuRepo, rolePermRepo)
	roleMetaRepo := data.NewRoleMetadataRepo(bctx, ec)
	userRoleRepo := data.NewUserRoleRepo(bctx, ec)
	roleRepo := data.NewRoleRepo(bctx, ec, rolePermRepo, permRepo, roleMetaRepo, userRoleRepo)
	userOrgUnitRepo := data.NewUserOrgUnitRepo(bctx, ec)
	userPosRepo := data.NewUserPositionRepo(bctx, ec)
	memOrgRepo := data.NewMembershipOrgUnitRepo(bctx, ec)
	memPosRepo := data.NewMembershipPositionRepo(bctx, ec)
	memRoleRepo := data.NewMembershipRoleRepo(bctx, ec)
	memRepo := data.NewMembershipRepo(bctx, ec, memRoleRepo, memPosRepo, memOrgRepo)
	userRepo := data.NewUserRepo(bctx, ec, userRoleRepo, userOrgUnitRepo, userPosRepo, memRepo)
	credCrypto, err := password.CreateCrypto("bcrypt")
	require.NoError(t, err)
	credRepo := data.NewUserCredentialRepo(bctx, ec, credCrypto)
	tenantRepo := data.NewTenantRepo(bctx, ec)
	locRepo := data.NewLocationRepo(bctx, ec)
	whSvc := NewWarehouseService(bctx, data.NewWarehouseRepo(bctx, ec), locRepo)
	prodSvc := NewProductService(bctx, data.NewProductRepo(bctx, ec))
	supSvc := NewSupplierService(bctx, data.NewSupplierRepo(bctx, ec))
	custSvc := NewCustomerService(bctx, data.NewCustomerRepo(bctx, ec))
	tenantSvc := NewTenantService(bctx, tenantRepo, userRepo, credRepo, roleRepo, locRepo, whSvc, prodSvc, supSvc, custSvc)
	sqRepo := data.NewStockQuantRepo(bctx, ec)

	// Seed default role templates (including tenant:manager template) and default admin user
	_ = NewPermissionService(bctx, permRepo, data.NewPermissionGroupRepo(bctx, ec), data.NewMenuRepo(bctx, ec), data.NewApiRepo(bctx, ec), roleRepo)
	_ = NewRoleService(bctx, roleRepo, tenantRepo, userRoleRepo, userRepo)
	_ = NewUserService(bctx, userRepo, roleRepo, credRepo, data.NewPositionRepo(bctx, ec), data.NewOrgUnitRepo(bctx, ec), tenantRepo, memRepo, nil, nil, nil, nil)

	// Disabled mode does nothing
	t.Setenv("ERP_DEMO_SEED", "false")
	_ = NewDemoDataService(bctx, tenantSvc, whSvc, prodSvc, supSvc, sqRepo, locRepo)

	// Enabled mode seeds demo tenant, locations, warehouses, products, suppliers, stock quants
	t.Setenv("ERP_DEMO_SEED", "true")
	_ = NewDemoDataService(bctx, tenantSvc, whSvc, prodSvc, supSvc, sqRepo, locRepo)
	// Running a second time is idempotent
	_ = NewDemoDataService(bctx, tenantSvc, whSvc, prodSvc, supSvc, sqRepo, locRepo)

	tenants, err := tenantRepo.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.NotEmpty(t, tenants.Items)
}
