package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"

	dictV1 "go-wind-erp/api/gen/go/dict/service/v1"
	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestCoreRepos_Batch29_DictTypeAndEntryFull(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))

	// Seed sys_dict_types via raw SQL to bypass DictType.entries required edge bug in Ent schema.
	_, err := ec.DB().ExecContext(tCtx,
		`INSERT INTO sys_dict_types (id, tenant_id, type_code, type_name, sort_order, is_enabled, created_at) VALUES (501, 1, 'color', '颜色', 1, 1, datetime('now'))`)
	require.NoError(t, err)
	_, err = ec.DB().ExecContext(tCtx,
		`INSERT INTO sys_dict_types (id, tenant_id, type_code, type_name, sort_order, is_enabled, created_at) VALUES (502, 1, 'size', '尺码', 2, 1, datetime('now'))`)
	require.NoError(t, err)

	i18nRepo := NewDictEntryI18nRepo(bctx, ec)
	entryRepo := NewDictEntryRepo(bctx, ec, i18nRepo)
	typeRepo := NewDictTypeRepo(bctx, ec, entryRepo)

	// DictTypeRepo full read/update paths
	dt, err := typeRepo.Get(tCtx, &dictV1.GetDictTypeRequest{QueryBy: &dictV1.GetDictTypeRequest_Id{Id: 501}})
	require.NoError(t, err)
	assert.Equal(t, "color", dt.GetTypeCode())

	dtByCode, err := typeRepo.Get(tCtx, &dictV1.GetDictTypeRequest{QueryBy: &dictV1.GetDictTypeRequest_Code{Code: "color"}})
	require.NoError(t, err)
	assert.Equal(t, int64(501), dtByCode.GetId())

	require.NoError(t, typeRepo.Update(tCtx, &dictV1.UpdateDictTypeRequest{
		Id:   501,
		Data: &dictV1.DictType{TypeName: trans.Ptr("颜色-更新")},
	}))

	// DictEntry.i18ns is also marked required in Ent schema; seed entries via raw SQL to test all read/update/delete paths.
	_, err = ec.DB().ExecContext(tCtx,
		`INSERT INTO sys_dict_entries (id, tenant_id, type_id, entry_value, numeric_value, is_enabled, sort_order, created_at) VALUES (601, 1, 501, 'red', 1, 1, 1, datetime('now'))`)
	require.NoError(t, err)
	_, err = ec.DB().ExecContext(tCtx,
		`INSERT INTO sys_dict_entries (id, tenant_id, type_id, entry_value, numeric_value, is_enabled, sort_order, created_at) VALUES (602, 1, 501, 'blue', 2, 1, 2, datetime('now'))`)
	require.NoError(t, err)
	_, err = ec.DB().ExecContext(tCtx,
		`INSERT INTO sys_dict_entry_i18n (id, tenant_id, entry_id, language_code, entry_label, created_at) VALUES (701, 1, 601, 'zh-CN', '红色', datetime('now'))`)
	require.NoError(t, err)
	_, err = ec.DB().ExecContext(tCtx,
		`INSERT INTO sys_dict_entry_i18n (id, tenant_id, entry_id, language_code, entry_label, created_at) VALUES (702, 1, 601, 'en-US', 'Red', datetime('now'))`)
	require.NoError(t, err)

	// DictEntry.i18ns is now optional after schema fix; Create succeeds without child i18n rows.
	require.NoError(t, entryRepo.Create(tCtx, &dictV1.CreateDictEntryRequest{
		Data: &dictV1.DictEntry{
			Id:         trans.Ptr(int64(603)),
			TenantId:   trans.Ptr(int64(1)),
			TypeId:     trans.Ptr(int64(501)),
			EntryValue: trans.Ptr("green"),
		},
	}))

	cnt, err := entryRepo.Count(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Equal(t, 3, cnt)

	list, err := entryRepo.List(tCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	assert.Len(t, list.GetItems(), 3)

	byType, err := entryRepo.ListByTypeCode(tCtx, &dictV1.ListDictEntryByTypeCodeRequest{TypeCode: "color"})
	require.NoError(t, err)
	assert.Len(t, byType.GetItems(), 3)

	got, err := entryRepo.Get(tCtx, &dictV1.GetDictEntryRequest{QueryBy: &dictV1.GetDictEntryRequest_Id{Id: 601}})
	require.NoError(t, err)
	assert.Equal(t, "red", got.GetEntryValue())
	assert.Len(t, got.GetI18N(), 2)

	gotByVal, err := entryRepo.Get(tCtx, &dictV1.GetDictEntryRequest{QueryBy: &dictV1.GetDictEntryRequest_Value{Value: "red"}})
	require.NoError(t, err)
	assert.Equal(t, int64(601), gotByVal.GetId())

	ok, err := entryRepo.IsExist(tCtx, 601)
	require.NoError(t, err)
	assert.True(t, ok)

	require.NoError(t, entryRepo.Update(tCtx, &dictV1.UpdateDictEntryRequest{
		Id:   601,
		Data: &dictV1.DictEntry{NumericValue: trans.Ptr(int32(2))},
	}))

	require.NoError(t, entryRepo.Delete(tCtx, 601))
	require.NoError(t, entryRepo.BatchDelete(tCtx, []int64{602}))

	// Cascade delete DictType
	require.NoError(t, typeRepo.Delete(tCtx, 501))
	require.NoError(t, typeRepo.BatchDelete(tCtx, []int64{502}))
}
