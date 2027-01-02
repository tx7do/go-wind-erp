package data

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/timestamppb"

	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestUserPositionRepo_FullFlow(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))
	repo := NewUserPositionRepo(bctx, ec)

	// Empty guards
	tx, err := ec.Client().Tx(tCtx)
	require.NoError(t, err)
	require.NoError(t, repo.CleanRelationsByUserID(tCtx, tx, 0))
	require.NoError(t, repo.CleanRelationsByUserIDs(tCtx, tx, nil))
	require.NoError(t, repo.CleanRelationsByPositionID(tCtx, tx, 0))
	require.NoError(t, repo.CleanRelationsByPositionIDs(tCtx, tx, nil))
	require.NoError(t, repo.AssignUserPosition(tCtx, tx, nil))
	require.NoError(t, repo.AssignUserPositions(tCtx, tx, 0, nil))
	require.NoError(t, tx.Commit())

	ids, err := repo.ListPositionIDs(tCtx, 0, false)
	require.NoError(t, err)
	assert.Empty(t, ids)
	uids, err := repo.ListUserIDs(tCtx, 0, false)
	require.NoError(t, err)
	assert.Empty(t, uids)
	uids, err = repo.ListUserIDsByPositionIDs(tCtx, nil, false)
	require.NoError(t, err)
	assert.Empty(t, uids)
	require.NoError(t, repo.RemovePositionsFromUser(tCtx, 0, nil))

	// AssignUserPositions + List queries
	now := time.Now().UTC().Truncate(time.Second)
	status := identityV1.UserPosition_ACTIVE
	tx2, err := ec.Client().Tx(tCtx)
	require.NoError(t, err)
	require.NoError(t, repo.AssignUserPositions(tCtx, tx2, 10, []*identityV1.UserPosition{
		{TenantId: trans.Ptr(int64(1)), PositionId: trans.Ptr(int64(100)), Status: &status, IsPrimary: trans.Ptr(true)},
		{TenantId: trans.Ptr(int64(1)), PositionId: trans.Ptr(int64(101)), Status: &status, EndAt: timestamppb.New(now.Add(-time.Hour))},
	}))
	require.NoError(t, tx2.Commit())

	ids, err = repo.ListPositionIDs(tCtx, 10, false)
	require.NoError(t, err)
	assert.Len(t, ids, 2)

	ids, err = repo.ListPositionIDs(tCtx, 10, true)
	require.NoError(t, err)
	assert.Equal(t, []int64{100}, ids)

	uids, err = repo.ListUserIDs(tCtx, 100, true)
	require.NoError(t, err)
	assert.Equal(t, []int64{10}, uids)

	uids, err = repo.ListUserIDsByPositionIDs(tCtx, []int64{100, 101}, true)
	require.NoError(t, err)
	assert.Equal(t, []int64{10}, uids)

	// RemovePositionsFromUser
	require.NoError(t, repo.RemovePositionsFromUser(tCtx, 10, []int64{101}))

	// AssignUserPosition + Clean helpers
	tx3, err := ec.Client().Tx(tCtx)
	require.NoError(t, err)
	require.NoError(t, repo.AssignUserPosition(tCtx, tx3, &identityV1.UserPosition{
		UserId: trans.Ptr(int64(11)), PositionId: trans.Ptr(int64(102)), Status: &status,
	}))
	require.NoError(t, repo.CleanRelationsByUserIDs(tCtx, tx3, []int64{11}))
	require.NoError(t, repo.CleanRelationsByPositionID(tCtx, tx3, 100))
	require.NoError(t, repo.CleanRelationsByPositionIDs(tCtx, tx3, []int64{100, 101}))
	require.NoError(t, tx3.Commit())
}

func TestStockMoveLineRepo_FullFlow(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))
	repo := NewStockMoveLineRepo(bctx, ec)

	tx, err := ec.Client().Tx(tCtx)
	require.NoError(t, err)
	require.NoError(t, repo.CreateTx(tCtx, tx, 1, 10, "SKU-1", 1, 2, 5, 200, 0))
	require.NoError(t, tx.Commit())

	cnt, err := repo.CountAll(tCtx)
	require.NoError(t, err)
	assert.Equal(t, int64(1), cnt)

	trend, err := repo.MovementTrend(tCtx)
	require.NoError(t, err)
	assert.Len(t, trend, 30)

	cogsEmpty, err := repo.CogsByMonth(tCtx, nil)
	require.NoError(t, err)
	assert.Nil(t, cogsEmpty)

	cogs, err := repo.CogsByMonth(tCtx, []int64{10})
	require.NoError(t, err)
	require.NotEmpty(t, cogs)
	assert.Equal(t, int64(1000), cogs[0].Total)
}
