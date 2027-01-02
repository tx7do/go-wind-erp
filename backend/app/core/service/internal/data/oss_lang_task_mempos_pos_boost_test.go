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
	dictV1 "go-wind-erp/api/gen/go/dict/service/v1"
	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	taskV1 "go-wind-erp/api/gen/go/task/service/v1"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestOSS_LangTaskMemPosPos_Boost(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	sysCtx := viewer.WithSystemContext(ctx)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))

	// ── LanguageRepo ──
	langRepo := NewLanguageRepo(bctx, ec)
	_, err := langRepo.List(tCtx, nil)
	assert.Error(t, err)
	_, err = langRepo.Get(tCtx, nil)
	assert.Error(t, err)
	assert.Error(t, langRepo.Create(tCtx, nil))
	assert.Error(t, langRepo.Update(tCtx, nil))
	assert.Error(t, langRepo.Delete(tCtx, nil))

	has, err := langRepo.HasAny(tCtx)
	require.NoError(t, err)
	assert.False(t, has)

	require.NoError(t, langRepo.Update(tCtx, &dictV1.UpdateLanguageRequest{
		Id:           1,
		AllowMissing: trans.Ptr(true),
		Data: &dictV1.Language{
			Id:           trans.Ptr(int64(1)),
			LanguageCode: trans.Ptr("zh-CN"),
			LanguageName: trans.Ptr("Chinese"),
			NativeName:   trans.Ptr("简体中文"),
			IsEnabled:    trans.Ptr(true),
		},
	}))

	has, err = langRepo.HasAny(tCtx)
	require.NoError(t, err)
	assert.True(t, has)
	cnt, err := langRepo.Count(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Equal(t, 1, cnt)
	_, err = langRepo.List(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	_, err = langRepo.Get(tCtx, &dictV1.GetLanguageRequest{QueryBy: &dictV1.GetLanguageRequest_Code{Code: "zh-CN"}})
	require.NoError(t, err)
	_, err = langRepo.Get(tCtx, &dictV1.GetLanguageRequest{QueryBy: &dictV1.GetLanguageRequest_Id{Id: 1}})
	require.NoError(t, err)
	emptyLangs, err := langRepo.ListLanguageByIds(tCtx, nil)
	require.NoError(t, err)
	assert.Empty(t, emptyLangs)
	langs, err := langRepo.ListLanguageByIds(tCtx, []int64{1})
	require.NoError(t, err)
	assert.Len(t, langs, 1)
	require.NoError(t, langRepo.Update(tCtx, &dictV1.UpdateLanguageRequest{
		Id:         1,
		Data:       &dictV1.Language{LanguageName: trans.Ptr("Chinese CN")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"languageName"}},
	}))
	require.NoError(t, langRepo.Delete(tCtx, &dictV1.DeleteLanguageRequest{QueryBy: &dictV1.DeleteLanguageRequest_Id{Id: 1}}))

	// ── TaskRepo ──
	taskRepo := NewTaskRepo(bctx, ec)
	_, err = taskRepo.List(tCtx, nil)
	assert.Error(t, err)
	_, err = taskRepo.Get(tCtx, nil)
	assert.Error(t, err)
	_, err = taskRepo.Create(tCtx, nil)
	assert.Error(t, err)
	_, err = taskRepo.Update(tCtx, nil)
	assert.Error(t, err)
	assert.Error(t, taskRepo.Delete(tCtx, nil))

	_, err = taskRepo.Update(tCtx, &taskV1.UpdateTaskRequest{
		Id:           2,
		AllowMissing: trans.Ptr(true),
		Data: &taskV1.Task{
			Id:       trans.Ptr(int64(2)),
			TenantId: trans.Ptr(int64(1)),
			Type:     taskV1.Task_PERIODIC.Enum(),
			TypeName: trans.Ptr("demo_job"),
			CronSpec: trans.Ptr("0 * * * *"),
			Enable:   trans.Ptr(true),
		},
	})
	require.NoError(t, err)
	tcnt, err := taskRepo.Count(tCtx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, tcnt)
	_, err = taskRepo.List(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	_, err = taskRepo.Get(tCtx, &taskV1.GetTaskRequest{QueryBy: &taskV1.GetTaskRequest_Id{Id: 2}})
	require.NoError(t, err)
	_, err = taskRepo.Get(tCtx, &taskV1.GetTaskRequest{QueryBy: &taskV1.GetTaskRequest_TypeName{TypeName: "demo_job"}})
	require.NoError(t, err)
	_, err = taskRepo.Get(sysCtx, &taskV1.GetTaskRequest{QueryBy: &taskV1.GetTaskRequest_TypeName{TypeName: "demo_job"}})
	assert.Error(t, err)
	_, err = taskRepo.Update(tCtx, &taskV1.UpdateTaskRequest{
		Id:         2,
		Data:       &taskV1.Task{Remark: trans.Ptr("upd")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"remark"}},
	})
	require.NoError(t, err)
	require.NoError(t, taskRepo.Delete(tCtx, &taskV1.DeleteTaskRequest{QueryBy: &taskV1.DeleteTaskRequest_Id{Id: 2}}))

	// ── MembershipPositionRepo ──
	mpRepo := NewMembershipPositionRepo(bctx, ec)
	tx, err := ec.Client().Tx(tCtx)
	require.NoError(t, err)
	require.NoError(t, mpRepo.CleanRelationsByMembershipID(tCtx, tx, 0))
	require.NoError(t, mpRepo.CleanRelationsByMembershipIDs(tCtx, tx, nil))
	require.NoError(t, mpRepo.CleanRelationsByPositionID(tCtx, tx, 0))
	require.NoError(t, mpRepo.CleanRelationsByPositionIDs(tCtx, tx, nil))
	require.NoError(t, mpRepo.AssignMembershipPositions(tCtx, tx, 0, nil))
	now := time.Now().UTC().Truncate(time.Second)
	st := identityV1.MembershipPosition_ACTIVE
	require.NoError(t, mpRepo.AssignMembershipPositions(tCtx, tx, 10, []*identityV1.MembershipPosition{
		{TenantId: trans.Ptr(int64(1)), MembershipId: trans.Ptr(int64(10)), PositionId: trans.Ptr(int64(100)), Status: &st},
		{TenantId: trans.Ptr(int64(1)), MembershipId: trans.Ptr(int64(10)), PositionId: trans.Ptr(int64(101)), Status: &st, EndAt: timestamppb.New(now.Add(-time.Hour))},
	}))
	require.NoError(t, tx.Commit())

	pids, err := mpRepo.ListPositionIDs(tCtx, 0, false)
	require.NoError(t, err)
	assert.Empty(t, pids)
	pids, err = mpRepo.ListPositionIDs(tCtx, 10, true)
	require.NoError(t, err)
	assert.Equal(t, []int64{100}, pids)
	mids, err := mpRepo.ListMembershipIDs(tCtx, 0, false)
	require.NoError(t, err)
	assert.Empty(t, mids)
	mids, err = mpRepo.ListMembershipIDs(tCtx, 100, true)
	require.NoError(t, err)
	assert.Equal(t, []int64{10}, mids)
	mids, err = mpRepo.ListMembershipIDsByPositionIDs(tCtx, nil, false)
	require.NoError(t, err)
	assert.Nil(t, mids)
	mids, err = mpRepo.ListMembershipIDsByPositionIDs(tCtx, []int64{100, 101}, true)
	require.NoError(t, err)
	assert.Equal(t, []int64{10}, mids)
	require.NoError(t, mpRepo.RemovePositionsFromMembership(tCtx, 0, nil))
	require.NoError(t, mpRepo.RemovePositionsFromMembership(tCtx, 10, []int64{101}))

	tx2, err := ec.Client().Tx(tCtx)
	require.NoError(t, err)
	require.NoError(t, mpRepo.CleanRelationsByMembershipIDs(tCtx, tx2, []int64{10}))
	require.NoError(t, mpRepo.CleanRelationsByPositionID(tCtx, tx2, 100))
	require.NoError(t, mpRepo.CleanRelationsByPositionIDs(tCtx, tx2, []int64{100}))
	require.NoError(t, tx2.Commit())

	// ── PositionRepo ──
	posRepo := NewPositionRepo(bctx, ec)
	_, err = posRepo.List(tCtx, nil)
	assert.Error(t, err)
	_, err = posRepo.Get(tCtx, nil)
	assert.Error(t, err)
	assert.Error(t, posRepo.Create(tCtx, nil))
	assert.Error(t, posRepo.Update(tCtx, nil))
	assert.Error(t, posRepo.Delete(tCtx, nil))

	require.NoError(t, posRepo.Update(tCtx, &identityV1.UpdatePositionRequest{
		Id:           5,
		AllowMissing: trans.Ptr(true),
		Data: &identityV1.Position{
			Id:       trans.Ptr(int64(5)),
			TenantId: trans.Ptr(int64(1)),
			Name:     trans.Ptr("Manager"),
			Code:     trans.Ptr("MGR"),
		},
	}))
	pcnt, err := posRepo.Count(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Equal(t, 1, pcnt)
	_, err = posRepo.List(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	_, err = posRepo.Get(tCtx, &identityV1.GetPositionRequest{QueryBy: &identityV1.GetPositionRequest_Id{Id: 5}})
	require.NoError(t, err)
	_, err = posRepo.Get(tCtx, &identityV1.GetPositionRequest{QueryBy: &identityV1.GetPositionRequest_Name{Name: "Manager"}})
	require.NoError(t, err)
	_, err = posRepo.Get(sysCtx, &identityV1.GetPositionRequest{QueryBy: &identityV1.GetPositionRequest_Name{Name: "Manager"}})
	assert.Error(t, err)
	_, err = posRepo.Get(tCtx, &identityV1.GetPositionRequest{QueryBy: &identityV1.GetPositionRequest_Code{Code: "MGR"}})
	require.NoError(t, err)
	_, err = posRepo.Get(sysCtx, &identityV1.GetPositionRequest{QueryBy: &identityV1.GetPositionRequest_Code{Code: "MGR"}})
	assert.Error(t, err)
	emptyPos, err := posRepo.ListPositionByIds(tCtx, nil)
	require.NoError(t, err)
	assert.Empty(t, emptyPos)
	plist, err := posRepo.ListPositionByIds(tCtx, []int64{5})
	require.NoError(t, err)
	assert.Len(t, plist, 1)
	require.NoError(t, posRepo.Update(tCtx, &identityV1.UpdatePositionRequest{
		Id:         5,
		Data:       &identityV1.Position{Name: trans.Ptr("Manager 2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	}))
	require.NoError(t, posRepo.Delete(tCtx, &identityV1.DeletePositionRequest{QueryBy: &identityV1.DeletePositionRequest_Id{Id: 5}}))
}
