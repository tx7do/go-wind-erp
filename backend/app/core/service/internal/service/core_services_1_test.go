package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	"go-wind-erp/app/core/service/internal/data"

	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	internalMessageV1 "go-wind-erp/api/gen/go/internal_message/service/v1"
	inventoryV1 "go-wind-erp/api/gen/go/inventory/service/v1"
	procurementV1 "go-wind-erp/api/gen/go/procurement/service/v1"
	productV1 "go-wind-erp/api/gen/go/product/service/v1"
	salesV1 "go-wind-erp/api/gen/go/sales/service/v1"
	taskV1 "go-wind-erp/api/gen/go/task/service/v1"
)

func TestCoreServices_MasterDataCRUD(t *testing.T) {
	ctx, bctx, ec := newCoreTestEnv(t)

	// CustomerService
	cs := NewCustomerService(bctx, data.NewCustomerRepo(bctx, ec))
	_, err := cs.Create(ctx, &salesV1.CreateCustomerRequest{Data: &salesV1.Customer{Code: trans.Ptr("C1"), Name: trans.Ptr("Cust1")}})
	require.NoError(t, err)
	cList, err := cs.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, cList.Items, 1)
	cID := cList.Items[0].GetId()
	cCnt, err := cs.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, int64(1), cCnt.GetCount())
	_, err = cs.Get(ctx, &salesV1.GetCustomerRequest{QueryBy: &salesV1.GetCustomerRequest_Id{Id: cID}})
	require.NoError(t, err)
	_, err = cs.Update(ctx, &salesV1.UpdateCustomerRequest{Id: cID, Data: &salesV1.Customer{Id: trans.Ptr(cID), Code: trans.Ptr("C1"), Name: trans.Ptr("Cust2")}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}}})
	require.NoError(t, err)
	_, err = cs.Delete(ctx, &salesV1.DeleteCustomerRequest{QueryBy: &salesV1.DeleteCustomerRequest_Id{Id: cID}})
	require.NoError(t, err)

	// SupplierService
	ss := NewSupplierService(bctx, data.NewSupplierRepo(bctx, ec))
	_, err = ss.Create(ctx, &procurementV1.CreateSupplierRequest{Data: &procurementV1.Supplier{Code: trans.Ptr("S1"), Name: trans.Ptr("Sup1")}})
	require.NoError(t, err)
	sList, err := ss.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, sList.Items, 1)
	sID := sList.Items[0].GetId()
	sCnt, err := ss.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, int64(1), sCnt.GetCount())
	_, err = ss.Get(ctx, &procurementV1.GetSupplierRequest{QueryBy: &procurementV1.GetSupplierRequest_Id{Id: sID}})
	require.NoError(t, err)
	_, err = ss.Update(ctx, &procurementV1.UpdateSupplierRequest{Id: sID, Data: &procurementV1.Supplier{Id: trans.Ptr(sID), Code: trans.Ptr("S1"), Name: trans.Ptr("Sup2")}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}}})
	require.NoError(t, err)
	_, err = ss.Delete(ctx, &procurementV1.DeleteSupplierRequest{QueryBy: &procurementV1.DeleteSupplierRequest_Id{Id: sID}})
	require.NoError(t, err)

	// ProductService
	ps := NewProductService(bctx, data.NewProductRepo(bctx, ec))
	_, err = ps.Create(ctx, &productV1.CreateProductRequest{Data: &productV1.Product{Code: trans.Ptr("P1"), Name: trans.Ptr("Prod1")}})
	require.NoError(t, err)
	pList, err := ps.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, pList.Items, 1)
	pID := pList.Items[0].GetId()
	pCnt, err := ps.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, int64(1), pCnt.GetCount())
	_, err = ps.Get(ctx, &productV1.GetProductRequest{QueryBy: &productV1.GetProductRequest_Id{Id: pID}})
	require.NoError(t, err)
	_, err = ps.Update(ctx, &productV1.UpdateProductRequest{Id: pID, Data: &productV1.Product{Id: trans.Ptr(pID), Code: trans.Ptr("P1"), Name: trans.Ptr("Prod2")}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}}})
	require.NoError(t, err)
	_, err = ps.Delete(ctx, &productV1.DeleteProductRequest{QueryBy: &productV1.DeleteProductRequest_Id{Id: pID}})
	require.NoError(t, err)

	// WarehouseService
	locRepo := data.NewLocationRepo(bctx, ec)
	ws := NewWarehouseService(bctx, data.NewWarehouseRepo(bctx, ec), locRepo)
	_, err = ws.Create(ctx, &inventoryV1.CreateWarehouseRequest{Data: &inventoryV1.Warehouse{Code: trans.Ptr("W1"), Name: trans.Ptr("WH1")}})
	require.NoError(t, err)
	wList, err := ws.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, wList.Items, 1)
	wID := wList.Items[0].GetId()
	wCnt, err := ws.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, int64(1), wCnt.GetCount())
	_, err = ws.Get(ctx, &inventoryV1.GetWarehouseRequest{QueryBy: &inventoryV1.GetWarehouseRequest_Id{Id: wID}})
	require.NoError(t, err)
	_, err = ws.Update(ctx, &inventoryV1.UpdateWarehouseRequest{Id: wID, Data: &inventoryV1.Warehouse{Id: trans.Ptr(wID), Code: trans.Ptr("W1"), Name: trans.Ptr("WH2")}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}}})
	require.NoError(t, err)
	_, err = ws.Delete(ctx, &inventoryV1.DeleteWarehouseRequest{QueryBy: &inventoryV1.DeleteWarehouseRequest_Id{Id: wID}})
	require.NoError(t, err)

	// OrgUnitService
	osvc := NewOrgUnitService(bctx, data.NewOrgUnitRepo(bctx, ec), nil)
	_, err = osvc.Create(ctx, &identityV1.CreateOrgUnitRequest{Data: &identityV1.OrgUnit{Name: trans.Ptr("Org1")}})
	require.NoError(t, err)
	oList, err := osvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, oList.Items, 1)
	oID := oList.Items[0].GetId()
	_, err = osvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = osvc.Get(ctx, &identityV1.GetOrgUnitRequest{QueryBy: &identityV1.GetOrgUnitRequest_Id{Id: oID}})
	require.NoError(t, err)
	_, err = osvc.Update(ctx, &identityV1.UpdateOrgUnitRequest{Id: oID, Data: &identityV1.OrgUnit{Id: trans.Ptr(oID), Name: trans.Ptr("Org2")}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}}})
	require.NoError(t, err)
	_, err = osvc.Delete(ctx, &identityV1.DeleteOrgUnitRequest{QueryBy: &identityV1.DeleteOrgUnitRequest_Id{Id: oID}})
	require.NoError(t, err)

	// PositionService
	posSvc := NewPositionService(bctx, data.NewPositionRepo(bctx, ec), data.NewOrgUnitRepo(bctx, ec))
	_, err = posSvc.Create(ctx, &identityV1.CreatePositionRequest{Data: &identityV1.Position{Name: trans.Ptr("Pos1"), Code: trans.Ptr("POS1")}})
	require.NoError(t, err)
	posList, err := posSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, posList.Items, 1)
	posID := posList.Items[0].GetId()
	_, err = posSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = posSvc.Get(ctx, &identityV1.GetPositionRequest{QueryBy: &identityV1.GetPositionRequest_Id{Id: posID}})
	require.NoError(t, err)
	_, err = posSvc.Update(ctx, &identityV1.UpdatePositionRequest{Id: posID, Data: &identityV1.Position{Id: trans.Ptr(posID), Name: trans.Ptr("Pos2")}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}}})
	require.NoError(t, err)
	_, err = posSvc.Delete(ctx, &identityV1.DeletePositionRequest{QueryBy: &identityV1.DeletePositionRequest_Id{Id: posID}})
	require.NoError(t, err)

	// TaskService
	ts := NewTaskService(bctx, data.NewTaskRepo(bctx, ec), nil)
	_, err = ts.Create(ctx, &taskV1.CreateTaskRequest{Data: &taskV1.Task{TypeName: trans.Ptr("backup"), CronSpec: trans.Ptr("0 * * * *"), Enable: trans.Ptr(true)}})
	require.NoError(t, err)
	tList, err := ts.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, tList.Items, 1)
	tID := tList.Items[0].GetId()
	_, err = ts.Get(ctx, &taskV1.GetTaskRequest{QueryBy: &taskV1.GetTaskRequest_Id{Id: tID}})
	require.NoError(t, err)
	_, err = ts.Update(ctx, &taskV1.UpdateTaskRequest{Id: tID, Data: &taskV1.Task{Id: trans.Ptr(tID), TypeName: trans.Ptr("backup2"), CronSpec: trans.Ptr("0 * * * *")}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"type_name"}}})
	require.NoError(t, err)
	_, err = ts.Delete(ctx, &taskV1.DeleteTaskRequest{QueryBy: &taskV1.DeleteTaskRequest_Id{Id: tID}})
	require.NoError(t, err)

	// InternalMessageCategoryService
	imc := NewInternalMessageCategoryService(bctx, data.NewInternalMessageCategoryRepo(bctx, ec))
	_, err = imc.Create(ctx, &internalMessageV1.CreateInternalMessageCategoryRequest{Data: &internalMessageV1.InternalMessageCategory{Name: trans.Ptr("Sys"), Code: trans.Ptr("sys")}})
	require.NoError(t, err)
	imcList, err := imc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, imcList.Items, 1)
	imcID := imcList.Items[0].GetId()
	_, err = imc.Get(ctx, &internalMessageV1.GetInternalMessageCategoryRequest{QueryBy: &internalMessageV1.GetInternalMessageCategoryRequest_Id{Id: imcID}})
	require.NoError(t, err)
	_, err = imc.Update(ctx, &internalMessageV1.UpdateInternalMessageCategoryRequest{Id: imcID, Data: &internalMessageV1.InternalMessageCategory{Id: trans.Ptr(imcID), Name: trans.Ptr("Alerts")}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}}})
	require.NoError(t, err)
	_, err = imc.Delete(ctx, &internalMessageV1.DeleteInternalMessageCategoryRequest{QueryBy: &internalMessageV1.DeleteInternalMessageCategoryRequest_Id{Id: imcID}})
	require.NoError(t, err)
}
