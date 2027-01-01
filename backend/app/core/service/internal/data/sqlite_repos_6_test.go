package data

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	financeV1 "go-wind-erp/api/gen/go/finance/service/v1"
	taskV1 "go-wind-erp/api/gen/go/task/service/v1"
)

func TestTaskRepo_CRUD(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	repo := NewTaskRepo(bctx, ec)

	_, err := repo.Create(ctx, nil)
	require.Error(t, err)
	_, err = repo.Update(ctx, nil)
	require.Error(t, err)

	created, err := repo.Create(ctx, &taskV1.CreateTaskRequest{
		Data: &taskV1.Task{
			TypeName: trans.Ptr("backup"),
			Enable:   trans.Ptr(true),
		},
	})
	require.NoError(t, err)
	id := created.GetId()

	listResp, err := repo.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, listResp.Items, 1)

	got, err := repo.Get(ctx, &taskV1.GetTaskRequest{QueryBy: &taskV1.GetTaskRequest_Id{Id: id}})
	require.NoError(t, err)
	assert.Equal(t, "backup", got.GetTypeName())

	_, err = repo.Update(ctx, &taskV1.UpdateTaskRequest{
		Id: id,
		Data: &taskV1.Task{
			Id:       trans.Ptr(id),
			TypeName: trans.Ptr("backup-v2"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"type_name"}},
	})
	require.NoError(t, err)

	n, err := repo.Count(ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, n)

	require.NoError(t, repo.Delete(ctx, &taskV1.DeleteTaskRequest{QueryBy: &taskV1.DeleteTaskRequest_Id{Id: id}}))
}

func TestStockLotRepo_GetOrCreateTx(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	repo := NewStockLotRepo(bctx, ec)

	tx, err := ec.Client().Tx(ctx)
	require.NoError(t, err)

	exp := time.Now().Add(30 * 24 * time.Hour)
	id1, err := repo.GetOrCreateTx(ctx, tx, "SKU-LOT-1", "LOT-001", &exp)
	require.NoError(t, err)
	assert.NotZero(t, id1)

	// Second call returns the exact same lot ID
	id2, err := repo.GetOrCreateTx(ctx, tx, "SKU-LOT-1", "LOT-001", nil)
	require.NoError(t, err)
	assert.Equal(t, id1, id2)

	require.NoError(t, tx.Commit())
}

func TestReceivableAndPayableRepo_CRUD(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)

	arRepo := NewReceivableRepo(bctx, ec)
	_, err := arRepo.Create(ctx, nil)
	require.Error(t, err)

	arList, err := arRepo.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Empty(t, arList.Items)

	_, err = arRepo.Get(ctx, &financeV1.GetReceivableRequest{QueryBy: &financeV1.GetReceivableRequest_Id{Id: 999}})
	require.Error(t, err)

	apRepo := NewPayableRepo(bctx, ec)
	_, err = apRepo.Create(ctx, nil)
	require.Error(t, err)

	apList, err := apRepo.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Empty(t, apList.Items)

	_, err = apRepo.Get(ctx, &financeV1.GetPayableRequest{QueryBy: &financeV1.GetPayableRequest_Id{Id: 999}})
	require.Error(t, err)
}
