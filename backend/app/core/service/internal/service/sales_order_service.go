package service

import (
	"context"
	"fmt"

	"github.com/go-kratos/kratos/v2/log"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/protobuf/types/known/emptypb"

	"go-wind-erp/app/core/service/internal/data"

	approvalV1 "go-wind-erp/api/gen/go/approval/service/v1"
	financeV1 "go-wind-erp/api/gen/go/finance/service/v1"
	inventoryV1 "go-wind-erp/api/gen/go/inventory/service/v1"
	salesV1 "go-wind-erp/api/gen/go/sales/service/v1"
)

// 销售审批联动约定：审批单 biz_type 固定为 "SALES_ORDER"，
// biz_ref 形如 "SALES_ORDER:{soId}"。审批中心通过/驳回时按此回写销售单状态。
const (
	soApprovalBizType = "SALES_ORDER"
	soApprovalBizRef  = "SALES_ORDER:%d"
)

// SalesOrderService 销售单服务
type SalesOrderService struct {
	salesV1.UnimplementedSalesOrderServiceServer

	log *log.Helper

	salesOrderRepo      *data.SalesOrderRepo
	approvalRequestRepo *data.ApprovalRequestRepo
	receivableRepo      *data.ReceivableRepo
	customerRepo        *data.CustomerRepo
	billingGuard        *BillingGuard
	locationRepo        *data.LocationRepo
	stockPickingRepo    *data.StockPickingRepo
	journal             *journalPoster
}

func NewSalesOrderService(
	ctx *bootstrap.Context,
	salesOrderRepo *data.SalesOrderRepo,
	approvalRequestRepo *data.ApprovalRequestRepo,
	receivableRepo *data.ReceivableRepo,
	customerRepo *data.CustomerRepo,
	billingGuard *BillingGuard,
	locationRepo *data.LocationRepo,
	stockPickingRepo *data.StockPickingRepo,
	journal *journalPoster,
) *SalesOrderService {
	svc := &SalesOrderService{
		log:                 ctx.NewLoggerHelper("sales_order/service/core-service"),
		salesOrderRepo:      salesOrderRepo,
		approvalRequestRepo: approvalRequestRepo,
		receivableRepo:      receivableRepo,
		customerRepo:        customerRepo,
		billingGuard:        billingGuard,
		locationRepo:        locationRepo,
		stockPickingRepo:    stockPickingRepo,
		journal:             journal,
	}

	return svc
}

func (s *SalesOrderService) List(ctx context.Context, req *paginationV1.PagingRequest) (*salesV1.ListSalesOrderResponse, error) {
	return s.salesOrderRepo.List(ctx, req)
}

func (s *SalesOrderService) Count(ctx context.Context, req *paginationV1.PagingRequest) (*salesV1.CountSalesOrderResponse, error) {
	count, err := s.salesOrderRepo.Count(ctx, nil)
	if err != nil {
		return nil, err
	}
	return &salesV1.CountSalesOrderResponse{Count: int64(count)}, nil
}

func (s *SalesOrderService) Get(ctx context.Context, req *salesV1.GetSalesOrderRequest) (*salesV1.SalesOrder, error) {
	return s.salesOrderRepo.Get(ctx, req)
}

func (s *SalesOrderService) Create(ctx context.Context, req *salesV1.CreateSalesOrderRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, salesV1.ErrorBadRequest("invalid parameter")
	}

	// 校验明细并预计算金额（乘法溢出守卫 + 累加守卫）。
	if err := computeSalesOrderAmounts(req.Data); err != nil {
		return nil, err
	}

	// 透明定价配额守卫：订阅到期/月单量超限 → 409（数据保留只读）。
	if err := s.billingGuard.EnsureCanCreateOrder(ctx); err != nil {
		return nil, err
	}

	if _, err := s.salesOrderRepo.Create(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// Update 仅 DRAFT 可改（状态守卫）；携带明细时重算金额并整体替换。
func (s *SalesOrderService) Update(ctx context.Context, req *salesV1.UpdateSalesOrderRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, salesV1.ErrorBadRequest("invalid parameter")
	}

	old, err := s.salesOrderRepo.Get(ctx, &salesV1.GetSalesOrderRequest{
		QueryBy: &salesV1.GetSalesOrderRequest_Id{Id: req.GetId()},
	})
	if err != nil {
		return nil, err
	}
	// DRAFT 可改；REJECTED 支持驳回后修改重提。
	if old.GetStatus() != salesV1.SalesOrder_DRAFT &&
		old.GetStatus() != salesV1.SalesOrder_REJECTED {
		return nil, salesV1.ErrorConflict("only draft or rejected sales orders can be updated")
	}

	if err := computeSalesOrderAmounts(req.Data); err != nil {
		return nil, err
	}

	if _, err := s.salesOrderRepo.Update(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// Delete 仅 DRAFT/CANCELLED 可删（终态审计记录与在途单不可抹除）。
func (s *SalesOrderService) Delete(ctx context.Context, req *salesV1.DeleteSalesOrderRequest) (*emptypb.Empty, error) {
	if req == nil {
		return nil, salesV1.ErrorBadRequest("invalid request")
	}

	old, err := s.salesOrderRepo.Get(ctx, &salesV1.GetSalesOrderRequest{
		QueryBy: &salesV1.GetSalesOrderRequest_Id{Id: req.GetId()},
	})
	if err != nil {
		return nil, err
	}
	if old.GetStatus() != salesV1.SalesOrder_DRAFT &&
		old.GetStatus() != salesV1.SalesOrder_CANCELLED {
		return nil, salesV1.ErrorConflict("only draft or cancelled sales orders can be deleted")
	}

	if err := s.salesOrderRepo.Delete(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// Submit 提交：DRAFT→SUBMITTED（原子迁移），并自动生成关联审批请求
// （申请人由审批 repo 从 viewer 推导）。
func (s *SalesOrderService) Submit(ctx context.Context, req *salesV1.SubmitSalesOrderRequest) (*emptypb.Empty, error) {
	if req == nil {
		return nil, salesV1.ErrorBadRequest("invalid request")
	}
	return s.transition(ctx, req.GetId(), salesV1.SalesOrder_SUBMITTED, true)
}

// Approve 通过：SUBMITTED→APPROVED（管理端直审；审批中心路径经
// approval 同步触发同一迁移）。
func (s *SalesOrderService) Approve(ctx context.Context, req *salesV1.ApproveSalesOrderRequest) (*emptypb.Empty, error) {
	if req == nil {
		return nil, salesV1.ErrorBadRequest("invalid request")
	}
	return s.transition(ctx, req.GetId(), salesV1.SalesOrder_APPROVED, false)
}

// Reject 驳回：SUBMITTED→REJECTED。
func (s *SalesOrderService) Reject(ctx context.Context, req *salesV1.RejectSalesOrderRequest) (*emptypb.Empty, error) {
	if req == nil {
		return nil, salesV1.ErrorBadRequest("invalid request")
	}
	return s.transition(ctx, req.GetId(), salesV1.SalesOrder_REJECTED, false)
}

// Complete 完结：APPROVED→COMPLETED（出货完结）。
func (s *SalesOrderService) Complete(ctx context.Context, req *salesV1.CompleteSalesOrderRequest) (*emptypb.Empty, error) {
	if req == nil {
		return nil, salesV1.ErrorBadRequest("invalid request")
	}
	return s.transition(ctx, req.GetId(), salesV1.SalesOrder_COMPLETED, false)
}

// Cancel 取消：非终态→CANCELLED，仅发起人本人。
func (s *SalesOrderService) Cancel(ctx context.Context, req *salesV1.CancelSalesOrderRequest) (*emptypb.Empty, error) {
	if req == nil {
		return nil, salesV1.ErrorBadRequest("invalid request")
	}

	old, err := s.salesOrderRepo.Get(ctx, &salesV1.GetSalesOrderRequest{
		QueryBy: &salesV1.GetSalesOrderRequest_Id{Id: req.GetId()},
	})
	if err != nil {
		return nil, err
	}

	if !validateSalesOrderTransition(old.GetStatus(), salesV1.SalesOrder_CANCELLED) {
		return nil, salesV1.ErrorConflict("sales order status transition not allowed")
	}

	// 仅发起人（created_by）可取消自己的单据。
	caller, ok := approvalViewerUserID(ctx)
	if !ok || caller != old.GetCreatedBy() {
		return nil, salesV1.ErrorConflict("only the creator can cancel this sales order")
	}

	if err := s.salesOrderRepo.TransitionStatus(ctx, req.GetId(), old.GetStatus(), salesV1.SalesOrder_CANCELLED); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// transition 通用原子迁移：读-验-条件更新（0 行→409）。
// createApproval 为 true 时（Submit 路径）在迁移成功后生成审批请求；
// 审批生成失败不影响提交结果，仅记录（审批单可人工补建）。
func (s *SalesOrderService) transition(
	ctx context.Context,
	id int64,
	to salesV1.SalesOrder_Status,
	createApproval bool,
) (*emptypb.Empty, error) {
	old, err := s.salesOrderRepo.Get(ctx, &salesV1.GetSalesOrderRequest{
		QueryBy: &salesV1.GetSalesOrderRequest_Id{Id: id},
	})
	if err != nil {
		return nil, err
	}

	if !validateSalesOrderTransition(old.GetStatus(), to) {
		return nil, salesV1.ErrorConflict("sales order status transition not allowed")
	}

	// 职责分离：管理端直审不允许发起人自审自（审批中心路径已由审批域守卫）。
	if to == salesV1.SalesOrder_APPROVED || to == salesV1.SalesOrder_REJECTED {
		if caller, ok := approvalViewerUserID(ctx); ok && caller == old.GetCreatedBy() {
			return nil, salesV1.ErrorConflict("creator cannot approve or reject their own sales order")
		}
	}

	// 多级审批守卫：审批单在途且未到终级时，禁止管理端直审绕过级进。
	if to == salesV1.SalesOrder_APPROVED || to == salesV1.SalesOrder_REJECTED {
		if cur, total, ok, gerr := s.approvalRequestRepo.PendingStepsByBizRef(ctx,
			fmt.Sprintf(soApprovalBizRef, id)); gerr == nil && ok && total > 1 && cur < total {
			return nil, salesV1.ErrorConflict(
				"多级审批进行中（第 %d/%d 级），请在审批中心逐级审批", cur, total)
		}
	}

	// 信用额度守卫：客户设了额度（>0）时，本单获批需满足
	// （该客户现有应收未清余额（排除本单）+ 本单金额）≤ 额度，否则 409。
	if to == salesV1.SalesOrder_APPROVED {
		if cerr := s.ensureCreditLimit(ctx, old); cerr != nil {
			return nil, cerr
		}
	}

	if to == salesV1.SalesOrder_APPROVED {
		// 事务外预先解析仓库位置和明细 moves，避免在写事务中做非事务查询。
		pickingReq := s.buildOutboundPickingRequest(ctx, old, id)

		tx, txErr := s.salesOrderRepo.BeginTx(ctx)
		if txErr != nil {
			return nil, txErr
		}
		committed := false
		defer func() {
			if !committed {
				_ = tx.Rollback()
			}
		}()

		// 1. 原子状态迁移：SUBMITTED -> APPROVED（0 行返回 409 Conflict）。
		if err := s.salesOrderRepo.TransitionStatusTx(ctx, tx, id, old.GetStatus(), to); err != nil {
			return nil, err
		}

		// 2. 财务联动：同一事务内生成全额应收单（失败/超时整体回滚并返回错误）。
		if _, err := s.receivableRepo.CreateTx(ctx, tx, &financeV1.CreateReceivableRequest{
			Data: &financeV1.Receivable{
				SoRef:        trans.Ptr(fmt.Sprintf(soApprovalBizRef, id)),
				CustomerCode: trans.Ptr(old.GetCustomerCode()),
				Amount:       trans.Ptr(old.GetTotalAmount()),
			},
		}); err != nil {
			s.log.Errorf("create receivable for sales order %d failed: %s", id, err.Error())
			return nil, err
		}

		// 3. 库存联动：若位置解析成功且存在有效明细，同一事务内生成出库拣货单 + 子 moves。
		if pickingReq != nil {
			if _, err := s.stockPickingRepo.CreateTx(ctx, tx, pickingReq); err != nil {
				s.log.Errorf("create outbound picking for so %d failed: %s", id, err.Error())
				return nil, err
			}
		}

		if err := tx.Commit(); err != nil {
			s.log.Errorf("commit sales order approve tx %d failed: %s", id, err.Error())
			return nil, salesV1.ErrorInternalServerError("commit sales order approve transaction failed")
		}
		committed = true

		// 总账过账（收入确认）：仅在事务成功提交后执行，避免回滚时误过账。
		s.journal.PostRevenueRecognition(ctx, id, old.GetSoNumber(), old.GetTotalAmount())

		return &emptypb.Empty{}, nil
	}

	if err := s.salesOrderRepo.TransitionStatus(ctx, id, old.GetStatus(), to); err != nil {
		return nil, err
	}

	if createApproval && to == salesV1.SalesOrder_SUBMITTED {
		if _, err := s.approvalRequestRepo.Create(ctx, &approvalV1.CreateApprovalRequestRequest{
			Data: &approvalV1.ApprovalRequest{
				Title:   trans.Ptr(fmt.Sprintf("销售单 %s", old.GetSoNumber())),
				BizType: trans.Ptr(soApprovalBizType),
				BizRef:  trans.Ptr(fmt.Sprintf(soApprovalBizRef, id)),
				Summary: trans.Ptr(fmt.Sprintf("客户 %s，总额 %d 分，明细 %d 条", old.GetCustomerCode(), old.GetTotalAmount(), len(old.GetItems()))),
			},
		}); err != nil {
			s.log.Errorf("create approval request for sales order %d failed: %s", id, err.Error())
		}
	}

	return &emptypb.Empty{}, nil
}

// buildOutboundPickingRequest 预先推导仓库内部位置、客户虚拟位置并构造出库拣货单请求。
// 若仓库编码缺失、位置主数据未配置或无有效明细，记录日志并返回 nil（不阻断审批）。
func (s *SalesOrderService) buildOutboundPickingRequest(
	ctx context.Context,
	so *salesV1.SalesOrder,
	soID int64,
) *inventoryV1.CreateStockPickingRequest {
	warehouseCode := so.GetWarehouseCode()
	if warehouseCode == "" {
		s.log.Errorf("create outbound picking for so %d failed: no warehouse_code", soID)
		return nil
	}

	// 推导 source（仓库内部位置）与 dest（客户虚拟位置）。
	sourceLocID, err := s.locationRepo.GetLocationID(ctx, warehouseCode)
	if err != nil {
		s.log.Errorf("create outbound picking for so %d failed: resolve source location: %s", soID, err.Error())
		return nil
	}
	destLocID, err := s.locationRepo.GetCustomerLocationID(ctx)
	if err != nil {
		s.log.Errorf("create outbound picking for so %d failed: resolve customer location: %s", soID, err.Error())
		return nil
	}

	// 构建子 moves：每条 SO 明细对应一条 DRAFT move。
	moves := make([]*inventoryV1.StockMove, 0, len(so.GetItems()))
	for _, item := range so.GetItems() {
		if item == nil || item.GetId() == 0 {
			continue
		}
		moves = append(moves, &inventoryV1.StockMove{
			ProductCode:      item.SkuCode,
			PlannedQuantity:  item.Quantity,
			SalesOrderItemId: item.Id,
		})
	}
	if len(moves) == 0 {
		s.log.Errorf("create outbound picking for so %d failed: no valid items", soID)
		return nil
	}

	return &inventoryV1.CreateStockPickingRequest{
		Data: &inventoryV1.StockPicking{
			PickingType:           inventoryV1.StockPicking_OUTGOING.Enum(),
			SourceLocationId:      trans.Ptr(sourceLocID),
			DestinationLocationId: trans.Ptr(destLocID),
			PartnerCode:           so.CustomerCode,
			Moves:                 moves,
		},
	}
}

// computeSalesOrderAmounts 校验明细并计算金额：明细 amount = 数量×单价（乘法
// 溢出守卫），总额为累加（加法溢出守卫）。数量须为正、单价非负。
func computeSalesOrderAmounts(so *salesV1.SalesOrder) error {
	if so.GetCustomerCode() == "" {
		return salesV1.ErrorBadRequest("customer_code is required")
	}
	if so.GetWarehouseCode() == "" {
		return salesV1.ErrorBadRequest("warehouse_code is required")
	}
	if len(so.GetItems()) == 0 {
		return salesV1.ErrorBadRequest("at least one item is required")
	}

	var total int64
	for _, item := range so.GetItems() {
		if item.GetSkuCode() == "" {
			return salesV1.ErrorBadRequest("item sku_code is required")
		}
		if item.GetQuantity() <= 0 {
			return salesV1.ErrorBadRequest("item quantity must be positive")
		}
		if item.GetUnitPrice() < 0 {
			return salesV1.ErrorBadRequest("item unit_price must not be negative")
		}

		amount, overflow := mulChecked(item.GetQuantity(), item.GetUnitPrice())
		if overflow {
			return salesV1.ErrorBadRequest("item amount overflow")
		}
		item.Amount = trans.Ptr(amount)

		var addOverflow bool
		total, addOverflow = addChecked(total, amount)
		if addOverflow {
			return salesV1.ErrorBadRequest("total amount overflow")
		}
	}

	so.TotalAmount = trans.Ptr(total)
	return nil
}


// ensureCreditLimit 信用额度校验：额度 0 = 不限；客户不存在（历史数据）
// 放行。排除本单避免销退重开场景重复计入。
func (s *SalesOrderService) ensureCreditLimit(
	ctx context.Context,
	so *salesV1.SalesOrder,
) error {
	if so == nil || so.GetCustomerCode() == "" {
		return nil
	}
	cust, err := s.customerRepo.GetByCode(ctx, so.GetCustomerCode())
	if err != nil {
		return err
	}
	if cust == nil || cust.GetCreditLimit() <= 0 {
		return nil
	}
	outstanding, err := s.receivableRepo.OutstandingByCustomer(
		ctx, so.GetCustomerCode(), fmt.Sprintf(soApprovalBizRef, so.GetId()))
	if err != nil {
		return err
	}
	if outstanding+so.GetTotalAmount() > cust.GetCreditLimit() {
		return salesV1.ErrorConflict(
			"信用额度不足：客户 %s 额度 %d 分，现有应收 %d 分 + 本单 %d 分超出",
			so.GetCustomerCode(), cust.GetCreditLimit(), outstanding, so.GetTotalAmount())
	}
	return nil
}
