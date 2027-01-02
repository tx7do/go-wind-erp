package service

import (
	"encoding/base64"
	"testing"

	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/aggregator"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
	"go-wind-erp/app/core/service/internal/data"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestOSS_UserAndOrgUnitService_Boost(t *testing.T) {
	ctx, bctx, ec := newCoreTestEnv(t)
	sysCtx := viewer.WithSystemContext(ctx)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))

	// Seed relation entities
	tenantEnt, err := ec.Client().Tenant.Create().
		SetName("Acme").SetCode("acme").Save(sysCtx)
	require.NoError(t, err)
	roleEnt, err := ec.Client().Role.Create().
		SetTenantID(1).SetName("Admin").SetCode("ADMIN").Save(tCtx)
	require.NoError(t, err)
	orgEnt, err := ec.Client().OrgUnit.Create().
		SetTenantID(1).SetName("HQ").SetCode("HQ").Save(tCtx)
	require.NoError(t, err)
	posEnt, err := ec.Client().Position.Create().
		SetTenantID(1).SetOrgUnitID(orgEnt.ID).SetName("Lead").SetCode("LEAD").Save(tCtx)
	require.NoError(t, err)
	uEnt, err := ec.Client().User.Create().
		SetTenantID(1).SetUsername("u1").SetRealname("User One").Save(tCtx)
	require.NoError(t, err)

	// Recreate viewer with real user id for DeleteAvatar
	uCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(uEnt.ID, tenantEnt.ID, 0, "acme", identityV1.DataScope_ALL))

	userRoleRepo := data.NewUserRoleRepo(bctx, ec)
	userOrgRepo := data.NewUserOrgUnitRepo(bctx, ec)
	userPosRepo := data.NewUserPositionRepo(bctx, ec)
	memRoleRepo := data.NewMembershipRoleRepo(bctx, ec)
	memPosRepo := data.NewMembershipPositionRepo(bctx, ec)
	memOrgRepo := data.NewMembershipOrgUnitRepo(bctx, ec)
	memRepo := data.NewMembershipRepo(bctx, ec, memRoleRepo, memPosRepo, memOrgRepo)
	userRepo := data.NewUserRepo(bctx, ec, userRoleRepo, userOrgRepo, userPosRepo, memRepo)

	permApiRepo := data.NewPermissionApiRepo(bctx, ec)
	permMenuRepo := data.NewPermissionMenuRepo(bctx, ec)
	rolePermRepo := data.NewRolePermissionRepo(bctx, ec)
	roleMetaRepo := data.NewRoleMetadataRepo(bctx, ec)
	permRepo := data.NewPermissionRepo(bctx, ec, permApiRepo, permMenuRepo, rolePermRepo)
	roleRepo := data.NewRoleRepo(bctx, ec, rolePermRepo, permRepo, roleMetaRepo, userRoleRepo)
	posRepo := data.NewPositionRepo(bctx, ec)
	orgRepo := data.NewOrgUnitRepo(bctx, ec)
	tenantRepo := data.NewTenantRepo(bctx, ec)
	fileRepo := data.NewFileRepo(bctx, ec)

	svc := NewUserService(bctx, userRepo, roleRepo, nil, posRepo, orgRepo, tenantRepo, memRepo, nil, fileRepo, nil, nil)

	// Relation enrichment (all 4 sets, single & multi IDs)
	users := []*identityV1.User{
		{
			Id:          trans.Ptr(uEnt.ID),
			TenantId:    trans.Ptr(tenantEnt.ID),
			RoleId:      trans.Ptr(roleEnt.ID),
			RoleIds:     []int64{roleEnt.ID},
			OrgUnitId:   trans.Ptr(orgEnt.ID),
			OrgUnitIds:  []int64{orgEnt.ID},
			PositionId:  trans.Ptr(posEnt.ID),
			PositionIds: []int64{posEnt.ID},
		},
	}
	require.NoError(t, svc.enrichRelations(tCtx, users))
	assert.Equal(t, "Acme", users[0].GetTenantName())
	assert.NotEmpty(t, users[0].GetRoleNames())
	assert.Equal(t, "HQ", users[0].GetOrgUnitName())
	assert.Equal(t, "Lead", users[0].GetPositionName())

	// Directly touch empty fetchRelationInfo path
	require.NoError(t, svc.fetchRelationInfo(
		tCtx,
		make(aggregator.ResourceMap[int64, *permissionV1.Role]),
		make(aggregator.ResourceMap[int64, *identityV1.Tenant]),
		make(aggregator.ResourceMap[int64, *identityV1.OrgUnit]),
		make(aggregator.ResourceMap[int64, *identityV1.Position]),
	))

	// recordAvatarAsset
	require.NoError(t, svc.recordAvatarAsset(sysCtx, 1, uEnt.ID, "av.png", minio.UploadInfo{
		Bucket: "avatars",
		Key:    "u/1/av.png",
		Size:   100,
	}, "https://example.com/av.png"))

	// fetchAvatarBytes
	raw, err := svc.fetchAvatarBytes(tCtx, &identityV1.UploadAvatarRequest{
		Source: &identityV1.UploadAvatarRequest_ImageBase64{
			ImageBase64: base64.StdEncoding.EncodeToString([]byte("pngdata")),
		},
	})
	require.NoError(t, err)
	assert.Equal(t, []byte("pngdata"), raw)

	_, err = svc.fetchAvatarBytes(tCtx, &identityV1.UploadAvatarRequest{
		Source: &identityV1.UploadAvatarRequest_ImageBase64{ImageBase64: "!!!"},
	})
	assert.Error(t, err)
	_, err = svc.fetchAvatarBytes(tCtx, &identityV1.UploadAvatarRequest{
		Source: &identityV1.UploadAvatarRequest_ImageUrl{ImageUrl: "http://127.0.0.1/av.png"},
	})
	assert.Error(t, err)
	_, err = svc.fetchAvatarBytes(tCtx, &identityV1.UploadAvatarRequest{})
	assert.Error(t, err)

	// UploadAvatar / DeleteAvatar guards
	_, err = svc.UploadAvatar(ctx, &identityV1.UploadAvatarRequest{})
	assert.Error(t, err)
	_, err = svc.UploadAvatar(uCtx, &identityV1.UploadAvatarRequest{
		Source: &identityV1.UploadAvatarRequest_ImageBase64{ImageBase64: "!!!"},
	})
	assert.Error(t, err)
	_, err = svc.UploadAvatar(uCtx, &identityV1.UploadAvatarRequest{
		Source: &identityV1.UploadAvatarRequest_ImageBase64{ImageBase64: ""},
	})
	assert.Error(t, err)
	_, err = svc.DeleteAvatar(ctx, &emptypb.Empty{})
	assert.Error(t, err)
	_, err = svc.DeleteAvatar(uCtx, &emptypb.Empty{})
	require.NoError(t, err)

	// VerifyContact / BindContact guards
	_, err = svc.VerifyContact(uCtx, &identityV1.VerifyContactRequest{})
	assert.Error(t, err)
	_, err = svc.VerifyContact(uCtx, &identityV1.VerifyContactRequest{Contact: &identityV1.VerifyContactRequest_Phone{Phone: nil}})
	assert.Error(t, err)
	_, err = svc.VerifyContact(uCtx, &identityV1.VerifyContactRequest{Contact: &identityV1.VerifyContactRequest_Email{Email: nil}})
	assert.Error(t, err)

	_, err = svc.BindContact(ctx, &identityV1.BindContactRequest{})
	assert.Error(t, err)
	_, err = svc.BindContact(uCtx, &identityV1.BindContactRequest{})
	assert.Error(t, err)
	_, err = svc.BindContact(uCtx, &identityV1.BindContactRequest{Contact: &identityV1.BindContactRequest_Phone{Phone: nil}})
	assert.Error(t, err)
	_, err = svc.BindContact(uCtx, &identityV1.BindContactRequest{Contact: &identityV1.BindContactRequest_Email{Email: nil}})
	assert.Error(t, err)
	_, err = svc.BindContact(uCtx, &identityV1.BindContactRequest{Contact: &identityV1.BindContactRequest_Phone{Phone: &identityV1.BindPhoneRequest{}}})
	assert.Error(t, err)

	// OrgUnitService CRUD + enrichment
	orgSvc := NewOrgUnitService(bctx, orgRepo, userRepo)
	_, err = orgSvc.Create(tCtx, nil)
	assert.Error(t, err)
	_, err = orgSvc.Update(tCtx, nil)
	assert.Error(t, err)
	_, err = orgSvc.Create(tCtx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{
			Name:          trans.Ptr("Eng"),
			Code:          trans.Ptr("ENG"),
			LeaderId:      trans.Ptr(uEnt.ID),
			ContactUserId: trans.Ptr(uEnt.ID),
		},
	})
	require.NoError(t, err)
	cntResp, err := orgSvc.Count(tCtx, nil)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, cntResp.GetCount(), int64(1))
	oList, err := orgSvc.List(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	require.NotEmpty(t, oList.Items)
	oID := oList.Items[len(oList.Items)-1].GetId()
	_, err = orgSvc.Get(tCtx, &identityV1.GetOrgUnitRequest{QueryBy: &identityV1.GetOrgUnitRequest_Id{Id: oID}})
	require.NoError(t, err)
	_, err = orgSvc.Update(tCtx, &identityV1.UpdateOrgUnitRequest{
		Id:         oID,
		Data:       &identityV1.OrgUnit{Name: trans.Ptr("Eng 2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)
	_, err = orgSvc.Delete(tCtx, &identityV1.DeleteOrgUnitRequest{QueryBy: &identityV1.DeleteOrgUnitRequest_Id{Id: oID}})
	require.NoError(t, err)
}
