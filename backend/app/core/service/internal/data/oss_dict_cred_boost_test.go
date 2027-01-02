package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
	dictV1 "go-wind-erp/api/gen/go/dict/service/v1"
	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestOSS_DictEntryAndCredential_Boost(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))

	// ── DictEntryRepo extra paths ──
	i18nRepo := NewDictEntryI18nRepo(bctx, ec)
	entryRepo := NewDictEntryRepo(bctx, ec, i18nRepo)
	typeRepo := NewDictTypeRepo(bctx, ec, entryRepo)

	require.NoError(t, typeRepo.Create(tCtx, &dictV1.CreateDictTypeRequest{
		Data: &dictV1.DictType{
			TypeCode:  trans.Ptr("ORD_STATUS"),
			IsEnabled: trans.Ptr(true),
		},
	}))
	dt, err := ec.Client().DictType.Query().First(tCtx)
	require.NoError(t, err)

	// Update with AllowMissing inserts
	require.NoError(t, entryRepo.Update(tCtx, &dictV1.UpdateDictEntryRequest{
		Id:           777,
		AllowMissing: trans.Ptr(true),
		Data: &dictV1.DictEntry{
			Id:         trans.Ptr(int64(777)),
			TenantId:   trans.Ptr(int64(1)),
			TypeId:     trans.Ptr(dt.ID),
			EntryValue: trans.Ptr("DRAFT"),
			IsEnabled:  trans.Ptr(true),
			SortOrder:  trans.Ptr(uint32(1)),
			I18N: map[string]*dictV1.DictEntryI18N{
				"en-US": {EntryLabel: "Draft"},
			},
		},
	}))

	// Update with i18n mask
	require.NoError(t, entryRepo.Update(tCtx, &dictV1.UpdateDictEntryRequest{
		Id: 777,
		Data: &dictV1.DictEntry{
			TenantId:   trans.Ptr(int64(1)),
			EntryValue: trans.Ptr("DRAFT2"),
			I18N: map[string]*dictV1.DictEntryI18N{
				"en-US": {EntryLabel: "Draft 2"},
			},
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"entryValue", "i18n"}},
	}))

	// ListByTypeCode with locale
	resp, err := entryRepo.ListByTypeCode(tCtx, &dictV1.ListDictEntryByTypeCodeRequest{
		TypeCode: "ORD_STATUS",
		Local:    trans.Ptr("en-US"),
	})
	require.NoError(t, err)
	assert.Len(t, resp.Items, 1)

	// Guards
	assert.Error(t, entryRepo.BatchDelete(tCtx, nil))
	assert.Error(t, entryRepo.CleanByTypeID(tCtx, nil, 0))
	_, err = entryRepo.ListByTypeCode(tCtx, nil)
	assert.Error(t, err)

	// CleanByTypeID inside tx
	tx, err := ec.Client().Tx(tCtx)
	require.NoError(t, err)
	require.NoError(t, entryRepo.CleanByTypeID(tCtx, tx, dt.ID))
	require.NoError(t, tx.Commit())

	// BatchDelete on non-existent id succeeds in SQLite (delete 0 rows)
	require.NoError(t, entryRepo.BatchDelete(tCtx, []int64{999999}))

	// ── UserCredentialRepo extra paths ──
	credRepo := NewUserCredentialRepo(bctx, ec, newTestPasswordCrypto())

	// FindUserCredential bad base64 / bad decrypt / not found
	_, err = credRepo.FindUserCredential(tCtx, 1, authenticationV1.UserCredential_USERNAME, "ghost", "!!!", true)
	assert.Error(t, err)
	_, err = credRepo.FindUserCredential(tCtx, 1, authenticationV1.UserCredential_USERNAME, "ghost", "YWJjZA==", true)
	assert.Error(t, err)
	_, err = credRepo.FindUserCredential(tCtx, 1, authenticationV1.UserCredential_USERNAME, "ghost", "pw", false)
	assert.Error(t, err)

	// Create password credential
	require.NoError(t, credRepo.Create(tCtx, &authenticationV1.CreateUserCredentialRequest{
		Data: &authenticationV1.UserCredential{
			UserId:         trans.Ptr(int64(42)),
			TenantId:       trans.Ptr(int64(1)),
			IdentityType:   trans.Ptr(authenticationV1.UserCredential_USERNAME),
			Identifier:     trans.Ptr("bob"),
			CredentialType: trans.Ptr(authenticationV1.UserCredential_PASSWORD_HASH),
			Credential:     trans.Ptr("OldPass123!"),
			Status:         trans.Ptr(authenticationV1.UserCredential_ENABLED),
		},
	}))

	// Wrong password
	_, err = credRepo.FindUserCredential(tCtx, 1, authenticationV1.UserCredential_USERNAME, "bob", "Wrong!", false)
	assert.Error(t, err)

	// ChangeCredential guards & success
	assert.Error(t, credRepo.ChangeCredential(tCtx, &authenticationV1.ChangeCredentialRequest{
		IdentityType:  authenticationV1.UserCredential_USERNAME,
		Identifier:    "bob",
		OldCredential: "!!!",
		NeedDecrypt:   true,
	}))
	assert.Error(t, credRepo.ChangeCredential(tCtx, &authenticationV1.ChangeCredentialRequest{
		IdentityType:  authenticationV1.UserCredential_USERNAME,
		Identifier:    "bob",
		OldCredential: "Wrong!",
		NewCredential: "NewPass123!",
	}))
	assert.Error(t, credRepo.ChangeCredential(tCtx, &authenticationV1.ChangeCredentialRequest{
		IdentityType:  authenticationV1.UserCredential_USERNAME,
		Identifier:    "missing_user",
		OldCredential: "OldPass123!",
		NewCredential: "NewPass123!",
	}))
	require.NoError(t, credRepo.ChangeCredential(tCtx, &authenticationV1.ChangeCredentialRequest{
		IdentityType:  authenticationV1.UserCredential_USERNAME,
		Identifier:    "bob",
		OldCredential: "OldPass123!",
		NewCredential: "NewPass123!",
	}))

	// ResetCredential guards
	assert.Error(t, credRepo.ResetCredential(tCtx, &authenticationV1.ResetCredentialRequest{
		IdentityType:  authenticationV1.UserCredential_USERNAME,
		Identifier:    "bob",
		NewCredential: "!!!",
		NeedDecrypt:   true,
	}))
	require.NoError(t, credRepo.ResetCredential(tCtx, &authenticationV1.ResetCredentialRequest{
		IdentityType:  authenticationV1.UserCredential_USERNAME,
		Identifier:    "bob",
		NewCredential: "ResetPass123!",
	}))
}
