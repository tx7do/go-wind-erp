package service

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	approvalV1 "go-wind-erp/api/gen/go/approval/service/v1"
	salesV1 "go-wind-erp/api/gen/go/sales/service/v1"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestValidateSalesOrderTransition(t *testing.T) {
	// Allowed transitions
	assert.True(t, validateSalesOrderTransition(salesV1.SalesOrder_DRAFT, salesV1.SalesOrder_SUBMITTED))
	assert.True(t, validateSalesOrderTransition(salesV1.SalesOrder_DRAFT, salesV1.SalesOrder_CANCELLED))
	assert.True(t, validateSalesOrderTransition(salesV1.SalesOrder_SUBMITTED, salesV1.SalesOrder_APPROVED))
	assert.True(t, validateSalesOrderTransition(salesV1.SalesOrder_SUBMITTED, salesV1.SalesOrder_REJECTED))
	assert.True(t, validateSalesOrderTransition(salesV1.SalesOrder_SUBMITTED, salesV1.SalesOrder_CANCELLED))
	assert.True(t, validateSalesOrderTransition(salesV1.SalesOrder_APPROVED, salesV1.SalesOrder_COMPLETED))
	assert.True(t, validateSalesOrderTransition(salesV1.SalesOrder_APPROVED, salesV1.SalesOrder_CANCELLED))
	assert.True(t, validateSalesOrderTransition(salesV1.SalesOrder_REJECTED, salesV1.SalesOrder_SUBMITTED))
	assert.True(t, validateSalesOrderTransition(salesV1.SalesOrder_REJECTED, salesV1.SalesOrder_CANCELLED))
	assert.True(t, validateSalesOrderTransition(salesV1.SalesOrder_COMPLETED, salesV1.SalesOrder_APPROVED))

	// Rejected transitions
	assert.False(t, validateSalesOrderTransition(salesV1.SalesOrder_DRAFT, salesV1.SalesOrder_DRAFT))
	assert.False(t, validateSalesOrderTransition(salesV1.SalesOrder_DRAFT, salesV1.SalesOrder_APPROVED))
	assert.False(t, validateSalesOrderTransition(salesV1.SalesOrder_CANCELLED, salesV1.SalesOrder_DRAFT))
	assert.False(t, validateSalesOrderTransition(salesV1.SalesOrder_COMPLETED, salesV1.SalesOrder_CANCELLED))
}

func TestBillingGuard_PlatformAndNoViewerBypass(t *testing.T) {
	g := &BillingGuard{}

	tid, ok := viewerTenantID(context.Background())
	assert.False(t, ok)
	assert.Equal(t, int64(0), tid)

	sysCtx := appViewer.NewSystemViewerContext(context.Background())
	_, ok = viewerTenantID(sysCtx)
	assert.False(t, ok)

	require.NoError(t, g.EnsureCanCreateOrder(context.Background()))
	require.NoError(t, g.EnsureCanCreateOrder(sysCtx))
	require.NoError(t, g.EnsureCanCreateUser(context.Background()))
	require.NoError(t, g.EnsureCanCreateUser(sysCtx))

	assert.Equal(t, int64(42), *int64Ptr(42))
}

func TestApprovalNotifier_Guards(t *testing.T) {
	var nilNotifier *approvalNotifier
	require.NoError(t, nilNotifier.notifyResolved(context.Background(), &approvalV1.ApprovalRequest{}, true))
	require.NoError(t, nilNotifier.notifyStepApprovers(context.Background(), &approvalV1.ApprovalRequest{}, 1, 2, []int64{1}))
	require.NoError(t, nilNotifier.notifyReplenishmentDraft(context.Background(), &approvalV1.ApprovalRequest{}, "PO-1"))
	require.NoError(t, nilNotifier.notifyPOAutoCompleted(context.Background(), "PO-1", 1))

	n := &approvalNotifier{}
	require.NoError(t, n.notifyResolved(context.Background(), &approvalV1.ApprovalRequest{}, true))
	require.NoError(t, n.notifyStepApprovers(context.Background(), &approvalV1.ApprovalRequest{}, 1, 2, nil))
	require.NoError(t, n.notifyReplenishmentDraft(context.Background(), &approvalV1.ApprovalRequest{}, "PO-1"))
	require.NoError(t, n.notifyPOAutoCompleted(context.Background(), "PO-1", 0))
}

func TestJournalPoster_ZeroAmountNoOps(t *testing.T) {
	p := newJournalPoster(nil, log.NewHelper(log.DefaultLogger))
	require.NotNil(t, p)

	ctx := context.Background()
	require.NoError(t, p.PostReceivingTx(ctx, nil, 1, "SKU1", 0, 100))
	require.NoError(t, p.PostDeliveryTx(ctx, nil, 1, "SKU1", 5, 0))
	require.NoError(t, p.PostSalesReturnStockTx(ctx, nil, 1, "SKU1", 0, 100))
	require.NoError(t, p.PostSalesReturnRevenueTx(ctx, nil, 1, "SKU1", 0, 100))
	require.NoError(t, p.PostPurchaseReturnTx(ctx, nil, 1, "SKU1", 0, 100))
	require.NoError(t, p.PostStockGainLossTx(ctx, nil, 1, "SKU1", true, 0, 100))
	p.PostRevenueRecognition(ctx, 1, "SO-1", 0)
	p.PostReceiptApplied(ctx, 1, 0, true)
	p.PostPaymentApplied(ctx, 1, 0, false)
}
