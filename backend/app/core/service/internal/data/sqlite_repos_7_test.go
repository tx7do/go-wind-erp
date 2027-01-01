package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	financeV1 "go-wind-erp/api/gen/go/finance/service/v1"
	internalMessageV1 "go-wind-erp/api/gen/go/internal_message/service/v1"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestInternalMessageAndRecipientRepo_CRUD(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	recRepo := NewInternalMessageRecipientRepo(bctx, ec)
	msgRepo := NewInternalMessageRepo(bctx, ec, recRepo)

	_, err := msgRepo.Create(ctx, nil)
	require.Error(t, err)
	require.Error(t, msgRepo.Update(ctx, nil))

	created, err := msgRepo.Create(ctx, &internalMessageV1.CreateInternalMessageRequest{
		Data: &internalMessageV1.InternalMessage{
			Title:   trans.Ptr("Hello"),
			Content: trans.Ptr("World"),
			Status:  internalMessageV1.InternalMessage_PUBLISHED.Enum(),
			Type:    internalMessageV1.InternalMessage_NOTIFICATION.Enum(),
		},
	})
	require.NoError(t, err)
	msgID := created.GetId()

	msgs, err := msgRepo.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, msgs.Items, 1)

	gotMsg, err := msgRepo.Get(ctx, &internalMessageV1.GetInternalMessageRequest{QueryBy: &internalMessageV1.GetInternalMessageRequest_Id{Id: msgID}})
	require.NoError(t, err)
	assert.Equal(t, "Hello", gotMsg.GetTitle())

	require.NoError(t, msgRepo.Update(ctx, &internalMessageV1.UpdateInternalMessageRequest{
		Id: msgID,
		Data: &internalMessageV1.InternalMessage{
			Id:    trans.Ptr(msgID),
			Title: trans.Ptr("Hello 2"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title"}},
	}))

	// Recipient
	rec, err := recRepo.Create(ctx, &internalMessageV1.InternalMessageRecipient{
		MessageId:       trans.Ptr(msgID),
		RecipientUserId: trans.Ptr(int64(7)),
	})
	require.NoError(t, err)
	assert.NotZero(t, rec.GetId())

	userCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(7, 0, 0, "", 0))
	recs, err := recRepo.List(userCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, recs.Items, 1)

	require.NoError(t, recRepo.Delete(userCtx, rec.GetId()))
	require.NoError(t, msgRepo.Delete(ctx, msgID))
}

func TestReceiptAndPaymentRepo_CRUD(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)

	rcRepo := NewReceiptRepo(bctx, ec)
	_, err := rcRepo.Create(ctx, nil)
	require.Error(t, err)

	rcCreated, err := rcRepo.Create(ctx, &financeV1.CreateReceiptRequest{
		Data: &financeV1.Receipt{
			Amount: trans.Ptr(int64(1000)),
			Method: financeV1.Receipt_BANK_TRANSFER.Enum(),
		},
	})
	require.NoError(t, err)
	assert.NotZero(t, rcCreated.GetId())

	rcList, err := rcRepo.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, rcList.Items, 1)

	rcGot, err := rcRepo.Get(ctx, &financeV1.GetReceiptRequest{QueryBy: &financeV1.GetReceiptRequest_Id{Id: rcCreated.GetId()}})
	require.NoError(t, err)
	assert.Equal(t, int64(1000), rcGot.GetAmount())

	pmRepo := NewPaymentRepo(bctx, ec)
	_, err = pmRepo.Create(ctx, nil)
	require.Error(t, err)

	pmCreated, err := pmRepo.Create(ctx, &financeV1.CreatePaymentRequest{
		Data: &financeV1.Payment{
			Amount: trans.Ptr(int64(800)),
			Method: financeV1.Payment_BANK_TRANSFER.Enum(),
		},
	})
	require.NoError(t, err)
	assert.NotZero(t, pmCreated.GetId())

	pmList, err := pmRepo.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, pmList.Items, 1)

	pmGot, err := pmRepo.Get(ctx, &financeV1.GetPaymentRequest{QueryBy: &financeV1.GetPaymentRequest_Id{Id: pmCreated.GetId()}})
	require.NoError(t, err)
	assert.Equal(t, int64(800), pmGot.GetAmount())
}
