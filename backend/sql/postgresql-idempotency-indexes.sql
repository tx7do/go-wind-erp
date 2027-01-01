-- 采购/销售审批自动联动防重：PostgreSQL 条件唯一索引（partial unique index）
-- 用途：作为应用层事务内 EXISTS 查重之外的数据库层最终兜底，防止多实例并发
--       直接写下游表时产生重复应付单、应收单或采购入库拣货单。
-- 注意：本脚本为增量 DDL，可重复执行；执行前请先排查历史脏数据。

-- 1. 应付单：同一租户同一来源采购单引用（非空且未取消/未软删）唯一
CREATE UNIQUE INDEX IF NOT EXISTS uk_fin_payables_tenant_po_ref_active
    ON fin_payables (tenant_id, po_ref)
    WHERE po_ref IS NOT NULL
      AND po_ref <> ''
      AND status <> 'CANCELLED'
      AND deleted_at IS NULL;

-- 2. 应收单：同一租户同一来源销售单引用（非空且未取消/未软删）唯一
CREATE UNIQUE INDEX IF NOT EXISTS uk_fin_receivables_tenant_so_ref_active
    ON fin_receivables (tenant_id, so_ref)
    WHERE so_ref IS NOT NULL
      AND so_ref <> ''
      AND status <> 'CANCELLED'
      AND deleted_at IS NULL;

-- 3. 入库拣货单：同一租户同一采购单（purchase_order_id > 0 且未软删）只允许一张 INCOMING 拣货单
CREATE UNIQUE INDEX IF NOT EXISTS uk_inv_stock_pickings_tenant_po_incoming
    ON inv_stock_pickings (tenant_id, purchase_order_id)
    WHERE purchase_order_id > 0
      AND picking_type = 'INCOMING'
      AND deleted_at IS NULL;
