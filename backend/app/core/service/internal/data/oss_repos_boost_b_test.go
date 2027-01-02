package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
	appViewer "go-wind-erp/pkg/entgo/viewer"
	"go-wind-erp/pkg/middleware/auth"
)

func TestOSS_PermissionAndUserCredential_Boost(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	sysCtx := viewer.WithSystemContext(ctx)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))

	// ── PermissionRepo helpers & truncate ──
	permRepo := NewPermissionRepo(
		bctx, ec,
		NewPermissionApiRepo(bctx, ec),
		NewPermissionMenuRepo(bctx, ec),
		NewRolePermissionRepo(bctx, ec),
	)

	assert.True(t, hasPath("name", &fieldmaskpb.FieldMask{Paths: []string{"name", "code"}}))
	assert.False(t, hasPath("desc", &fieldmaskpb.FieldMask{Paths: []string{"name"}}))

	expr := &paginationV1.FilterExpr{
		Type: paginationV1.ExprType_AND,
		Conditions: []*paginationV1.FilterCondition{
			{Field: "code"},
			{Field: "name"},
		},
	}
	clearFilterExprByFieldNames(expr, "code")
	assert.Len(t, expr.Conditions, 1)

	require.NoError(t, permRepo.Create(sysCtx, &permissionV1.CreatePermissionRequest{
		Data: &permissionV1.Permission{
			Name: trans.Ptr("Read Orders"),
			Code: trans.Ptr("order:read"),
		},
	}))
	_, err := permRepo.ListPermissionResources(sysCtx, &permissionV1.ListPermissionResourcesRequest{})
	assert.Error(t, err)

	require.NoError(t, permRepo.TruncateBizPermissions(sysCtx))
	require.NoError(t, permRepo.Truncate(sysCtx))

	// ── UserCredentialRepo ──
	hasher := newTestPasswordCrypto()
	credRepo := NewUserCredentialRepo(bctx, ec, hasher)

	// Create password credential
	require.NoError(t, credRepo.Create(tCtx, &authenticationV1.CreateUserCredentialRequest{
		Data: &authenticationV1.UserCredential{
			UserId:         trans.Ptr(int64(42)),
			TenantId:       trans.Ptr(int64(1)),
			IdentityType:   authenticationV1.UserCredential_USERNAME.Enum(),
			Identifier:     trans.Ptr("alice"),
			CredentialType: authenticationV1.UserCredential_PASSWORD_HASH.Enum(),
			Credential:     trans.Ptr("OldPass!123"),
			IsPrimary:      trans.Ptr(true),
			Status:         authenticationV1.UserCredential_ENABLED.Enum(),
		},
	}))

	list, err := credRepo.List(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	require.Len(t, list.Items, 1)
	credID := list.Items[0].GetId()

	ok, err := credRepo.IsExist(tCtx, credID)
	require.NoError(t, err)
	assert.True(t, ok)

	// FindUserCredential: valid, wrong password, missing user
	uid, err := credRepo.FindUserCredential(tCtx, 1, authenticationV1.UserCredential_USERNAME, "alice", "OldPass!123", false)
	require.NoError(t, err)
	assert.Equal(t, int64(42), uid)

	_, err = credRepo.FindUserCredential(tCtx, 1, authenticationV1.UserCredential_USERNAME, "alice", "wrong", false)
	assert.Error(t, err)

	_, err = credRepo.FindUserCredential(tCtx, 1, authenticationV1.UserCredential_USERNAME, "ghost", "pass", false)
	assert.Error(t, err)

	// Update credential
	require.NoError(t, credRepo.Update(tCtx, &authenticationV1.UpdateUserCredentialRequest{
		Id:         credID,
		Data:       &authenticationV1.UserCredential{Status: authenticationV1.UserCredential_ENABLED.Enum()},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"status"}},
	}))

	// ChangeCredential
	authCtx := auth.NewContext(tCtx, &authenticationV1.UserTokenPayload{UserId: 42, TenantId: trans.Ptr(int64(1))})
	require.NoError(t, credRepo.ChangeCredential(authCtx, &authenticationV1.ChangeCredentialRequest{
		IdentityType:  authenticationV1.UserCredential_USERNAME,
		Identifier:    "alice",
		OldCredential: "OldPass!123",
		NewCredential: "NewPass!456",
	}))

	// ResetCredential
	require.NoError(t, credRepo.ResetCredential(tCtx, &authenticationV1.ResetCredentialRequest{
		IdentityType:  authenticationV1.UserCredential_USERNAME,
		Identifier:    "alice",
		NewCredential: "ResetPass!789",
	}))

	// DeleteByIdentifier, DeleteByUserId, Delete (already deleted -> not found)
	require.NoError(t, credRepo.DeleteByIdentifier(tCtx, authenticationV1.UserCredential_USERNAME, "alice"))
	assert.Error(t, credRepo.DeleteByUserId(tCtx, 42))
	assert.Error(t, credRepo.Delete(tCtx, credID))
}

type testNoopCrypto struct{}

func newTestPasswordCrypto() testNoopCrypto { return testNoopCrypto{} }
func (testNoopCrypto) Encrypt(plain string) (string, error) { return "ENC:" + plain, nil }
func (testNoopCrypto) Decrypt(cipher string) (string, error) {
	if len(cipher) > 4 && cipher[:4] == "ENC:" {
		return cipher[4:], nil
	}
	return cipher, nil
}
func (testNoopCrypto) Verify(plain, target string) (bool, error) {
	return "ENC:"+plain == target || plain == target, nil
}
