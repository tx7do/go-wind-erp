package service

import (
	"context"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"

	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
	"go-wind-erp/app/core/service/internal/data"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

type fakeContactSender struct {
	lastDest string
	lastCode string
}

func (f *fakeContactSender) Send(_ context.Context, dest, code string) error {
	f.lastDest = dest
	f.lastCode = code
	return nil
}

func TestUserService_RelationsAndContactFlow(t *testing.T) {
	ctx, bctx, ec := newCoreTestEnv(t)
	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer rdb.Close()

	cc := data.NewContactCodeCache(bctx, rdb)
	sender := &fakeContactSender{}

	permRepo := data.NewPermissionRepo(bctx, ec, data.NewPermissionApiRepo(bctx, ec), data.NewPermissionMenuRepo(bctx, ec), data.NewRolePermissionRepo(bctx, ec))
	roleRepo := data.NewRoleRepo(bctx, ec, data.NewRolePermissionRepo(bctx, ec), permRepo, data.NewRoleMetadataRepo(bctx, ec), data.NewUserRoleRepo(bctx, ec))
	tenantRepo := data.NewTenantRepo(bctx, ec)
	posRepo := data.NewPositionRepo(bctx, ec)
	orgRepo := data.NewOrgUnitRepo(bctx, ec)
	memberRepo := data.NewMembershipRepo(bctx, ec, data.NewMembershipRoleRepo(bctx, ec), data.NewMembershipPositionRepo(bctx, ec), data.NewMembershipOrgUnitRepo(bctx, ec))
	userRepo := data.NewUserRepo(bctx, ec, data.NewUserRoleRepo(bctx, ec), data.NewUserOrgUnitRepo(bctx, ec), data.NewUserPositionRepo(bctx, ec), memberRepo)
	ucRepo := data.NewUserCredentialRepo(bctx, ec, data.NewPasswordCrypto())

	svc := NewUserService(bctx, userRepo, roleRepo, ucRepo, posRepo, orgRepo, tenantRepo, memberRepo, nil, nil, cc, sender)
	require.NotNil(t, svc)

	pCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 0, 0, "sys", identityV1.DataScope_ALL))
	_, err = tenantRepo.Create(pCtx, &identityV1.Tenant{Id: trans.Ptr(int64(1)), Name: trans.Ptr("T1"), Code: trans.Ptr("t1"), Status: trans.Ptr(identityV1.Tenant_ON)})
	require.NoError(t, err)

	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))
	require.NoError(t, roleRepo.Create(tCtx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{Id: trans.Ptr(int64(10)), Name: trans.Ptr("R10"), Code: trans.Ptr("r10"), Status: trans.Ptr(permissionV1.Role_ON)},
	}))
	require.NoError(t, posRepo.Create(tCtx, &identityV1.CreatePositionRequest{
		Data: &identityV1.Position{Id: trans.Ptr(int64(20)), Name: trans.Ptr("P20"), Code: trans.Ptr("p20")},
	}))
	require.NoError(t, orgRepo.Create(tCtx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{Id: trans.Ptr(int64(30)), Name: trans.Ptr("O30")},
	}))

	u, err := userRepo.Create(tCtx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{
			Username:    trans.Ptr("reluser"),
			Nickname:    trans.Ptr("Rel User"),
			TenantId:    trans.Ptr(int64(1)),
			RoleIds:     []int64{10},
			PositionIds: []int64{20},
			OrgUnitIds:  []int64{30},
			Status:      trans.Ptr(identityV1.User_NORMAL),
		},
	})
	require.NoError(t, err)
	uCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(u.GetId(), 1, 0, "t1", identityV1.DataScope_ALL))

	// List enriches tenant, role, position, orgUnit!
	list, err := svc.List(uCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	assert.NotEmpty(t, list.GetItems())

	// VerifyContact phone & email
	_, err = svc.VerifyContact(uCtx, &identityV1.VerifyContactRequest{})
	assert.Error(t, err)
	_, err = svc.VerifyContact(uCtx, &identityV1.VerifyContactRequest{
		Contact: &identityV1.VerifyContactRequest_Phone{Phone: &identityV1.PhoneVerification{Phone: ""}},
	})
	assert.Error(t, err)
	_, err = svc.VerifyContact(uCtx, &identityV1.VerifyContactRequest{
		Contact: &identityV1.VerifyContactRequest_Phone{Phone: &identityV1.PhoneVerification{Phone: "13800138000"}},
	})
	require.NoError(t, err)
	assert.Equal(t, "13800138000", sender.lastDest)
	assert.Len(t, sender.lastCode, 6)

	// BindContact invalid & valid code (phone)
	_, err = svc.BindContact(uCtx, &identityV1.BindContactRequest{
		Contact: &identityV1.BindContactRequest_Phone{Phone: &identityV1.BindPhoneRequest{Phone: "13800138000", Code: "000000"}},
	})
	assert.Error(t, err)
	_, err = svc.VerifyContact(uCtx, &identityV1.VerifyContactRequest{
		Contact: &identityV1.VerifyContactRequest_Phone{Phone: &identityV1.PhoneVerification{Phone: "13800138000"}},
	})
	require.NoError(t, err)
	_, err = svc.BindContact(uCtx, &identityV1.BindContactRequest{
		Contact: &identityV1.BindContactRequest_Phone{Phone: &identityV1.BindPhoneRequest{Phone: "13800138000", Code: sender.lastCode}},
	})
	require.NoError(t, err)

	// VerifyContact & BindContact (email)
	_, err = svc.VerifyContact(uCtx, &identityV1.VerifyContactRequest{
		Contact: &identityV1.VerifyContactRequest_Email{Email: &identityV1.EmailVerification{Email: "u@example.com"}},
	})
	require.NoError(t, err)
	_, err = svc.BindContact(uCtx, &identityV1.BindContactRequest{
		Contact: &identityV1.BindContactRequest_Email{Email: &identityV1.BindEmailRequest{Email: "u@example.com", VerificationCode: trans.Ptr(sender.lastCode)}},
	})
	require.NoError(t, err)

	// UploadAvatar / fetchAvatarBytes guards
	_, err = svc.fetchAvatarBytes(uCtx, &identityV1.UploadAvatarRequest{
		Source: &identityV1.UploadAvatarRequest_ImageUrl{ImageUrl: "http://127.0.0.1:9999/secret.png"},
	})
	assert.Error(t, err)
	_, err = svc.fetchAvatarBytes(uCtx, &identityV1.UploadAvatarRequest{})
	assert.Error(t, err)
}
