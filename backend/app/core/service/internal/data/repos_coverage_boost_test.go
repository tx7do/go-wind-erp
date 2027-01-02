package data

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	billingV1 "go-wind-erp/api/gen/go/billing/service/v1"
	dictV1 "go-wind-erp/api/gen/go/dict/service/v1"
	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	internalMessageV1 "go-wind-erp/api/gen/go/internal_message/service/v1"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestDictEntryI18nRepo_FullFlow(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))
	repo := NewDictEntryI18nRepo(bctx, ec)

	entry, err := ec.Client().DictEntry.Create().
		SetTenantID(1).SetEntryValue("OPEN").Save(tCtx)
	require.NoError(t, err)

	// ReplaceByEntryID (populated)
	tx, err := ec.Client().Tx(tCtx)
	require.NoError(t, err)
	require.NoError(t, repo.ReplaceByEntryID(tCtx, tx, 1, 1, entry.ID, map[string]*dictV1.DictEntryI18N{
		"en-US": {EntryLabel: "Opened", Description: trans.Ptr("Updated")},
		"zh-CN": {EntryLabel: "打开", Description: trans.Ptr("中文")},
	}))
	require.NoError(t, tx.Commit())

	byEntry, err := repo.ListByEntryID(tCtx, entry.ID)
	require.NoError(t, err)
	require.Len(t, byEntry, 2)
	assert.Equal(t, "Opened", byEntry["en-US"].GetEntryLabel())

	one, err := repo.GetByEntryIDAndLangCode(tCtx, entry.ID, "en-US")
	require.NoError(t, err)
	assert.Equal(t, "Opened", one.GetEntryLabel())

	// ReplaceByEntryID (empty clears all)
	tx2, err := ec.Client().Tx(tCtx)
	require.NoError(t, err)
	require.NoError(t, repo.ReplaceByEntryID(tCtx, tx2, 1, 1, entry.ID, nil))
	require.NoError(t, tx2.Commit())

	// Re-insert via ReplaceByEntryID then CleanByEntryIDs & Truncate
	tx3, err := ec.Client().Tx(tCtx)
	require.NoError(t, err)
	require.NoError(t, repo.ReplaceByEntryID(tCtx, tx3, 1, 1, entry.ID, map[string]*dictV1.DictEntryI18N{
		"en-US": {EntryLabel: "Open"},
	}))
	require.NoError(t, tx3.Commit())
	require.NoError(t, repo.CleanByEntryIDs(tCtx, []int64{entry.ID}))

	tx4, err := ec.Client().Tx(tCtx)
	require.NoError(t, err)
	require.NoError(t, repo.ReplaceByEntryID(tCtx, tx4, 1, 1, entry.ID, map[string]*dictV1.DictEntryI18N{
		"en-US": {EntryLabel: "Open"},
	}))
	require.NoError(t, tx4.Commit())
	require.NoError(t, repo.Truncate(tCtx))

	byEntry, err = repo.ListByEntryID(tCtx, entry.ID)
	require.NoError(t, err)
	assert.Empty(t, byEntry)
}

func TestBillingRepos_FullFlow(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))
	planRepo := NewPlanRepo(bctx, ec)
	subRepo := NewSubscriptionRepo(bctx, ec)

	// Plan guards
	assert.Error(t, planRepo.Create(tCtx, nil))
	assert.Error(t, planRepo.Update(tCtx, nil))
	assert.Error(t, planRepo.Delete(tCtx, nil))
	p, err := planRepo.GetByCode(tCtx, "")
	require.NoError(t, err)
	assert.Nil(t, p)

	require.NoError(t, planRepo.Create(tCtx, &billingV1.CreatePlanRequest{
		Data: &billingV1.Plan{
			Code:             trans.Ptr("PRO"),
			Name:             trans.Ptr("Pro"),
			Description:      trans.Ptr("Pro plan"),
			PriceCents:       trans.Ptr(int64(9900)),
			MaxUsers:         trans.Ptr(int64(50)),
			MaxOrdersMonthly: trans.Ptr(int64(1000)),
			SortOrder:        trans.Ptr(uint32(1)),
		},
	}))

	list, err := planRepo.List(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	require.Len(t, list.Items, 1)
	planID := list.Items[0].GetId()

	got, err := planRepo.GetByCode(tCtx, "PRO")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "Pro", got.GetName())

	missing, err := planRepo.GetByCode(tCtx, "NOPE")
	require.NoError(t, err)
	assert.Nil(t, missing)

	// Update with mask & without mask
	require.NoError(t, planRepo.Update(tCtx, &billingV1.UpdatePlanRequest{
		Data: &billingV1.Plan{
			Id:               trans.Ptr(planID),
			Name:             trans.Ptr("Pro Plus"),
			Description:      trans.Ptr("Updated"),
			PriceCents:       trans.Ptr(int64(12900)),
			MaxUsers:         trans.Ptr(int64(100)),
			MaxOrdersMonthly: trans.Ptr(int64(2000)),
			SortOrder:        trans.Ptr(uint32(2)),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name", "description", "priceCents", "maxUsers", "maxOrdersMonthly", "sortOrder"}},
	}))
	require.NoError(t, planRepo.Update(tCtx, &billingV1.UpdatePlanRequest{
		Data: &billingV1.Plan{Id: trans.Ptr(planID), Name: trans.Ptr("Pro Final")},
	}))

	require.NoError(t, planRepo.Delete(tCtx, &billingV1.DeletePlanRequest{
		QueryBy: &billingV1.DeletePlanRequest_Id{Id: planID},
	}))

	// Subscription guards & UpsertByTenant (insert + update)
	s, err := subRepo.GetByTenant(tCtx, 0)
	require.NoError(t, err)
	assert.Nil(t, s)
	s, err = subRepo.GetByTenant(tCtx, 1)
	require.NoError(t, err)
	assert.Nil(t, s)
	assert.Error(t, subRepo.UpsertByTenant(tCtx, 0, nil))

	now := time.Now().UTC().Truncate(time.Second)
	status := billingV1.Subscription_ACTIVE
	require.NoError(t, subRepo.UpsertByTenant(tCtx, 1, &billingV1.Subscription{
		PlanCode:    trans.Ptr("FREE"),
		Status:      &status,
		PeriodStart: timestamppb.New(now),
		PeriodEnd:   timestamppb.New(now.AddDate(0, 1, 0)),
	}))
	require.NoError(t, subRepo.UpsertByTenant(tCtx, 1, &billingV1.Subscription{
		PlanCode:    trans.Ptr("PRO"),
		Status:      &status,
		PeriodStart: timestamppb.New(now),
		PeriodEnd:   timestamppb.New(now.AddDate(0, 1, 0)),
	}))

	s, err = subRepo.GetByTenant(tCtx, 1)
	require.NoError(t, err)
	require.NotNil(t, s)
	assert.Equal(t, "PRO", s.GetPlanCode())
}

func TestInternalMessageAndCategoryRepos_FullFlow(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))

	catRepo := NewInternalMessageCategoryRepo(bctx, ec)
	recRepo := NewInternalMessageRecipientRepo(bctx, ec)
	msgRepo := NewInternalMessageRepo(bctx, ec, recRepo)

	// Category guards
	_, err := catRepo.List(tCtx, nil)
	assert.Error(t, err)
	_, err = catRepo.Get(tCtx, nil)
	assert.Error(t, err)
	assert.Error(t, catRepo.Create(tCtx, nil))
	assert.Error(t, catRepo.Update(tCtx, nil))
	assert.Error(t, catRepo.Delete(tCtx, nil))
	emptyCats, err := catRepo.ListCategoriesByIds(tCtx, nil)
	require.NoError(t, err)
	assert.Empty(t, emptyCats)

	// Update with AllowMissing inserts
	require.NoError(t, catRepo.Update(tCtx, &internalMessageV1.UpdateInternalMessageCategoryRequest{
		Id:           100,
		AllowMissing: trans.Ptr(true),
		Data: &internalMessageV1.InternalMessageCategory{
			Id:       trans.Ptr(int64(100)),
			TenantId: trans.Ptr(int64(1)),
			Name:     trans.Ptr("System"),
			Code:     trans.Ptr("SYS"),
		},
	}))

	cnt, err := catRepo.count(tCtx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, cnt)
	cnt, err = catRepo.Count(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Equal(t, 1, cnt)

	ok, err := catRepo.IsExist(tCtx, 100)
	require.NoError(t, err)
	assert.True(t, ok)

	catList, err := catRepo.ListCategoriesByIds(tCtx, []int64{100})
	require.NoError(t, err)
	assert.Len(t, catList, 1)

	catDTO, err := catRepo.Get(tCtx, &internalMessageV1.GetInternalMessageCategoryRequest{
		QueryBy: &internalMessageV1.GetInternalMessageCategoryRequest_Id{Id: 100},
	})
	require.NoError(t, err)
	assert.Equal(t, "System", catDTO.GetName())

	require.NoError(t, catRepo.Update(tCtx, &internalMessageV1.UpdateInternalMessageCategoryRequest{
		Id:         100,
		Data:       &internalMessageV1.InternalMessageCategory{Name: trans.Ptr("System Updated")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	}))
	require.NoError(t, catRepo.Delete(tCtx, &internalMessageV1.DeleteInternalMessageCategoryRequest{
		QueryBy: &internalMessageV1.DeleteInternalMessageCategoryRequest_Id{Id: 100},
	}))

	// Message guards
	_, err = msgRepo.List(tCtx, nil)
	assert.Error(t, err)
	_, err = msgRepo.Get(tCtx, nil)
	assert.Error(t, err)
	_, err = msgRepo.Create(tCtx, nil)
	assert.Error(t, err)
	assert.Error(t, msgRepo.Update(tCtx, nil))
	assert.Error(t, msgRepo.Delete(tCtx, 0))

	// Update with AllowMissing inserts
	require.NoError(t, msgRepo.Update(tCtx, &internalMessageV1.UpdateInternalMessageRequest{
		Id:           200,
		AllowMissing: trans.Ptr(true),
		Data: &internalMessageV1.InternalMessage{
			Id:       trans.Ptr(int64(200)),
			TenantId: trans.Ptr(int64(1)),
			Title:    trans.Ptr("Hello"),
			Content:  trans.Ptr("World"),
			SenderId: trans.Ptr(int64(1)),
		},
	}))

	mcnt, err := msgRepo.Count(tCtx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, mcnt)

	mList, err := msgRepo.List(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Len(t, mList.Items, 1)

	mGot, err := msgRepo.Get(tCtx, &internalMessageV1.GetInternalMessageRequest{
		QueryBy: &internalMessageV1.GetInternalMessageRequest_Id{Id: 200},
	})
	require.NoError(t, err)
	assert.Equal(t, "Hello", mGot.GetTitle())

	require.NoError(t, msgRepo.Update(tCtx, &internalMessageV1.UpdateInternalMessageRequest{
		Id:         200,
		Data:       &internalMessageV1.InternalMessage{Title: trans.Ptr("Hello 2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title"}},
	}))
	require.NoError(t, msgRepo.Delete(tCtx, 200))
}
