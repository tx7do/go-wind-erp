package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"

	dictV1 "go-wind-erp/api/gen/go/dict/service/v1"
	financeV1 "go-wind-erp/api/gen/go/finance/service/v1"
	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestCoreRepos_DictEntryReceivableAndPayable(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))

	// 1. DictEntryRepo read paths & guards
	deRepo := NewDictEntryRepo(bctx, ec, NewDictEntryI18nRepo(bctx, ec))
	_, err := deRepo.List(tCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	_, err = deRepo.Count(tCtx, nil)
	require.NoError(t, err)
	_, err = deRepo.ListByTypeCode(tCtx, &dictV1.ListDictEntryByTypeCodeRequest{TypeCode: "UNIT_11"})
	require.NoError(t, err)
	assert.Error(t, deRepo.Create(tCtx, nil))
	assert.Error(t, deRepo.Update(tCtx, nil))

	// 2. ReceivableRepo
	arRepo := NewReceivableRepo(bctx, ec)
	ar1, err := arRepo.Create(tCtx, &financeV1.CreateReceivableRequest{
		Data: &financeV1.Receivable{
			CustomerCode: trans.Ptr("CUST-11"),
			SoRef:        trans.Ptr("SALES_ORDER:11"),
			Amount:       trans.Ptr(int64(1000)),
		},
	})
	require.NoError(t, err)
	arID := ar1.GetId()
	_, err = arRepo.List(tCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	_, err = arRepo.Get(tCtx, &financeV1.GetReceivableRequest{QueryBy: &financeV1.GetReceivableRequest_Id{Id: arID}})
	require.NoError(t, err)
	ok, err := arRepo.IsExist(tCtx, arID)
	require.NoError(t, err)
	assert.True(t, ok)
	_, err = arRepo.Count(tCtx, nil)
	require.NoError(t, err)
	_, err = arRepo.AgingReport(tCtx)
	require.NoError(t, err)
	_, err = arRepo.ListByCustomer(tCtx, "CUST-11")
	require.NoError(t, err)
	bal, err := arRepo.OutstandingBalance(tCtx)
	require.NoError(t, err)
	assert.Equal(t, int64(1000), bal)
	_, err = arRepo.ApplyReceipt(tCtx, arID, 400)
	require.NoError(t, err)

	ar2, err := arRepo.Create(tCtx, &financeV1.CreateReceivableRequest{
		Data: &financeV1.Receivable{
			CustomerCode: trans.Ptr("CUST-11"),
			SoRef:        trans.Ptr("SALES_ORDER:12"),
			Amount:       trans.Ptr(int64(500)),
		},
	})
	require.NoError(t, err)
	require.NoError(t, arRepo.CancelAsUnpaid(tCtx, ar2.GetId()))
	ar3, err := arRepo.Create(tCtx, &financeV1.CreateReceivableRequest{
		Data: &financeV1.Receivable{
			CustomerCode: trans.Ptr("CUST-11"),
			SoRef:        trans.Ptr("SALES_ORDER:13"),
			Amount:       trans.Ptr(int64(300)),
		},
	})
	require.NoError(t, err)
	require.NoError(t, arRepo.DeleteAsUnpaid(tCtx, ar3.GetId()))

	// 3. PayableRepo
	apRepo := NewPayableRepo(bctx, ec)
	ap1, err := apRepo.Create(tCtx, &financeV1.CreatePayableRequest{
		Data: &financeV1.Payable{
			SupplierCode: trans.Ptr("SUP-11"),
			PoRef:        trans.Ptr("PURCHASE_ORDER:11"),
			Amount:       trans.Ptr(int64(800)),
		},
	})
	require.NoError(t, err)
	apID := ap1.GetId()
	_, err = apRepo.List(tCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	_, err = apRepo.Get(tCtx, &financeV1.GetPayableRequest{QueryBy: &financeV1.GetPayableRequest_Id{Id: apID}})
	require.NoError(t, err)
	ok, err = apRepo.IsExist(tCtx, apID)
	require.NoError(t, err)
	assert.True(t, ok)
	_, err = apRepo.Count(tCtx, nil)
	require.NoError(t, err)
	_, err = apRepo.AgingReport(tCtx)
	require.NoError(t, err)
	_, err = apRepo.ListBySupplier(tCtx, "SUP-11")
	require.NoError(t, err)
	pbal, err := apRepo.OutstandingBalance(tCtx)
	require.NoError(t, err)
	assert.Equal(t, int64(800), pbal)
	_, err = apRepo.ApplyPayment(tCtx, apID, 300)
	require.NoError(t, err)

	ap2, err := apRepo.Create(tCtx, &financeV1.CreatePayableRequest{
		Data: &financeV1.Payable{
			SupplierCode: trans.Ptr("SUP-11"),
			PoRef:        trans.Ptr("PURCHASE_ORDER:12"),
			Amount:       trans.Ptr(int64(200)),
		},
	})
	require.NoError(t, err)
	require.NoError(t, apRepo.CancelAsUnpaid(tCtx, ap2.GetId()))
	ap3, err := apRepo.Create(tCtx, &financeV1.CreatePayableRequest{
		Data: &financeV1.Payable{
			SupplierCode: trans.Ptr("SUP-11"),
			PoRef:        trans.Ptr("PURCHASE_ORDER:13"),
			Amount:       trans.Ptr(int64(150)),
		},
	})
	require.NoError(t, err)
	require.NoError(t, apRepo.DeleteAsUnpaid(tCtx, ap3.GetId()))
}
