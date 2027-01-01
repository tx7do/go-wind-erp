-- 采购/销售审批自动联动防重：MySQL 8.0 虚拟生成列 + 唯一索引
-- 用途：作为应用层事务内 EXISTS 查重之外的数据库层最终兜底，防止多实例并发
--       直接写下游表时产生重复应付单、应收单或采购入库拣货单。
-- 原理：MySQL 唯一索引允许多个 NULL，通过虚拟生成列仅对“有效且未软删”的自动来源
--       记录产出非 NULL 键，其余（手工单、已取消、已软删）产出 NULL 从而不冲突。
-- 注意：执行前请先排查历史脏数据；若表已包含同名列/索引，请跳过对应语句。

-- 1. 应付单：同一租户同一来源采购单引用（非空且未取消/未软删）唯一
ALTER TABLE fin_payables
    ADD COLUMN active_po_ref VARCHAR(255)
        GENERATED ALWAYS AS (
            CASE
                WHEN po_ref IS NOT NULL
                 AND po_ref <> ''
                 AND status <> 'CANCELLED'
                 AND deleted_at IS NULL
                THEN po_ref
                ELSE NULL
            END
        ) VIRTUAL,
    ADD UNIQUE INDEX uk_fin_payables_tenant_po_ref_active (tenant_id, active_po_ref);

-- 2. 应收单：同一租户同一来源销售单引用（非空且未取消/未软删）唯一
ALTER TABLE fin_receivables
    ADD COLUMN active_so_ref VARCHAR(255)
        GENERATED ALWAYS AS (
            CASE
                WHEN so_ref IS NOT NULL
                 AND so_ref <> ''
                 AND status <> 'CANCELLED'
                 AND deleted_at IS NULL
                THEN so_ref
                ELSE NULL
            END
        ) VIRTUAL,
    ADD UNIQUE INDEX uk_fin_receivables_tenant_so_ref_active (tenant_id, active_so_ref);

-- 3. 入库拣货单：同一租户同一采购单（purchase_order_id > 0 且未软删）只允许一张 INCOMING 拣货单
ALTER TABLE inv_stock_pickings
    ADD COLUMN active_po_incoming_id BIGINT
        GENERATED ALWAYS AS (
            CASE
                WHEN purchase_order_id > 0
                 AND picking_type = 'INCOMING'
                 AND deleted_at IS NULL
                THEN purchase_order_id
                ELSE NULL
            END
        ) VIRTUAL,
    ADD UNIQUE INDEX uk_inv_stock_pickings_tenant_po_incoming (tenant_id, active_po_incoming_id);
