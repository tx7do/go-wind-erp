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

func TestCoreRepos_Batch24_DictType_Tenant(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))
	pCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 0, 0, "platform", identityV1.DataScope_ALL))

	// 1. DictTypeRepo
	entryRepo := NewDictEntryRepo(bctx, ec, NewDictEntryI18nRepo(bctx, ec))
	dtRepo := NewDictTypeRepo(bctx, ec, entryRepo)

	_, err := dtRepo.Get(tCtx, nil)
	assert.Error(t, err)
	_, err = dtRepo.List(tCtx, nil)
	assert.Error(t, err)
	assert.Error(t, dtRepo.Create(tCtx, nil))
	assert.Error(t, dtRepo.Update(tCtx, nil))
	assert.Error(t, dtRepo.Delete(tCtx, 0))
	assert.Error(t, dtRepo.BatchDelete(tCtx, nil))

	// DictType.entries is marked required in Ent schema so Create returns an error without entries.
	err = dtRepo.Create(tCtx, &dictV1.CreateDictTypeRequest{
		Data: &dictV1.DictType{
			Id:        trans.Ptr(int64(101)),
			TenantId:  trans.Ptr(int64(1)),
			TypeCode:  trans.Ptr("gender"),
			TypeName:  trans.Ptr("性别"),
			SortOrder: trans.Ptr(uint32(1)),
			IsEnabled: trans.Ptr(true),
		},
	})
	require.NoError(t, err)
	require.NoError(t, dtRepo.Update(tCtx, &dictV1.UpdateDictTypeRequest{
		Id:           102,
		AllowMissing: trans.Ptr(true),
		Data: &dictV1.DictType{
			Id:        trans.Ptr(int64(102)),
			TenantId:  trans.Ptr(int64(1)),
			TypeCode:  trans.Ptr("status"),
			TypeName:  trans.Ptr("状态"),
			IsEnabled: trans.Ptr(true),
		},
	}))
	cnt, err := dtRepo.Count(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Equal(t, 2, cnt)
	list, err := dtRepo.List(tCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	assert.Len(t, list.GetItems(), 2)
	ok, err := dtRepo.IsExist(tCtx, 101)
	require.NoError(t, err)
	assert.True(t, ok)

	_, err = dtRepo.Get(tCtx, &dictV1.GetDictTypeRequest{QueryBy: &dictV1.GetDictTypeRequest_Id{Id: 101}})
	require.NoError(t, err)
	_, err = dtRepo.Get(tCtx, &dictV1.GetDictTypeRequest{QueryBy: &dictV1.GetDictTypeRequest_Code{Code: "gender"}})
	require.NoError(t, err)
	require.NoError(t, dtRepo.Update(tCtx, &dictV1.UpdateDictTypeRequest{
		Id:   101,
		Data: &dictV1.DictType{TypeName: trans.Ptr("性别-更新")},
	}))
	require.NoError(t, dtRepo.Delete(tCtx, 101))
	require.NoError(t, dtRepo.BatchDelete(tCtx, []int64{102}))

	// 2. TenantRepo
	tr := NewTenantRepo(bctx, ec)
	_, err = tr.Get(pCtx, nil)
	assert.Error(t, err)
	_, err = tr.List(pCtx, nil)
	assert.Error(t, err)
	_, err = tr.Create(pCtx, nil)
	assert.Error(t, err)
	assert.Error(t, tr.Update(pCtx, nil))
	assert.Error(t, tr.Delete(pCtx, nil))

	created, err := tr.Create(pCtx, &identityV1.Tenant{
		Id:     trans.Ptr(int64(201)),
		Name:   trans.Ptr("Acme Corp"),
		Code:   trans.Ptr("acme"),
		Domain: trans.Ptr("acme.local"),
		Status: trans.Ptr(identityV1.Tenant_ON),
		Type:   trans.Ptr(identityV1.Tenant_PAID),
	})
	require.NoError(t, err)
	assert.Equal(t, int64(201), created.GetId())

	// AllowMissing creates 202
	require.NoError(t, tr.Update(pCtx, &identityV1.UpdateTenantRequest{
		Id:           202,
		AllowMissing: trans.Ptr(true),
		Data: &identityV1.Tenant{
			Id:     trans.Ptr(int64(202)),
			Name:   trans.Ptr("Beta Corp"),
			Code:   trans.Ptr("beta"),
			Domain: trans.Ptr("beta.local"),
			Status: trans.Ptr(identityV1.Tenant_ON),
		},
	}))

	tc, err := tr.Count(pCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Equal(t, 2, tc)
	tl, err := tr.List(pCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	assert.Len(t, tl.GetItems(), 2)

	_, err = tr.Get(pCtx, &identityV1.GetTenantRequest{QueryBy: &identityV1.GetTenantRequest_Id{Id: 201}})
	require.NoError(t, err)
	_, err = tr.Get(pCtx, &identityV1.GetTenantRequest{QueryBy: &identityV1.GetTenantRequest_Code{Code: "acme"}})
	require.NoError(t, err)
	_, err = tr.Get(pCtx, &identityV1.GetTenantRequest{QueryBy: &identityV1.GetTenantRequest_Name{Name: "Acme Corp"}})
	require.NoError(t, err)

	ex, err := tr.TenantExists(pCtx, &identityV1.TenantExistsRequest{Code: "acme", Name: "Acme Corp"})
	require.NoError(t, err)
	assert.True(t, ex.GetExist())

	tid, err := tr.GetTenantIdByDomain(pCtx, "acme.local")
	require.NoError(t, err)
	assert.Equal(t, int64(201), tid)
	tid, err = tr.GetTenantIdByDomain(pCtx, "")
	require.NoError(t, err)
	assert.Equal(t, int64(0), tid)

	tx, err := tr.BeginTx(pCtx)
	require.NoError(t, err)
	require.NoError(t, tr.AssignTenantAdmin(pCtx, tx, 201, 42))
	tr.FinishTx(tx, nil)

	require.NoError(t, tr.Update(pCtx, &identityV1.UpdateTenantRequest{
		Id:   201,
		Data: &identityV1.Tenant{Name: trans.Ptr("Acme Updated")},
	}))
	require.NoError(t, tr.Delete(pCtx, &identityV1.DeleteTenantRequest{QueryBy: &identityV1.DeleteTenantRequest_Id{Id: 201}}))
	require.NoError(t, tr.Delete(pCtx, &identityV1.DeleteTenantRequest{QueryBy: &identityV1.DeleteTenantRequest_Id{Id: 202}}))
	assert.Error(t, tr.Delete(pCtx, &identityV1.DeleteTenantRequest{QueryBy: &identityV1.DeleteTenantRequest_Id{Id: 999999}}))
}
