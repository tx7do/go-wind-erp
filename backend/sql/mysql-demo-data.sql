-- Description: 初始化测试数据（租户/用户/组织架构/字典/站内信分类 + ERP 演示数据）- MySQL版
-- 要求 MySQL 8.0+（utf8mb4 / JSON）。
--
-- 本文件与 postgresql-demo-data.sql 内容逐段镜像（同结构、同数据，仅方言不同），
-- 修改任一文件时必须同步另一个文件。
--
-- 执行语义（与 PG 版一致）：面向全新库一次性执行。sys_tenants / sys_users /
-- sys_user_credentials 为无守卫的显式主键 INSERT，重复执行会主键冲突；
-- 清单内其余表会被本文件自动 TRUNCATE 后重灌。
--
-- 与 PG 版的方言差异：
-- 1. PG 的 SELECT setval(...) 重置序列：MySQL 中显式指定 id 的 INSERT 会自动推进
--    AUTO_INCREMENT 计数器，无需等价操作（MySQL 也不支持带子查询的
--    ALTER TABLE ... AUTO_INCREMENT 语句）。
-- 2. PG 的 TRUNCATE ... CASCADE 会连带清空子表（sys_dict_entry_i18n）；
--    MySQL 关闭外键检查后 TRUNCATE 不会级联，必须显式清空子表。
-- 3. MySQL 的 TRUNCATE 是 DDL，隐式提交且不可回滚，故先于事务执行；
--    INSERT 部分仍在事务内。
-- 4. 时间运算：now() - interval '9 days' → DATE_SUB(NOW(), INTERVAL 9 DAY)；
--    usage 为 MySQL 保留字，列名需反引号。

SET FOREIGN_KEY_CHECKS = 0;

-- 一次性清理相关表并重置自增（与 PG 版同一张表清单，外加 i18n 子表，见头部说明）。
-- 注意：与 PG 版一致，不清空 sys_tenants / sys_users / sys_user_credentials /
-- sys_roles 等应用初始化数据（角色/权限绑定用 WHERE NOT EXISTS 幂等保护，
-- 依赖服务启动时系统初始化创建的模板角色与权限码）。
TRUNCATE TABLE sys_org_units;
TRUNCATE TABLE sys_positions;
TRUNCATE TABLE sys_tasks;
TRUNCATE TABLE sys_login_policies;
TRUNCATE TABLE sys_dict_types;
TRUNCATE TABLE sys_dict_entries;
TRUNCATE TABLE sys_dict_entry_i18n;
TRUNCATE TABLE internal_message_categories;
TRUNCATE TABLE inv_warehouses;
TRUNCATE TABLE inv_stock_locations;
TRUNCATE TABLE inv_stock_quants;
TRUNCATE TABLE inv_stock_pickings;
TRUNCATE TABLE inv_stock_moves;
TRUNCATE TABLE inv_stock_move_lines;
TRUNCATE TABLE prd_products;
TRUNCATE TABLE pur_suppliers;
TRUNCATE TABLE pur_purchase_orders;
TRUNCATE TABLE pur_purchase_order_items;
TRUNCATE TABLE fin_payables;
TRUNCATE TABLE fin_payments;
TRUNCATE TABLE apr_approval_requests;

START TRANSACTION;

-- ----------------------------
-- 插入 sys_tenants 租户
-- ----------------------------
INSERT INTO sys_tenants(id, name, code, type, audit_status, status, admin_user_id, created_at)
VALUES (1, '测试租户', 'super', 'PAID', 'APPROVED', 'ON', 2, NOW());

-- ----------------------------
-- 插入 sys_users 租户管理员用户
-- ----------------------------
INSERT INTO sys_users (id, tenant_id, username, nickname, realname, email, gender, created_at)
VALUES
    -- 2. 租户管理员（TENANT_ADMIN）
    (2, 1, 'tenant_admin', '租户管理', '张管理员', 'tenant@company.com', 'MALE', NOW());

-- ----------------------------
-- 插入 sys_user_credentials 用户凭证（密码统一为admin，哈希值与原admin一致，方便测试）
-- ----------------------------
INSERT INTO sys_user_credentials (tenant_id, user_id, identity_type, identifier, credential_type, credential, status,
                                  is_primary, created_at)
VALUES
    -- 租户管理员（对应users表id=2，tenant_id=1）
    (1, 2, 'USERNAME', 'tenant_admin', 'PASSWORD_HASH', '$2a$10$yajZDX20Y40FkG0Bu4N19eXNqRizez/S9fK63.JxGkfLq.RoNKR/a', 'ENABLED', true, NOW()),
    (1, 2, 'EMAIL', 'tenant@company.com', 'PASSWORD_HASH', '$2a$10$yajZDX20Y40FkG0Bu4N19eXNqRizez/S9fK63.JxGkfLq.RoNKR/a', 'ENABLED', false, NOW());

-- ----------------------------
-- 插入租户管理员角色（从模板克隆到租户，对齐 CreateTenantWithAdminUser 流程）
--
-- 模板角色（code='template:tenant:manager'，tenant_id=0）由服务启动时的系统初始化创建。
-- ent privacy 租户过滤要求权限记录必须带租户维度：租户管理员必须持有克隆出的
-- 租户角色（tenant_id=1）及其权限记录，直接绑定模板角色会因 tenant_id 不匹配
-- 查不到任何权限码（accessCodes 为空 → 前端路由全部被过滤 → 无菜单）。
-- 角色按 code 查找引用，权限按 code 关联，不依赖系统初始化的自增 ID。
-- ----------------------------
INSERT INTO sys_roles (tenant_id, name, code, type, is_protected, sort_order, status, description, created_at)
SELECT 1, '租户管理员', 'tenant:manager', 'TENANT', true, 2, 'ON',
       '租户管理员角色，拥有租户内所有功能的操作权限', NOW()
WHERE NOT EXISTS (SELECT 1 FROM sys_roles WHERE tenant_id = 1 AND code = 'tenant:manager');

INSERT INTO sys_role_metadata (tenant_id, role_id, is_template, template_version, sync_policy, scope, custom_overrides, created_at)
SELECT 1, r.id, false, 1, 'AUTO', 'TENANT', '{}', NOW()
FROM sys_roles r
WHERE r.tenant_id = 1 AND r.code = 'tenant:manager'
  AND NOT EXISTS (SELECT 1 FROM sys_role_metadata m WHERE m.role_id = r.id);

INSERT INTO sys_role_permissions (tenant_id, role_id, permission_id, effect, priority, status, created_at)
SELECT 1, r.id, p.id, 'ALLOW', 0, 'ON', NOW()
FROM sys_roles r
JOIN sys_permissions p ON p.code IN ('sys:access_backend', 'sys:tenant_manager')
WHERE r.tenant_id = 1 AND r.code = 'tenant:manager'
  AND NOT EXISTS (
      SELECT 1 FROM sys_role_permissions rp
      WHERE rp.role_id = r.id AND rp.permission_id = p.id
  );

INSERT INTO sys_user_roles (tenant_id, user_id, role_id, is_primary, status, assigned_at, created_at)
SELECT 1, 2, r.id, true, 'ACTIVE', NOW(), NOW()
FROM sys_roles r
WHERE r.tenant_id = 1 AND r.code = 'tenant:manager'
  AND NOT EXISTS (
      SELECT 1 FROM sys_user_roles ur
      WHERE ur.user_id = 2 AND ur.role_id = r.id
  );

-- ----------------------------
-- 插入 sys_org_units 组织架构单元
-- ----------------------------
INSERT INTO sys_org_units (id, tenant_id, parent_id, type, name, code, description, path, sort_order, leader_id, status, created_at)
VALUES
    (1, 1, NULL, 'COMPANY', 'XX集团总部', 'HEADQUARTERS', '集团核心管理机构，统筹全集团战略规划、业务管控及资源调配', '/1', 1, 1, 'ON', NOW()),
    (2, 1, 1, 'DIVISION', '技术部', 'TECH', '负责集团整体技术架构规划、研发管理、系统运维及技术创新', '/1/2', 2, 5, 'ON', NOW()),
    (3, 1, 1, 'DIVISION', '财务部', 'FIN', '负责集团财务核算、资金管理、税务筹划、预算编制及财务风控', '/1/3', 3, 8, 'ON', NOW()),
    (4, 1, 1, 'DIVISION', '人事部', 'HR', '负责人力资源规划、招聘配置、薪酬绩效、员工培训及组织发展', '/1/4', 4, 9, 'ON', NOW()),
    (5, 1, 2, 'DEPARTMENT', '研发一部', 'DEV-1', '聚焦新能源领域产品研发、技术迭代及核心模块开发', '/1/2/5', 1, 6, 'ON', NOW()),
    (6, 1, 1, 'REGION', '华北大区', 'NORTH', '负责华北区域市场运营、客户维护、销售管理及本地化服务落地', '/1/6', 3, 12, 'ON', NOW()),
    (7, 1, 1, 'SUBSIDIARY', '广州分公司', 'GZ', '负责华南区域（广州及周边）业务拓展、客户服务及本地化运营', '/1/7', 5, 2, 'ON', NOW()),
    (8, 1, 1, 'SUBSIDIARY', '深圳子公司', 'SZ', '负责深圳区域市场开拓、科技创新业务落地及高端客户对接', '/1/8', 6, 4, 'ON', NOW()),
    (9, 1, 1, 'DIVISION', '销售部', 'SALES', '统筹集团整体销售策略制定、销售团队管理及业绩目标达成', '/1/9', 7, 16, 'ON', NOW()),
    (10, 1, 9, 'DEPARTMENT', '海外事业部', 'INTL', '负责海外市场拓展、国际客户合作、跨境业务管理及本地化运营', '/1/9/10', 1, 17, 'ON', NOW()),
    (11, 1, 10, 'TEAM', '海外销售组', 'INTL-SALES-1', '具体执行海外市场销售任务，跟进客户需求及订单落地', '/1/9/10/11', 1, 18, 'ON', NOW()),
    (12, 1, 5, 'PROJECT', '新能源项目组', 'NEO-PROJ', '专项负责新能源项目的研发、落地、运营及成果转化', '/1/2/5/12', 1, 6, 'ON', NOW()),
    (13, 1, 1, 'COMMITTEE', '审计委员会', 'AUDIT', '独立开展集团内部审计、风控检查、合规监督及问题整改跟进', '/1/13', 8, 12, 'ON', NOW()),
    (14, 1, 1, 'DEPARTMENT', '客服部', 'CS', '负责全集团客户咨询、投诉处理、售后服务及客户满意度提升', '/1/14', 9, 11, 'ON', NOW()),
    (15, 1, 14, 'TEAM', '客服一组', 'CS-1', '承接华南区域客户服务、售后问题处理及客户关系维护', '/1/14/15', 1, 20, 'ON', NOW());

-- ----------------------------
-- 插入 sys_positions 岗位数据
-- ----------------------------
INSERT INTO sys_positions (id, tenant_id, type, name, code, org_unit_id, reports_to_position_id, description, job_family, job_grade, level, headcount, is_key_position, status, sort_order, created_at)
VALUES
    (1, 1, 'LEADER', '技术总监', 'TECH-DIRECTOR-001', 2, NULL, '负责公司整体技术战略规划、团队管理及核心技术决策', 'TECH', 1, 1, 1, true, 'ON', 1, NOW()),
    (2, 1, 'MANAGER', '技术部经理', 'TECH-MANAGER-001', 2, 1, '负责技术部日常管理、项目排期及团队协作', 'TECH', 2, 2, 1, true, 'ON', 2, NOW()),
    (3, 1, 'MANAGER', '前端主管', 'TECH-FE-LEADER-001', 2, 2, '负责前端团队开发管理、技术方案评审及需求落地', 'TECH', 3, 3, 3, false, 'ON', 3, NOW()),
    (4, 1, 'MANAGER', '后端主管', 'TECH-BE-LEADER-001', 2, 2, '负责后端服务架构设计、数据库优化及接口开发管理', 'TECH', 4, 3, 3, false, 'ON', 4, NOW()),
    (5, 1, 'REGULAR', '前端开发专员', 'TECH-FE-DEV-001', 2, 3, '负责Web/移动端前端页面开发、交互实现及兼容性优化', 'TECH', 5, 4, 5, false, 'ON', 5, NOW()),
    (6, 1, 'REGULAR', '后端开发专员', 'TECH-BE-DEV-001', 2, 4, '负责后端接口开发、业务逻辑实现及系统稳定性维护', 'TECH', 6, 4, 5, false, 'ON', 6, NOW()),
    (7, 1, 'REGULAR', '测试工程师', 'TECH-TEST-001', 2, 2, '负责项目功能测试、性能测试及自动化测试脚本开发', 'TECH', 3, 4, 3, false, 'ON', 7, NOW()),
    (8, 1, 'LEADER', '人力总监', 'HR-DIRECTOR-001', 2, NULL, '负责人力资源战略规划、组织架构设计及人才梯队建设', 'HR', 1, 1, 1, true, 'ON', 1, NOW()),
    (9, 1, 'MANAGER', '招聘主管', 'HR-RECRUIT-LEADER-001', 2, 8, '负责公司各部门招聘需求对接、简历筛选及面试安排', 'HR', 2, 2, 1, false, 'ON', 2, NOW()),
    (10, 1, 'REGULAR', '薪酬绩效专员', 'HR-C&P-001', 2, 8, '负责员工薪酬核算、绩效考核制度落地及社保公积金管理', 'HR', 3, 2, 1, false, 'ON', 3, NOW()),
    (11, 1, 'REGULAR', 'HRBP', 'HR-BP-001', 2, 8, '对接业务部门，提供人力资源支持（入离职、员工关系等）', 'HR', 4, 2, 1, false, 'ON', 4, NOW()),
    (12, 1, 'LEADER', '财务总监', 'FIN-DIRECTOR-001', 2, NULL, '负责公司财务战略、预算管理及财务风险控制', 'FIN', 1, 1, 1, true, 'ON', 1, NOW()),
    (13, 1, 'MANAGER', '会计主管', 'FIN-ACCOUNT-LEADER-001', 2, 12, '负责账务处理、财务报表编制及税务申报管理', 'FIN', 2, 2, 1, false, 'ON', 2, NOW()),
    (14, 1, 'REGULAR', '出纳专员', 'FIN-CASHIER-001', 2, 13, '负责日常资金收付、银行对账及票据管理', 'FIN', 3, 3, 1, false, 'ON', 3, NOW()),
    (15, 1, 'REGULAR', '成本会计', 'FIN-COST-001', 2, 13, '负责成本核算、成本分析及成本控制方案制定', 'FIN', 4, 3, 1, false, 'ON', 4, NOW()),
    (16, 1, 'LEADER', '市场总监', 'MKT-DIRECTOR-001', 4, NULL, '负责市场战略规划、品牌建设及营销活动策划', 'MKT', 1, 1, 1, true, 'ON', 1, NOW()),
    (17, 1, 'MANAGER', '新媒体运营主管', 'MKT-NEWS-LEADER-001', 4, 16, '负责新媒体平台内容运营及用户增长', 'MKT', 2, 2, 1, false, 'ON', 2, NOW()),
    (18, 1, 'REGULAR', '活动策划专员', 'MKT-EVENT-001', 4, 16, '负责线下活动策划、执行及效果复盘', 'MKT', 3, 3, 1, false, 'ON', 3, NOW()),
    (19, 1, 'REGULAR', '市场调研专员', 'MKT-RESEARCH-001', 4, 16, '负责行业动态调研、竞品分析及市场趋势报告撰写', 'MKT', 4, 3, 1, false, 'ON', 4, NOW()),
    (20, 1, 'REGULAR', '行政助理', 'ADMIN-ASSIST-001', 2, 8, '负责办公用品采购、会议安排等行政工作（已合并至HRBP）', 'ADMIN', 5, 5, 1, false, 'OFF', 5, NOW());

-- ----------------------------
-- 插入 sys_tasks 调度任务
-- ----------------------------
INSERT INTO sys_tasks(type, type_name, task_payload, cron_spec, enable, created_at)
VALUES
    ('PERIODIC', 'backup', '{ "name": "test"}', '0 * * * *', true, NOW());

-- ----------------------------
-- 插入 sys_login_policies 登录策略
-- ----------------------------
INSERT INTO sys_login_policies(id, target_id, type, method, value, reason, created_at)
VALUES
    (1, 1, 'BLACKLIST', 'IP', '127.0.0.1', '无理由', NOW()),
    (2, 1, 'WHITELIST', 'MAC', '00:1B:44:11:3A:B7 ', '无理由', NOW());

-- ----------------------------
-- 插入 sys_dict_types 字典类型
-- ----------------------------
INSERT INTO sys_dict_types (
    id, type_code, type_name, sort_order, is_enabled, created_at, updated_at
) VALUES
      (1, 'USER_STATUS', '用户状态', 10, true, NOW(), NOW()),
      (2, 'DEVICE_TYPE', '设备类型', 20, true, NOW(), NOW()),
      (3, 'ORDER_STATUS', '订单状态', 30, true, NOW(), NOW()),
      (4, 'GENDER', '性别', 40, true, NOW(), NOW()),
      (5, 'PAYMENT_METHOD', '支付方式', 50, true, NOW(), NOW()),
      (6, 'APPROVAL_BIZ_TYPE', '审批业务类型', 60, true, NOW(), NOW());

-- ----------------------------
-- 插入 sys_dict_entries 字典条目（显示标签在 sys_dict_entry_i18n 子表）
-- ----------------------------
INSERT INTO sys_dict_entries (
    id, type_id, entry_value, numeric_value, sort_order, is_enabled, created_at, updated_at, tenant_id
) VALUES
      -- 用户状态
      (1, 1, 'NORMAL', 1, 1, true, NOW(), NOW(), 0),
      (2, 1, 'FROZEN', 2, 2, true, NOW(), NOW(), 0),
      (3, 1, 'CANCELED', 3, 3, true, NOW(), NOW(), 0),
      -- 设备类型
      (4, 2, 'TEMP_SENSOR', 101, 1, true, NOW(), NOW(), 0),
      (5, 2, 'CURRENT_METER', 102, 2, true, NOW(), NOW(), 0),
      (6, 2, 'GAS_DETECTOR', 103, 3, false, NOW(), NOW(), 0),
      -- 订单状态
      (7, 3, 'PENDING', 1, 1, true, NOW(), NOW(), 0),
      (8, 3, 'PAID', 2, 2, true, NOW(), NOW(), 0),
      (9, 3, 'SHIPPED', 3, 3, true, NOW(), NOW(), 0),
      (10, 3, 'COMPLETED', 4, 4, true, NOW(), NOW(), 0),
      (11, 3, 'CANCELED', 5, 5, true, NOW(), NOW(), 0),
      -- 性别
      (12, 4, 'MALE', 1, 1, true, NOW(), NOW(), 0),
      (13, 4, 'FEMALE', 2, 2, true, NOW(), NOW(), 0),
      (14, 4, 'UNKNOWN', 0, 3, true, NOW(), NOW(), 0),
      -- 支付方式
      (15, 5, 'ALIPAY', 1, 1, true, NOW(), NOW(), 0),
      (16, 5, 'WECHAT', 2, 2, true, NOW(), NOW(), 0),
      (17, 5, 'UNIONPAY', 3, 3, true, NOW(), NOW(), 0),
      (18, 5, 'CASH', 4, 4, false, NOW(), NOW(), 0),
      -- 审批业务类型（审批单 biz_type 的展示标签来源）
      (19, 6, 'PURCHASE_ORDER', 0, 1, true, NOW(), NOW(), 0),
      (20, 6, 'REPLENISHMENT', 0, 2, true, NOW(), NOW(), 0),
      (21, 6, 'PAYMENT', 0, 3, true, NOW(), NOW(), 0);

-- ----------------------------
-- 插入 sys_dict_entry_i18n 字典条目国际化
-- ----------------------------
INSERT INTO sys_dict_entry_i18n (
    entry_id, language_code, entry_label, description, sort_order, tenant_id, created_at, updated_at
) VALUES
      -- 用户状态
      (1, 'zh-CN', '正常', '用户可正常登录和操作', 1, 0, NOW(), NOW()),
      (2, 'zh-CN', '冻结', '因违规被临时冻结，需管理员解冻', 2, 0, NOW(), NOW()),
      (3, 'zh-CN', '注销', '用户主动注销，数据保留但不可登录', 3, 0, NOW(), NOW()),
      -- 设备类型
      (4, 'zh-CN', '温湿度传感器', '支持温度（-20~80℃）和湿度（0~100%RH）采集', 1, 0, NOW(), NOW()),
      (5, 'zh-CN', '电流仪表', '交流/直流电流测量，精度0.5级', 2, 0, NOW(), NOW()),
      (6, 'zh-CN', '气体探测器', '暂不支持，待硬件适配（2025Q4计划启用）', 3, 0, NOW(), NOW()),
      -- 订单状态
      (7, 'zh-CN', '待支付', '下单后未支付，超时自动取消', 1, 0, NOW(), NOW()),
      (8, 'zh-CN', '已支付', '支付成功，等待发货', 2, 0, NOW(), NOW()),
      (9, 'zh-CN', '已发货', '商品已出库，物流配送中', 3, 0, NOW(), NOW()),
      (10, 'zh-CN', '已完成', '用户确认收货，订单结束', 4, 0, NOW(), NOW()),
      (11, 'zh-CN', '已取消', '用户或系统取消订单', 5, 0, NOW(), NOW()),
      -- 性别
      (12, 'zh-CN', '男', '', 1, 0, NOW(), NOW()),
      (13, 'zh-CN', '女', '', 2, 0, NOW(), NOW()),
      (14, 'zh-CN', '未知', '用户未填写时默认值', 3, 0, NOW(), NOW()),
      -- 支付方式
      (15, 'zh-CN', '支付宝', '支持花呗、余额宝', 1, 0, NOW(), NOW()),
      (16, 'zh-CN', '微信支付', '需绑定微信', 2, 0, NOW(), NOW()),
      (17, 'zh-CN', '银联支付', '支持信用卡、储蓄卡', 3, 0, NOW(), NOW()),
      (18, 'zh-CN', '现金支付', '线下支付，已废弃（2025-01停用）', 4, 0, NOW(), NOW()),
      -- 审批业务类型
      (19, 'zh-CN', '采购订单', '采购单提交的审批请求', 1, 0, NOW(), NOW()),
      (20, 'zh-CN', '补货', '库存补货触发的审批请求', 2, 0, NOW(), NOW()),
      (21, 'zh-CN', '付款', '财务付款触发的审批请求', 3, 0, NOW(), NOW()),

      -- User Status
      (1, 'en-US', 'Normal', 'User can log in and operate normally', 1, 0, NOW(), NOW()),
      (2, 'en-US', 'Frozen', 'Temporarily frozen due to violation; requires admin to unfreeze', 2, 0, NOW(), NOW()),
      (3, 'en-US', 'Canceled', 'User voluntarily canceled; data retained but login disabled', 3, 0, NOW(), NOW()),

      -- Device Type
      (4, 'en-US', 'Temperature & Humidity Sensor', 'Supports temperature (-20~80°C) and humidity (0~100% RH) measurement', 1, 0, NOW(), NOW()),
      (5, 'en-US', 'Current Meter', 'Measures AC/DC current with 0.5-class accuracy', 2, 0, NOW(), NOW()),
      (6, 'en-US', 'Gas Detector', 'Not supported yet; hardware integration planned for Q4 2025', 3, 0, NOW(), NOW()),

      -- Order Status
      (7, 'en-US', 'Pending Payment', 'Order placed but not paid; auto-canceled if timeout', 1, 0, NOW(), NOW()),
      (8, 'en-US', 'Paid', 'Payment successful; awaiting shipment', 2, 0, NOW(), NOW()),
      (9, 'en-US', 'Shipped', 'Item has left warehouse; in transit', 3, 0, NOW(), NOW()),
      (10, 'en-US', 'Completed', 'User confirmed receipt; order closed', 4, 0, NOW(), NOW()),
      (11, 'en-US', 'Canceled', 'Order canceled by user or system', 5, 0, NOW(), NOW()),

      -- Gender
      (12, 'en-US', 'Male', '', 1, 0, NOW(), NOW()),
      (13, 'en-US', 'Female', '', 2, 0, NOW(), NOW()),
      (14, 'en-US', 'Unknown', 'Default value when user does not specify', 3, 0, NOW(), NOW()),

      -- Payment Method
      (15, 'en-US', 'Alipay', 'Supports Huabei and Yu’ebao', 1, 0, NOW(), NOW()),
      (16, 'en-US', 'WeChat Pay', 'Requires WeChat account binding', 2, 0, NOW(), NOW()),
      (17, 'en-US', 'UnionPay', 'Supports credit and debit cards', 3, 0, NOW(), NOW()),
      (18, 'en-US', 'Cash', 'Offline payment; deprecated as of Jan 2025', 4, 0, NOW(), NOW()),

      -- Approval Business Type
      (19, 'en-US', 'Purchase Order', 'Approval request submitted by a purchase order', 1, 0, NOW(), NOW()),
      (20, 'en-US', 'Replenishment', 'Approval request triggered by inventory replenishment', 2, 0, NOW(), NOW()),
      (21, 'en-US', 'Payment', 'Approval request triggered by finance payment', 3, 0, NOW(), NOW());

-- ----------------------------
-- 插入 internal_message_categories 站内信分类
-- ----------------------------
INSERT INTO internal_message_categories (id, code, name, remark, sort_order, is_enabled, created_at)
VALUES
    -- 订单相关分类（原主分类+子分类平级展示）
    (1, 'order', '订单通知', '包含订单支付、发货、退款等全流程通知', 1, true, NOW()),
    (101, 'order_paid', '支付成功', '订单支付完成时触发的通知', 2, true, NOW()),
    (102, 'order_unpaid', '支付超时', '订单未在规定时间内支付的提醒', 3, true, NOW()),
    (103, 'order_shipped', '已发货', '商家发货后通知用户', 4, true, NOW()),
    (104, 'order_refunded', '已退款', '订单退款流程完成的通知', 5, true, NOW()),

    -- 系统相关分类
    (2, 'system', '系统通知', '系统公告、维护提醒、版本更新等平台级通知', 6, true, NOW()),
    (201, 'system_announcement', '系统公告', '平台规则更新、重要通知等', 7, true, NOW()),
    (202, 'system_maintenance', '维护通知', '系统计划内维护的时间提醒', 8, true, NOW()),
    (203, 'system_upgrade', '版本更新', '客户端或功能升级的提示', 9, true, NOW()),

    -- 活动相关分类
    (3, 'activity', '活动通知', '营销活动报名、开始、结束等提醒', 10, true, NOW()),
    (301, 'activity_signup', '报名成功', '用户报名活动后确认通知', 11, true, NOW()),
    (302, 'activity_start', '活动开始', '活动即将开始的倒计时提醒', 12, true, NOW()),
    (303, 'activity_end', '活动结束', '活动结束及结果公示通知', 13, true, NOW()),

    -- 用户相关分类
    (4, 'user', '用户通知', '账号安全、信息变更、权限调整等个人相关通知', 14, true, NOW()),
    (401, 'user_login_abnormal', '异地登录', '账号在陌生设备登录的安全提醒', 15, true, NOW()),
    (402, 'user_profile_updated', '资料变更', '用户手机号、邮箱等信息修改后通知', 16, true, NOW()),
    (403, 'user_permission_changed', '权限变更', '账号角色或功能权限调整通知', 17, true, NOW());


-- ============================================================
-- ERP 演示数据（仓库/库位/库存/拣货/移动 + 采购/应付/付款/审批）
-- ============================================================
-- ----------------------------
-- inv_warehouses — 仓库（含收货库位软引用）
-- ----------------------------
INSERT INTO inv_warehouses (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, remark, tenant_id, code, name, location, enable, receiving_location_id) VALUES
    (1, NOW(), NULL, NULL, NULL, NULL, NULL, NULL, 1, 'WH-BJ', '北京中心仓', '北京市朝阳区', true, 1),
    (2, NOW(), NULL, NULL, NULL, NULL, NULL, NULL, 1, 'WH-SH', '上海区域仓', '上海市浦东新区', true, 2)
;
-- ----------------------------
-- inv_stock_locations — 库位（INTERNAL 仓库内 / SUPPLIER|CUSTOMER 租户级虚拟位置）
-- 注意：服务层 GetLocationID/GetSupplierLocationID/GetCustomerLocationID 均以
-- Only() 取唯一行（Odoo 式双轨库存边界）：每仓库仅一条 INTERNAL 接收位置
-- （仓库创建时自动生成），SUPPLIER/CUSTOMER 每租户各仅一条，不能多建。
-- ----------------------------
INSERT INTO inv_stock_locations (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, remark, tenant_id, name, parent_id, path, `usage`, warehouse_code) VALUES
    (1, NOW(), NULL, NULL, NULL, NULL, NULL, NULL, 1, '北京中心仓-收货暂存区', NULL, '/1/', 'INTERNAL', 'WH-BJ'),
    (2, NOW(), NULL, NULL, NULL, NULL, NULL, NULL, 1, '上海区域仓-收货暂存区', NULL, '/2/', 'INTERNAL', 'WH-SH'),
    (3, NOW(), NULL, NULL, NULL, NULL, NULL, NULL, 1, 'supplier location', NULL, '/3/', 'SUPPLIER', NULL),
    (4, NOW(), NULL, NULL, NULL, NULL, NULL, NULL, 1, 'customer location', NULL, '/4/', 'CUSTOMER', NULL),
    (5, NOW(), NULL, NULL, NULL, NULL, NULL, NULL, 1, 'inventory loss location', NULL, '/5/', 'INVENTORY_LOSS', NULL)
;
-- ----------------------------
-- inv_stock_quants — 库存量（按 库位×产品 唯一）
-- ----------------------------
INSERT INTO inv_stock_quants (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, remark, tenant_id, location_id, product_code, quantity) VALUES
    (1, DATE_SUB(NOW(), INTERVAL 9 DAY), NULL, NULL, NULL, NULL, NULL, NULL, 1, 1, 'SKU-A001', 1000),
    (2, DATE_SUB(NOW(), INTERVAL 30 DAY), NULL, NULL, NULL, NULL, NULL, NULL, 1, 2, 'SKU-A003', 50),
    (3, DATE_SUB(NOW(), INTERVAL 30 DAY), NULL, NULL, NULL, NULL, NULL, NULL, 1, 1, 'SKU-A002', 200)
;
-- ----------------------------
-- inv_stock_pickings — 拣货单（INCOMING 入库 / INTERNAL 调拨）
-- ----------------------------
INSERT INTO inv_stock_pickings (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, remark, tenant_id, picking_number, picking_type, source_location_id, destination_location_id, purchase_order_id, partner_code) VALUES
    (1, DATE_SUB(NOW(), INTERVAL 9 DAY), NULL, NULL, NULL, NULL, NULL, NULL, 1, 'PK-IN-2026-0001', 'INCOMING', 3, 1, 1, 'SUP-001'),
    (2, DATE_SUB(NOW(), INTERVAL 6 DAY), NULL, NULL, NULL, NULL, NULL, NULL, 1, 'PK-TR-2026-0002', 'INTERNAL', 1, 2, 0, NULL)
;
-- ----------------------------
-- inv_stock_moves — 库存移动计划（DONE/DRAFT 等多状态）
-- ----------------------------
INSERT INTO inv_stock_moves (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, remark, tenant_id, picking_id, product_code, source_location_id, destination_location_id, planned_quantity, state, purchase_order_item_id) VALUES
    (1, DATE_SUB(NOW(), INTERVAL 9 DAY), NULL, NULL, NULL, NULL, NULL, NULL, 1, 1, 'SKU-A001', 3, 1, 1000, 'DONE', 1),
    (2, DATE_SUB(NOW(), INTERVAL 6 DAY), NULL, NULL, NULL, NULL, NULL, NULL, 1, 2, 'SKU-A001', 1, 2, 1000, 'DRAFT', 0)
;
-- ----------------------------
-- inv_stock_move_lines — 库存移动执行记录（仅 DONE 移动有）
-- ----------------------------
INSERT INTO inv_stock_move_lines (id, created_at, created_by, updated_by, deleted_by, remark, tenant_id, move_id, picking_id, product_code, source_location_id, destination_location_id, executed_quantity) VALUES
    (1, DATE_SUB(NOW(), INTERVAL 9 DAY), NULL, NULL, NULL, NULL, 1, 1, 1, 'SKU-A001', 3, 1, 1000)
;
-- ----------------------------
-- prd_products — 产品（SKU）
-- ----------------------------
INSERT INTO prd_products (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, remark, tenant_id, code, name, spec, unit, enable) VALUES
    (1, NOW(), NULL, NULL, NULL, NULL, NULL, NULL, 1, 'SKU-A001', 'M8不锈钢内六角螺栓', 'M8×30mm', '个', true),
    (2, NOW(), NULL, NULL, NULL, NULL, NULL, NULL, 1, 'SKU-A002', '贴片电阻 10kΩ', '0805 1%精度', '个', true),
    (3, NOW(), NULL, NULL, NULL, NULL, NULL, NULL, 1, 'SKU-A003', 'PVC绝缘穿线管', 'DN20', '米', true)
;
-- ----------------------------
-- pur_suppliers — 供应商（含禁用）
-- ----------------------------
INSERT INTO pur_suppliers (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, remark, tenant_id, code, name, contact, phone, enable) VALUES
    (1, NOW(), NULL, NULL, NULL, NULL, NULL, NULL, 1, 'SUP-001', '华东五金供货商', '张铭', '13800000001', true),
    (2, NOW(), NULL, NULL, NULL, NULL, NULL, NULL, 1, 'SUP-002', '南方电子元件厂', '李锐', '13800000002', true),
    (3, NOW(), NULL, NULL, NULL, NULL, NULL, NULL, 1, 'SUP-003', '北方建材批发站', '王磊', '13800000003', false)
;
-- ----------------------------
-- pur_purchase_orders — 采购单（多状态）
-- ----------------------------
INSERT INTO pur_purchase_orders (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, remark, tenant_id, po_number, supplier_code, status, total_amount, warehouse_code) VALUES
    (1, DATE_SUB(NOW(), INTERVAL 10 DAY), NULL, NULL, NULL, NULL, NULL, NULL, 1, 'PO-2026-0001', 'SUP-001', 'APPROVED', 5000, 'WH-BJ'),
    (2, DATE_SUB(NOW(), INTERVAL 8 DAY), NULL, NULL, NULL, NULL, NULL, NULL, 1, 'PO-2026-0002', 'SUP-002', 'DRAFT', 1000, 'WH-SH'),
    (3, DATE_SUB(NOW(), INTERVAL 15 DAY), NULL, NULL, NULL, NULL, NULL, NULL, 1, 'PO-2026-0003', 'SUP-001', 'CANCELLED', 300, 'WH-BJ'),
    (4, DATE_SUB(NOW(), INTERVAL 2 DAY), NULL, NULL, NULL, NULL, NULL, NULL, 1, 'PO-2026-0004', 'SUP-002', 'SUBMITTED', 1600, 'WH-SH')
;
-- ----------------------------
-- pur_purchase_order_items — 采购单明细
-- ----------------------------
INSERT INTO pur_purchase_order_items (id, created_at, remark, tenant_id, po_id, sku_code, quantity, unit_price, amount, received_quantity) VALUES
    (1, DATE_SUB(NOW(), INTERVAL 10 DAY), NULL, 1, 1, 'SKU-A001', 1000, 5, 5000, 1000),
    (2, DATE_SUB(NOW(), INTERVAL 8 DAY), NULL, 1, 2, 'SKU-A002', 500, 2, 1000, 0),
    (3, DATE_SUB(NOW(), INTERVAL 15 DAY), NULL, 1, 3, 'SKU-A003', 100, 3, 300, 0),
    (4, DATE_SUB(NOW(), INTERVAL 2 DAY), NULL, 1, 4, 'SKU-A002', 800, 2, 1600, 0)
;
-- ----------------------------
-- fin_payables — 应付单（PENDING/SETTLED/CANCELLED）
-- ----------------------------
INSERT INTO fin_payables (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, remark, tenant_id, payable_number, po_ref, supplier_code, amount, paid_amount, due_date, status) VALUES
    (1, DATE_SUB(NOW(), INTERVAL 9 DAY), NULL, NULL, NULL, NULL, NULL, NULL, 1, 'AP-2026-0001', 'PO-2026-0001', 'SUP-001', 5000, 0, DATE_ADD(NOW(), INTERVAL 30 DAY), 'PENDING'),
    (2, DATE_SUB(NOW(), INTERVAL 40 DAY), NULL, NULL, NULL, NULL, NULL, NULL, 1, 'AP-2026-0002', 'PO-2025-8812', 'SUP-002', 1000, 1000, DATE_SUB(NOW(), INTERVAL 5 DAY), 'SETTLED'),
    (3, DATE_SUB(NOW(), INTERVAL 15 DAY), NULL, NULL, NULL, NULL, NULL, NULL, 1, 'AP-2026-0003', 'PO-2026-0003', 'SUP-001', 300, 0, DATE_ADD(NOW(), INTERVAL 15 DAY), 'CANCELLED')
;
-- ----------------------------
-- fin_payments — 付款（APPLIED/PENDING/REJECTED）
-- ----------------------------
INSERT INTO fin_payments (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, remark, tenant_id, payment_number, payable_id, amount, method, status) VALUES
    (1, DATE_SUB(NOW(), INTERVAL 38 DAY), NULL, NULL, NULL, NULL, NULL, NULL, 1, 'PAY-2026-0001', 2, 1000, 'BANK_TRANSFER', 'APPLIED'),
    (2, DATE_SUB(NOW(), INTERVAL 1 DAY), NULL, NULL, NULL, NULL, NULL, NULL, 1, 'PAY-2026-0002', 1, 2000, 'BANK_TRANSFER', 'PENDING'),
    (3, DATE_SUB(NOW(), INTERVAL 3 DAY), NULL, NULL, NULL, NULL, NULL, NULL, 1, 'PAY-2026-0003', 1, 500, 'CHECK', 'REJECTED')
;
-- ----------------------------
-- apr_approval_requests — 审批请求（APPROVED/PENDING/REJECTED）
-- ----------------------------
INSERT INTO apr_approval_requests (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, remark, tenant_id, title, biz_type, biz_ref, summary, status, applicant_id, approver_id, comment) VALUES
    (1, DATE_SUB(NOW(), INTERVAL 10 DAY), NULL, NULL, NULL, NULL, NULL, NULL, 1, '采购单 PO-2026-0001 审批', 'PURCHASE_ORDER', 'PO-2026-0001', '向 SUP-001 采购 M8 不锈钢内六角螺栓 1000 件，金额 50.00 元', 'APPROVED', 2, 2, '金额在授权范围内，同意'),
    (2, DATE_SUB(NOW(), INTERVAL 2 DAY), NULL, NULL, NULL, NULL, NULL, NULL, 1, '采购单 PO-2026-0004 审批', 'PURCHASE_ORDER', 'PO-2026-0004', '向 SUP-002 采购贴片电阻 800 件，金额 16.00 元', 'PENDING', 2, NULL, ''),
    (3, DATE_SUB(NOW(), INTERVAL 20 DAY), NULL, NULL, NULL, NULL, NULL, NULL, 1, '采购单 PO-2026-9999 审批', 'PURCHASE_ORDER', 'PO-2026-9999', '大额紧急采购申请', 'REJECTED', 2, 2, '超出单笔采购限额，需总监复核后重新提交')
;

COMMIT;
SET FOREIGN_KEY_CHECKS = 1;


-- ============================================================================
-- Auto-completed missing table demo data (36 tables)
-- Idempotent: safe to re-run
-- ============================================================================


-- Table: apr_approval_flow_steps (6 rows)
INSERT IGNORE INTO `apr_approval_flow_steps` (`id`, `created_at`, `tenant_id`, `flow_id`, `seq`, `name`, `role_code`) VALUES (1, '2026-12-02T08:34:49.188749+00:00', 1, 1, 1, '部门经理审批', 'tenant:manager');
INSERT IGNORE INTO `apr_approval_flow_steps` (`id`, `created_at`, `tenant_id`, `flow_id`, `seq`, `name`, `role_code`) VALUES (2, '2026-12-02T08:34:49.188749+00:00', 1, 2, 1, '部门经理审批', 'tenant:manager');
INSERT IGNORE INTO `apr_approval_flow_steps` (`id`, `created_at`, `tenant_id`, `flow_id`, `seq`, `name`, `role_code`) VALUES (3, '2026-12-02T08:34:49.188749+00:00', 1, 2, 2, '财务总监会签', 'tenant:manager');
INSERT IGNORE INTO `apr_approval_flow_steps` (`id`, `created_at`, `tenant_id`, `flow_id`, `seq`, `name`, `role_code`) VALUES (4, '2026-12-02T08:34:49.188749+00:00', 1, 3, 1, '部门经理审批', 'tenant:manager');
INSERT IGNORE INTO `apr_approval_flow_steps` (`id`, `created_at`, `tenant_id`, `flow_id`, `seq`, `name`, `role_code`) VALUES (5, '2026-12-02T08:34:49.188749+00:00', 1, 3, 2, '财务总监会签', 'tenant:manager');
INSERT IGNORE INTO `apr_approval_flow_steps` (`id`, `created_at`, `tenant_id`, `flow_id`, `seq`, `name`, `role_code`) VALUES (6, '2026-12-02T08:34:49.188749+00:00', 1, 4, 1, '仓储经理审批', 'tenant:manager');

-- Table: apr_approval_flows (4 rows)
INSERT IGNORE INTO `apr_approval_flows` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `biz_type`, `name`, `status`) VALUES (1, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, '1 万元（含）以下单级审批', 1, 'PURCHASE_ORDER', '采购订单审批（≤1万）', 'ON');
INSERT IGNORE INTO `apr_approval_flows` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `biz_type`, `name`, `status`) VALUES (2, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, '1 万元以上两级会签', 1, 'PURCHASE_ORDER', '采购订单审批（>1万）', 'ON');
INSERT IGNORE INTO `apr_approval_flows` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `biz_type`, `name`, `status`) VALUES (3, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, '费用报销两级审批', 1, 'EXPENSE_CLAIM', '费用报销审批', 'ON');
INSERT IGNORE INTO `apr_approval_flows` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `biz_type`, `name`, `status`) VALUES (4, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, '盘点差异审批', 1, 'STOCK_COUNT', '盘点单审批', 'ON');

-- Table: files (3 rows)
INSERT IGNORE INTO `files` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `provider`, `bucket_name`, `file_directory`, `file_guid`, `save_file_name`, `file_name`, `extension`, `size`, `size_format`, `link_url`, `content_hash`) VALUES (1, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, '报销发票扫描件', 1, 'MINIO', 'erp', 'invoice/2026/11', 'f-0001', 'EC-2026-0002-invoice.pdf', '办公用品发票.pdf', 'pdf', 245760, '240 KB', 'http://127.0.0.1:9000/erp/invoice/2026/11/f-0001.pdf', NULL);
INSERT IGNORE INTO `files` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `provider`, `bucket_name`, `file_directory`, `file_guid`, `save_file_name`, `file_name`, `extension`, `size`, `size_format`, `link_url`, `content_hash`) VALUES (2, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, '采购合同扫描件', 1, 'MINIO', 'erp', 'contract/2026/11', 'f-0002', 'PO-2026-0001-contract.pdf', '华东五金采购合同.pdf', 'pdf', 1048576, '1.0 MB', 'http://127.0.0.1:9000/erp/contract/2026/11/f-0002.pdf', NULL);
INSERT IGNORE INTO `files` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `provider`, `bucket_name`, `file_directory`, `file_guid`, `save_file_name`, `file_name`, `extension`, `size`, `size_format`, `link_url`, `content_hash`) VALUES (3, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, '出口销售合同扫描件', 1, 'MINIO', 'erp', 'contract/2026/11', 'f-0003', 'SO-2026-0003-contract.pdf', '传感器套件出口合同.pdf', 'pdf', 838860, '819 KB', 'http://127.0.0.1:9000/erp/contract/2026/11/f-0003.pdf', NULL);

-- Table: fin_accounts (15 rows)
INSERT IGNORE INTO `fin_accounts` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `code`, `name`, `category`, `balance_direction`) VALUES (1, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, NULL, 1, '1001', '库存现金', 'ASSET', 'DEBIT');
INSERT IGNORE INTO `fin_accounts` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `code`, `name`, `category`, `balance_direction`) VALUES (2, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, NULL, 1, '1002', '银行存款', 'ASSET', 'DEBIT');
INSERT IGNORE INTO `fin_accounts` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `code`, `name`, `category`, `balance_direction`) VALUES (3, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, NULL, 1, '1012', '其他货币资金', 'ASSET', 'DEBIT');
INSERT IGNORE INTO `fin_accounts` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `code`, `name`, `category`, `balance_direction`) VALUES (4, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, NULL, 1, '1122', '应收账款', 'ASSET', 'DEBIT');
INSERT IGNORE INTO `fin_accounts` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `code`, `name`, `category`, `balance_direction`) VALUES (5, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, NULL, 1, '1121', '应收票据', 'ASSET', 'DEBIT');
INSERT IGNORE INTO `fin_accounts` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `code`, `name`, `category`, `balance_direction`) VALUES (6, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, NULL, 1, '1123', '预付账款', 'ASSET', 'DEBIT');
INSERT IGNORE INTO `fin_accounts` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `code`, `name`, `category`, `balance_direction`) VALUES (7, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, NULL, 1, '1231', '其他应收款', 'ASSET', 'DEBIT');
INSERT IGNORE INTO `fin_accounts` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `code`, `name`, `category`, `balance_direction`) VALUES (8, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, NULL, 1, '1403', '原材料', 'ASSET', 'DEBIT');
INSERT IGNORE INTO `fin_accounts` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `code`, `name`, `category`, `balance_direction`) VALUES (9, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, NULL, 1, '1405', '库存商品', 'ASSET', 'DEBIT');
INSERT IGNORE INTO `fin_accounts` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `code`, `name`, `category`, `balance_direction`) VALUES (10, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, NULL, 1, '1408', '委托加工物资', 'ASSET', 'DEBIT');
INSERT IGNORE INTO `fin_accounts` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `code`, `name`, `category`, `balance_direction`) VALUES (11, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, NULL, 1, '1601', '固定资产', 'ASSET', 'DEBIT');
INSERT IGNORE INTO `fin_accounts` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `code`, `name`, `category`, `balance_direction`) VALUES (12, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, NULL, 1, '1602', '累计折旧', 'ASSET', 'CREDIT');
INSERT IGNORE INTO `fin_accounts` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `code`, `name`, `category`, `balance_direction`) VALUES (13, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, NULL, 1, '1701', '无形资产', 'ASSET', 'DEBIT');
INSERT IGNORE INTO `fin_accounts` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `code`, `name`, `category`, `balance_direction`) VALUES (14, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, NULL, 1, '1901', '待处理财产损溢', 'ASSET', 'DEBIT');
INSERT IGNORE INTO `fin_accounts` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `code`, `name`, `category`, `balance_direction`) VALUES (15, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, NULL, 1, '2202', '应付账款', 'LIABILITY', 'CREDIT');

-- Table: fin_journal_entries (8 rows)
INSERT IGNORE INTO `fin_journal_entries` (`id`, `created_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `entry_number`, `summary`, `biz_ref`, `entry_date`) VALUES (1, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, 1, 'JE-2026-0001', '销售出库确认收入', 'SALES_ORDER:1', '2026-12-01T10:00:00+00:00');
INSERT IGNORE INTO `fin_journal_entries` (`id`, `created_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `entry_number`, `summary`, `biz_ref`, `entry_date`) VALUES (2, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, 1, 'JE-2026-0002', '采购入库暂估应付', 'PURCHASE_ORDER:1', '2026-11-10T10:00:00+00:00');
INSERT IGNORE INTO `fin_journal_entries` (`id`, `created_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `entry_number`, `summary`, `biz_ref`, `entry_date`) VALUES (3, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, 1, 'JE-2026-0003', '支付办公费用', 'BANK_STATEMENT:1', '2026-11-15T10:00:00+00:00');
INSERT IGNORE INTO `fin_journal_entries` (`id`, `created_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `entry_number`, `summary`, `biz_ref`, `entry_date`) VALUES (4, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, 1, 'JE-2026-0004', '结转销售成本', 'SALES_ORDER:1', '2026-12-01T10:00:00+00:00');
INSERT IGNORE INTO `fin_journal_entries` (`id`, `created_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `entry_number`, `summary`, `biz_ref`, `entry_date`) VALUES (5, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, 1, 'JE-2026-0005', '费用报销 EC-2026-0001 批准过账', 'EXPENSE_CLAIM:1', '2026-11-22T10:00:00+00:00');
INSERT IGNORE INTO `fin_journal_entries` (`id`, `created_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `entry_number`, `summary`, `biz_ref`, `entry_date`) VALUES (6, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, 1, 'JE-2026-0006', '费用报销 EC-2026-0002 批准过账', 'EXPENSE_CLAIM:2', '2026-11-25T10:00:00+00:00');
INSERT IGNORE INTO `fin_journal_entries` (`id`, `created_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `entry_number`, `summary`, `biz_ref`, `entry_date`) VALUES (7, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, 1, 'JE-2026-0007', '费用报销 EC-2026-0002 付款', 'EXPENSE_CLAIM:2', '2026-11-26T10:00:00+00:00');
INSERT IGNORE INTO `fin_journal_entries` (`id`, `created_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `entry_number`, `summary`, `biz_ref`, `entry_date`) VALUES (8, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, 1, 'JE-2026-0008', '2026年11月固定资产折旧', 'ASSET_DEP:2026-11', '2026-11-30T20:00:00+00:00');

-- Table: fin_journal_lines (15 rows)
INSERT IGNORE INTO `fin_journal_lines` (`id`, `created_at`, `tenant_id`, `entry_id`, `account_code`, `summary`, `debit`, `credit`) VALUES (1, '2026-12-02T08:34:49.188749+00:00', 1, 1, '1122', '应收客户货款', 113000, 0);
INSERT IGNORE INTO `fin_journal_lines` (`id`, `created_at`, `tenant_id`, `entry_id`, `account_code`, `summary`, `debit`, `credit`) VALUES (2, '2026-12-02T08:34:49.188749+00:00', 1, 1, '6001', '销售收入', 0, 100000);
INSERT IGNORE INTO `fin_journal_lines` (`id`, `created_at`, `tenant_id`, `entry_id`, `account_code`, `summary`, `debit`, `credit`) VALUES (3, '2026-12-02T08:34:49.188749+00:00', 1, 1, '2221', '销项税额', 0, 13000);
INSERT IGNORE INTO `fin_journal_lines` (`id`, `created_at`, `tenant_id`, `entry_id`, `account_code`, `summary`, `debit`, `credit`) VALUES (4, '2026-12-02T08:34:49.188749+00:00', 1, 2, '1405', '采购入库', 50000, 0);
INSERT IGNORE INTO `fin_journal_lines` (`id`, `created_at`, `tenant_id`, `entry_id`, `account_code`, `summary`, `debit`, `credit`) VALUES (5, '2026-12-02T08:34:49.188749+00:00', 1, 2, '2202', '暂估应付', 0, 50000);
INSERT IGNORE INTO `fin_journal_lines` (`id`, `created_at`, `tenant_id`, `entry_id`, `account_code`, `summary`, `debit`, `credit`) VALUES (6, '2026-12-02T08:34:49.188749+00:00', 1, 3, '6602', '办公费', 15000, 0);
INSERT IGNORE INTO `fin_journal_lines` (`id`, `created_at`, `tenant_id`, `entry_id`, `account_code`, `summary`, `debit`, `credit`) VALUES (7, '2026-12-02T08:34:49.188749+00:00', 1, 3, '1002', '银行付款', 0, 15000);
INSERT IGNORE INTO `fin_journal_lines` (`id`, `created_at`, `tenant_id`, `entry_id`, `account_code`, `summary`, `debit`, `credit`) VALUES (8, '2026-12-02T08:34:49.188749+00:00', 1, 4, '6401', '销售成本', 60000, 0);
INSERT IGNORE INTO `fin_journal_lines` (`id`, `created_at`, `tenant_id`, `entry_id`, `account_code`, `summary`, `debit`, `credit`) VALUES (9, '2026-12-02T08:34:49.188749+00:00', 1, 4, '1405', '库存商品结转', 0, 60000);
INSERT IGNORE INTO `fin_journal_lines` (`id`, `created_at`, `tenant_id`, `entry_id`, `account_code`, `summary`, `debit`, `credit`) VALUES (10, '2026-12-02T08:34:49.188749+00:00', 1, 5, '6602', '差旅及业务招待费', 255000, 0);
INSERT IGNORE INTO `fin_journal_lines` (`id`, `created_at`, `tenant_id`, `entry_id`, `account_code`, `summary`, `debit`, `credit`) VALUES (11, '2026-12-02T08:34:49.188749+00:00', 1, 5, '2221', '进项税额', 3000, 0);
INSERT IGNORE INTO `fin_journal_lines` (`id`, `created_at`, `tenant_id`, `entry_id`, `account_code`, `summary`, `debit`, `credit`) VALUES (12, '2026-12-02T08:34:49.188749+00:00', 1, 5, '2241', '应付报销款', 0, 258000);
INSERT IGNORE INTO `fin_journal_lines` (`id`, `created_at`, `tenant_id`, `entry_id`, `account_code`, `summary`, `debit`, `credit`) VALUES (13, '2026-12-02T08:34:49.188749+00:00', 1, 6, '6602', '办公用品费', 100000, 0);
INSERT IGNORE INTO `fin_journal_lines` (`id`, `created_at`, `tenant_id`, `entry_id`, `account_code`, `summary`, `debit`, `credit`) VALUES (14, '2026-12-02T08:34:49.188749+00:00', 1, 6, '2221', '进项税额', 13000, 0);
INSERT IGNORE INTO `fin_journal_lines` (`id`, `created_at`, `tenant_id`, `entry_id`, `account_code`, `summary`, `debit`, `credit`) VALUES (15, '2026-12-02T08:34:49.188749+00:00', 1, 6, '2241', '应付报销款', 0, 113000);

-- Table: fin_receipts (4 rows)
INSERT IGNORE INTO `fin_receipts` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `receipt_number`, `receivable_id`, `amount`, `method`, `status`) VALUES (1, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, '银行转账，已对账', 1, 'RC-2026-0001', 1, 113000, 'BANK_TRANSFER', 'APPLIED');
INSERT IGNORE INTO `fin_receipts` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `receipt_number`, `receivable_id`, `amount`, `method`, `status`) VALUES (2, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, '银行转账', 1, 'RC-2026-0002', 2, 50000, 'BANK_TRANSFER', 'APPLIED');
INSERT IGNORE INTO `fin_receipts` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `receipt_number`, `receivable_id`, `amount`, `method`, `status`) VALUES (3, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, '银行转账', 1, 'RC-2026-0003', 3, 30000, 'BANK_TRANSFER', 'APPLIED');
INSERT IGNORE INTO `fin_receipts` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `receipt_number`, `receivable_id`, `amount`, `method`, `status`) VALUES (4, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, '历史订单回款，已对账', 1, 'RC-2026-0004', 4, 50000, 'BANK_TRANSFER', 'APPLIED');

-- Table: fin_receivables (5 rows)
INSERT IGNORE INTO `fin_receivables` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `receivable_number`, `so_ref`, `customer_code`, `amount`, `paid_amount`, `due_date`, `status`) VALUES (1, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, '部分回款，逾期账龄演示', 1, 'AR-2026-0001', 'SO-2026-0001', 'CUS-001', 226000, 113000, '2026-11-20T00:00:00+00:00', 'PENDING');
INSERT IGNORE INTO `fin_receivables` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `receivable_number`, `so_ref`, `customer_code`, `amount`, `paid_amount`, `due_date`, `status`) VALUES (2, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, '已全额回款', 1, 'AR-2026-0002', 'SO-2026-0002', 'CUS-002', 50000, 50000, '2026-12-20T00:00:00+00:00', 'SETTLED');
INSERT IGNORE INTO `fin_receivables` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `receivable_number`, `so_ref`, `customer_code`, `amount`, `paid_amount`, `due_date`, `status`) VALUES (3, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, '已全额回款', 1, 'AR-2026-0003', 'SO-2026-0004', 'CUS-003', 30000, 30000, '2026-11-10T00:00:00+00:00', 'SETTLED');
INSERT IGNORE INTO `fin_receivables` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `receivable_number`, `so_ref`, `customer_code`, `amount`, `paid_amount`, `due_date`, `status`) VALUES (4, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, '历史订单已结清', 1, 'AR-2026-0004', 'SO-2025-0088', 'CUS-001', 50000, 50000, '2026-10-01T00:00:00+00:00', 'SETTLED');
INSERT IGNORE INTO `fin_receivables` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `receivable_number`, `so_ref`, `customer_code`, `amount`, `paid_amount`, `due_date`, `status`) VALUES (5, '2026-12-02T10:20:46.495109+00:00', NULL, NULL, NULL, NULL, NULL, '美元销售应收，期末重估演示', 1, 'AR-2026-0005', 'SO-2026-0003', 'CUS-004', 1360000, 0, '2026-12-20T00:00:00+00:00', 'PENDING');

-- Table: internal_message_recipients (3 rows)
INSERT IGNORE INTO `internal_message_recipients` (`id`, `created_at`, `updated_at`, `deleted_at`, `tenant_id`, `message_id`, `recipient_user_id`, `status`, `received_at`, `read_at`) VALUES (1, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, 1, 1, 2, 'READ', '2026-11-30T10:00:00+00:00', '2026-11-30T11:00:00+00:00');
INSERT IGNORE INTO `internal_message_recipients` (`id`, `created_at`, `updated_at`, `deleted_at`, `tenant_id`, `message_id`, `recipient_user_id`, `status`, `received_at`, `read_at`) VALUES (2, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, 1, 1, 3, 'SENT', '2026-11-30T10:00:00+00:00', NULL);
INSERT IGNORE INTO `internal_message_recipients` (`id`, `created_at`, `updated_at`, `deleted_at`, `tenant_id`, `message_id`, `recipient_user_id`, `status`, `received_at`, `read_at`) VALUES (3, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, 1, 2, 2, 'RECEIVED', '2026-12-01T09:00:00+00:00', NULL);

-- Table: internal_messages (2 rows)
INSERT IGNORE INTO `internal_messages` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `title`, `content`, `sender_id`, `category_id`, `status`, `type`) VALUES (1, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, 1, '采购订单 PO-2026-0001 审批通过', '采购订单 PO-2026-0001 已审批通过，可安排收货。', 2, 201, 'PUBLISHED', 'NOTIFICATION');
INSERT IGNORE INTO `internal_messages` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `title`, `content`, `sender_id`, `category_id`, `status`, `type`) VALUES (2, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, 1, '应付账款 AP-2026-0001 即将到期', '应付账款 AP-2026-0001 将于 30 天后到期，请及时安排付款。', 2, 2, 'PUBLISHED', 'NOTIFICATION');

-- Table: inv_stock_lots (4 rows)
INSERT IGNORE INTO `inv_stock_lots` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `sku_code`, `name`, `expiry_date`) VALUES (1, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, '首批 PVC 穿线管，临期', 1, 'SKU-A003', 'LOT-PVC-2026A', '2026-12-05T00:00:00+00:00');
INSERT IGNORE INTO `inv_stock_lots` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `sku_code`, `name`, `expiry_date`) VALUES (2, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, '第二批，30 天内到期', 1, 'SKU-A003', 'LOT-PVC-2026B', '2026-12-20T00:00:00+00:00');
INSERT IGNORE INTO `inv_stock_lots` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `sku_code`, `name`, `expiry_date`) VALUES (3, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, '效期正常', 1, 'SKU-A003', 'LOT-PVC-2027A', '2027-06-30T00:00:00+00:00');
INSERT IGNORE INTO `inv_stock_lots` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `sku_code`, `name`, `expiry_date`) VALUES (4, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, '紧固件批次', 1, 'SKU-A001', 'LOT-BOLT-2026A', '2027-03-31T00:00:00+00:00');

-- Table: sal_customers (4 rows)
INSERT IGNORE INTO `sal_customers` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `code`, `name`, `contact`, `phone`, `credit_limit`, `enable`) VALUES (1, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, NULL, 1, 'CUS-001', '深圳华强电子有限公司', '陈伟', '0755-88886666', 50000000, 1);
INSERT IGNORE INTO `sal_customers` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `code`, `name`, `contact`, `phone`, `credit_limit`, `enable`) VALUES (2, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, NULL, 1, 'CUS-002', '上海精工制造股份有限公司', '李娜', '021-66668888', 30000000, 1);
INSERT IGNORE INTO `sal_customers` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `code`, `name`, `contact`, `phone`, `credit_limit`, `enable`) VALUES (3, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, NULL, 1, 'CUS-003', '广州新能源科技有限公司', '王强', '020-12345678', 20000000, 1);
INSERT IGNORE INTO `sal_customers` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `code`, `name`, `contact`, `phone`, `credit_limit`, `enable`) VALUES (4, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, NULL, 1, 'CUS-004', '香港恒通贸易有限公司', '陈美玲', '+852-98765432', 10000000, 1);

-- Table: sal_sales_order_items (6 rows)
INSERT IGNORE INTO `sal_sales_order_items` (`id`, `created_at`, `remark`, `tenant_id`, `so_id`, `sku_code`, `quantity`, `unit_price`, `amount`, `fulfilled_quantity`) VALUES (1, '2026-12-02T08:34:49.188749+00:00', NULL, 1, 1, 'SKU-A001', 1000, 120, 120000, 1000);
INSERT IGNORE INTO `sal_sales_order_items` (`id`, `created_at`, `remark`, `tenant_id`, `so_id`, `sku_code`, `quantity`, `unit_price`, `amount`, `fulfilled_quantity`) VALUES (2, '2026-12-02T08:34:49.188749+00:00', NULL, 1, 1, 'SKU-A002', 2000, 50, 100000, 2000);
INSERT IGNORE INTO `sal_sales_order_items` (`id`, `created_at`, `remark`, `tenant_id`, `so_id`, `sku_code`, `quantity`, `unit_price`, `amount`, `fulfilled_quantity`) VALUES (3, '2026-12-02T08:34:49.188749+00:00', NULL, 1, 1, 'SKU-A003', 200, 30, 6000, 200);
INSERT IGNORE INTO `sal_sales_order_items` (`id`, `created_at`, `remark`, `tenant_id`, `so_id`, `sku_code`, `quantity`, `unit_price`, `amount`, `fulfilled_quantity`) VALUES (4, '2026-12-02T08:34:49.188749+00:00', NULL, 1, 2, 'SKU-A002', 1000, 50, 50000, 1000);
INSERT IGNORE INTO `sal_sales_order_items` (`id`, `created_at`, `remark`, `tenant_id`, `so_id`, `sku_code`, `quantity`, `unit_price`, `amount`, `fulfilled_quantity`) VALUES (5, '2026-12-02T08:34:49.188749+00:00', NULL, 1, 3, 'FG-SENSOR-KIT', 20, 68000, 1360000, 20);
INSERT IGNORE INTO `sal_sales_order_items` (`id`, `created_at`, `remark`, `tenant_id`, `so_id`, `sku_code`, `quantity`, `unit_price`, `amount`, `fulfilled_quantity`) VALUES (6, '2026-12-02T08:34:49.188749+00:00', NULL, 1, 4, 'SKU-A003', 1000, 30, 30000, 1000);

-- Table: sal_sales_orders (4 rows)
INSERT IGNORE INTO `sal_sales_orders` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `so_number`, `customer_code`, `status`, `total_amount`, `warehouse_code`) VALUES (1, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, '年度框架订单首批', 1, 'SO-2026-0001', 'CUS-001', 'APPROVED', 226000, 'WH-BJ');
INSERT IGNORE INTO `sal_sales_orders` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `so_number`, `customer_code`, `status`, `total_amount`, `warehouse_code`) VALUES (2, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, '电子元件季度订单', 1, 'SO-2026-0002', 'CUS-002', 'APPROVED', 50000, 'WH-SH');
INSERT IGNORE INTO `sal_sales_orders` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `so_number`, `customer_code`, `status`, `total_amount`, `warehouse_code`) VALUES (3, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, '出口订单，美元计价', 1, 'SO-2026-0003', 'CUS-004', 'APPROVED', 1360000, 'WH-BJ');
INSERT IGNORE INTO `sal_sales_orders` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `so_number`, `customer_code`, `status`, `total_amount`, `warehouse_code`) VALUES (4, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, '穿线管补充订单', 1, 'SO-2026-0004', 'CUS-003', 'APPROVED', 30000, 'WH-SH');

-- Table: sub_plans (3 rows)
INSERT IGNORE INTO `sub_plans` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `sort_order`, `status`, `code`, `name`, `description`, `price_cents`, `max_users`, `max_orders_monthly`) VALUES (1, NULL, NULL, NULL, NULL, NULL, NULL, NULL, 0, 1, 'ON', 'FREE', '免费版', '适合刚起步的小团队：3 个用户、每月 100 张单据，永久免费', 0, 3, 100);
INSERT IGNORE INTO `sub_plans` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `sort_order`, `status`, `code`, `name`, `description`, `price_cents`, `max_users`, `max_orders_monthly`) VALUES (2, NULL, NULL, NULL, NULL, NULL, NULL, NULL, 0, 2, 'ON', 'STANDARD', '标准版', '成长型团队：10 个用户、每月 5000 张单据，¥99/月', 9900, 10, 5000);
INSERT IGNORE INTO `sub_plans` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `sort_order`, `status`, `code`, `name`, `description`, `price_cents`, `max_users`, `max_orders_monthly`) VALUES (3, NULL, NULL, NULL, NULL, NULL, NULL, NULL, 0, 3, 'ON', 'PRO', '专业版', '不限用户、不限单量，¥299/月', 29900, 0, 0);

-- Table: sub_subscriptions (1 rows)
INSERT IGNORE INTO `sub_subscriptions` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `tenant_id`, `plan_code`, `period_start`, `period_end`, `status`) VALUES (1, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, '标准版年度订阅', 1, 'STANDARD', '2026-01-01T00:00:00+00:00', '2027-01-01T00:00:00+00:00', 'ACTIVE');

-- Table: sys_api_audit_logs (3 rows)
INSERT IGNORE INTO `sys_api_audit_logs` (`id`, `created_at`, `tenant_id`, `user_id`, `username`, `ip_address`, `geo_location`, `device_info`, `referer`, `app_version`, `http_method`, `path`, `request_uri`, `api_module`, `api_operation`, `api_description`, `request_id`, `trace_id`, `span_id`, `latency_ms`, `success`, `status_code`, `reason`, `request_header`, `request_body`, `response`, `log_hash`, `signature`) VALUES (1, '2026-10-31T00:12:44.657954+00:00', 0, 1, 'admin', '::1', '{"isp": "", "city": "局域网", "province": "局域网", "country_code": "局域网"}', '{"os_name": "Windows", "platform": "DesktopWindows", "client_id": "", "os_version": "10.0", "user_agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) ZCode/3.17.1 Chrome/152.0.7977.130 Electron/44.7.0 Safari/537.36", "client_name": "PC", "device_type": 1, "browser_name": "ZCode", "browser_version": "3.17.1"}', 'http://localhost:5666/', NULL, 'GET', '/admin/v1/me', '/admin/v1/me', NULL, '/admin.service.v1.UserProfileService/GetUser', NULL, '00aa2726-6dfc-4367-8352-113a9d9f3e0c', NULL, NULL, 1, 0, 401, 'UNAUTHORIZED', NULL, '', NULL, '65640fab6b1df7644eca25eb083f9c0be1c221fa20d7991a001cc5c96c621c7c', '\\x304402201f6c5d38f19b107aa5b8ba02e45bee85f6754880571b5b3297a9ccb6751e93380220170f73f98e58322c66a047e4e260ece1af66b6677173ecb6fdc3d82927653a59');
INSERT IGNORE INTO `sys_api_audit_logs` (`id`, `created_at`, `tenant_id`, `user_id`, `username`, `ip_address`, `geo_location`, `device_info`, `referer`, `app_version`, `http_method`, `path`, `request_uri`, `api_module`, `api_operation`, `api_description`, `request_id`, `trace_id`, `span_id`, `latency_ms`, `success`, `status_code`, `reason`, `request_header`, `request_body`, `response`, `log_hash`, `signature`) VALUES (2, '2026-10-31T00:12:44.664528+00:00', 0, 1, 'admin', '::1', '{"isp": "", "city": "局域网", "province": "局域网", "country_code": "局域网"}', '{"os_name": "Windows", "platform": "DesktopWindows", "client_id": "", "os_version": "10.0", "user_agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) ZCode/3.17.1 Chrome/152.0.7977.130 Electron/44.7.0 Safari/537.36", "client_name": "PC", "device_type": 1, "browser_name": "ZCode", "browser_version": "3.17.1"}', 'http://localhost:5666/', NULL, 'GET', '/admin/v1/perm-codes', '/admin/v1/perm-codes', NULL, '/admin.service.v1.AdminPortalService/GetMyPermissionCode', NULL, '19e7b9d0-3ed1-490d-8e72-8d5e59dfae9d', NULL, NULL, 9, 0, 401, 'UNAUTHORIZED', NULL, '', NULL, 'bbc29cb30d510e17e8d0f72104dba88e5526b810d70c9c15ad8743a347b062a4', '\\x304502203faca852deb196e53b56d36b0c6dbd112357e3d67315382e146966d36b9272890221008e27dd258c01f5f3ba150bf76969d4a5da78331ba49cb779493d719a73c754c5');
INSERT IGNORE INTO `sys_api_audit_logs` (`id`, `created_at`, `tenant_id`, `user_id`, `username`, `ip_address`, `geo_location`, `device_info`, `referer`, `app_version`, `http_method`, `path`, `request_uri`, `api_module`, `api_operation`, `api_description`, `request_id`, `trace_id`, `span_id`, `latency_ms`, `success`, `status_code`, `reason`, `request_header`, `request_body`, `response`, `log_hash`, `signature`) VALUES (3, '2026-10-31T00:12:44.686539+00:00', 0, 1, 'admin', '::1', '{"isp": "", "city": "局域网", "province": "局域网", "country_code": "局域网"}', '{"os_name": "Windows", "platform": "DesktopWindows", "client_id": "", "os_version": "10.0", "user_agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) ZCode/3.17.1 Chrome/152.0.7977.130 Electron/44.7.0 Safari/537.36", "client_name": "PC", "device_type": 1, "browser_name": "ZCode", "browser_version": "3.17.1"}', 'http://localhost:5666/', NULL, 'POST', '/admin/v1/refresh-token', '/admin/v1/refresh-token', NULL, '/admin.service.v1.AuthenticationService/RefreshToken', NULL, '4f911ce3-c204-4297-a893-ac553758fb9c', NULL, NULL, 1, 0, 401, 'UNAUTHORIZED', NULL, '{"grant_type":"refresh_token","refresh_token":"tOsq390OV1erJP1Lk5KpHX74oXIsAngFKAh31nyb4-I"}', NULL, '40206404870e4258475706016e702581b4665db2d54899ab00e5690db50322f1', '\\x3044022050079c5ce9a68d95d73ab626c2fe41635cb251cb43f18f9ab6de538eca220c21022067a15a34cb672c86d76aa0bc10b94cdf7c9920f6a2ed6c79e250300376cf9313');

-- Table: sys_apis (25 rows)
INSERT IGNORE INTO `sys_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `status`, `tenant_id`, `description`, `module`, `module_description`, `operation`, `path`, `method`, `scope`) VALUES (1, '2026-10-31T00:07:50.635489+00:00', NULL, NULL, NULL, NULL, NULL, 'ON', 0, '查询字典类型详情', 'DictTypeService', '数据字典分类管理服务', 'DictTypeService_Get', '/admin/v1/dict/types/code/{code}', 'GET', 'ADMIN');
INSERT IGNORE INTO `sys_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `status`, `tenant_id`, `description`, `module`, `module_description`, `operation`, `path`, `method`, `scope`) VALUES (2, '2026-10-31T00:07:50.635489+00:00', NULL, NULL, NULL, NULL, NULL, 'ON', 0, '获取用户列表', 'UserService', '用户管理服务', 'UserService_List', '/admin/v1/users', 'GET', 'ADMIN');
INSERT IGNORE INTO `sys_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `status`, `tenant_id`, `description`, `module`, `module_description`, `operation`, `path`, `method`, `scope`) VALUES (3, '2026-10-31T00:07:50.635489+00:00', NULL, NULL, NULL, NULL, NULL, 'ON', 0, '创建用户', 'UserService', '用户管理服务', 'UserService_Create', '/admin/v1/users', 'POST', 'ADMIN');
INSERT IGNORE INTO `sys_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `status`, `tenant_id`, `description`, `module`, `module_description`, `operation`, `path`, `method`, `scope`) VALUES (4, '2026-10-31T00:07:50.635489+00:00', NULL, NULL, NULL, NULL, NULL, 'ON', 0, '查询菜单列表', 'MenuService', '后台菜单管理服务', 'MenuService_List', '/admin/v1/menus', 'GET', 'ADMIN');
INSERT IGNORE INTO `sys_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `status`, `tenant_id`, `description`, `module`, `module_description`, `operation`, `path`, `method`, `scope`) VALUES (5, '2026-10-31T00:07:50.635489+00:00', NULL, NULL, NULL, NULL, NULL, 'ON', 0, '创建菜单', 'MenuService', '后台菜单管理服务', 'MenuService_Create', '/admin/v1/menus', 'POST', 'ADMIN');
INSERT IGNORE INTO `sys_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `status`, `tenant_id`, `description`, `module`, `module_description`, `operation`, `path`, `method`, `scope`) VALUES (6, '2026-10-31T00:07:50.635489+00:00', NULL, NULL, NULL, NULL, NULL, 'ON', 0, '查询登录策略列表', 'LoginPolicyService', '登录策略管理服务', 'LoginPolicyService_List', '/admin/v1/login-policies', 'GET', 'ADMIN');
INSERT IGNORE INTO `sys_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `status`, `tenant_id`, `description`, `module`, `module_description`, `operation`, `path`, `method`, `scope`) VALUES (7, '2026-10-31T00:07:50.635489+00:00', NULL, NULL, NULL, NULL, NULL, 'ON', 0, '创建登录策略', 'LoginPolicyService', '登录策略管理服务', 'LoginPolicyService_Create', '/admin/v1/login-policies', 'POST', 'ADMIN');
INSERT IGNORE INTO `sys_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `status`, `tenant_id`, `description`, `module`, `module_description`, `operation`, `path`, `method`, `scope`) VALUES (8, '2026-10-31T00:07:50.635489+00:00', NULL, NULL, NULL, NULL, NULL, 'ON', 0, '查询库存量详情', 'StockQuantService', '库存量服务（只读）', 'StockQuantService_Get', '/admin/v1/stock-quants/{id}', 'GET', 'ADMIN');
INSERT IGNORE INTO `sys_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `status`, `tenant_id`, `description`, `module`, `module_description`, `operation`, `path`, `method`, `scope`) VALUES (9, '2026-10-31T00:07:50.635489+00:00', NULL, NULL, NULL, NULL, NULL, 'ON', 0, '查询路由数据', 'ApiService', 'API资源管理服务', 'ApiService_GetWalkRouteData', '/admin/v1/apis/walk-route', 'GET', 'ADMIN');
INSERT IGNORE INTO `sys_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `status`, `tenant_id`, `description`, `module`, `module_description`, `operation`, `path`, `method`, `scope`) VALUES (10, '2026-10-31T00:07:50.635489+00:00', NULL, NULL, NULL, NULL, NULL, 'ON', 0, '删除供应商', 'SupplierService', '供应商管理服务', 'SupplierService_Delete', '/admin/v1/suppliers/{id}', 'DELETE', 'ADMIN');
INSERT IGNORE INTO `sys_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `status`, `tenant_id`, `description`, `module`, `module_description`, `operation`, `path`, `method`, `scope`) VALUES (11, '2026-10-31T00:07:50.635489+00:00', NULL, NULL, NULL, NULL, NULL, 'ON', 0, '查询供应商详情', 'SupplierService', '供应商管理服务', 'SupplierService_Get', '/admin/v1/suppliers/{id}', 'GET', 'ADMIN');
INSERT IGNORE INTO `sys_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `status`, `tenant_id`, `description`, `module`, `module_description`, `operation`, `path`, `method`, `scope`) VALUES (12, '2026-10-31T00:07:50.635489+00:00', NULL, NULL, NULL, NULL, NULL, 'ON', 0, '更新供应商', 'SupplierService', '供应商管理服务', 'SupplierService_Update', '/admin/v1/suppliers/{id}', 'PUT', 'ADMIN');
INSERT IGNORE INTO `sys_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `status`, `tenant_id`, `description`, `module`, `module_description`, `operation`, `path`, `method`, `scope`) VALUES (13, '2026-10-31T00:07:50.635489+00:00', NULL, NULL, NULL, NULL, NULL, 'ON', 0, '删除字典类型', 'DictTypeService', '数据字典分类管理服务', 'DictTypeService_Delete', '/admin/v1/dict/types', 'DELETE', 'ADMIN');
INSERT IGNORE INTO `sys_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `status`, `tenant_id`, `description`, `module`, `module_description`, `operation`, `path`, `method`, `scope`) VALUES (14, '2026-10-31T00:07:50.635489+00:00', NULL, NULL, NULL, NULL, NULL, 'ON', 0, '分页查询字典类型列表', 'DictTypeService', '数据字典分类管理服务', 'DictTypeService_List', '/admin/v1/dict/types', 'GET', 'ADMIN');
INSERT IGNORE INTO `sys_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `status`, `tenant_id`, `description`, `module`, `module_description`, `operation`, `path`, `method`, `scope`) VALUES (15, '2026-10-31T00:07:50.635489+00:00', NULL, NULL, NULL, NULL, NULL, 'ON', 0, '创建字典类型', 'DictTypeService', '数据字典分类管理服务', 'DictTypeService_Create', '/admin/v1/dict/types', 'POST', 'ADMIN');
INSERT IGNORE INTO `sys_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `status`, `tenant_id`, `description`, `module`, `module_description`, `operation`, `path`, `method`, `scope`) VALUES (16, '2026-10-31T00:07:50.635489+00:00', NULL, NULL, NULL, NULL, NULL, 'ON', 0, '删除登录策略', 'LoginPolicyService', '登录策略管理服务', 'LoginPolicyService_Delete', '/admin/v1/login-policies/{id}', 'DELETE', 'ADMIN');
INSERT IGNORE INTO `sys_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `status`, `tenant_id`, `description`, `module`, `module_description`, `operation`, `path`, `method`, `scope`) VALUES (17, '2026-10-31T00:07:50.635489+00:00', NULL, NULL, NULL, NULL, NULL, 'ON', 0, '查询登录策略详情', 'LoginPolicyService', '登录策略管理服务', 'LoginPolicyService_Get', '/admin/v1/login-policies/{id}', 'GET', 'ADMIN');
INSERT IGNORE INTO `sys_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `status`, `tenant_id`, `description`, `module`, `module_description`, `operation`, `path`, `method`, `scope`) VALUES (18, '2026-10-31T00:07:50.635489+00:00', NULL, NULL, NULL, NULL, NULL, 'ON', 0, '更新登录策略', 'LoginPolicyService', '登录策略管理服务', 'LoginPolicyService_Update', '/admin/v1/login-policies/{id}', 'PUT', 'ADMIN');
INSERT IGNORE INTO `sys_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `status`, `tenant_id`, `description`, `module`, `module_description`, `operation`, `path`, `method`, `scope`) VALUES (19, '2026-10-31T00:07:50.635489+00:00', NULL, NULL, NULL, NULL, NULL, 'ON', 0, '查询API资源详情', 'ApiService', 'API资源管理服务', 'ApiService_Get', '/admin/v1/apis/{id}', 'GET', 'ADMIN');
INSERT IGNORE INTO `sys_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `status`, `tenant_id`, `description`, `module`, `module_description`, `operation`, `path`, `method`, `scope`) VALUES (20, '2026-10-31T00:07:50.635489+00:00', NULL, NULL, NULL, NULL, NULL, 'ON', 0, '更新API资源', 'ApiService', 'API资源管理服务', 'ApiService_Update', '/admin/v1/apis/{id}', 'PUT', 'ADMIN');
INSERT IGNORE INTO `sys_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `status`, `tenant_id`, `description`, `module`, `module_description`, `operation`, `path`, `method`, `scope`) VALUES (21, '2026-10-31T00:07:50.635489+00:00', NULL, NULL, NULL, NULL, NULL, 'ON', 0, '删除API资源', 'ApiService', 'API资源管理服务', 'ApiService_Delete', '/admin/v1/apis/{id}', 'DELETE', 'ADMIN');
INSERT IGNORE INTO `sys_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `status`, `tenant_id`, `description`, `module`, `module_description`, `operation`, `path`, `method`, `scope`) VALUES (22, '2026-10-31T00:07:50.635489+00:00', NULL, NULL, NULL, NULL, NULL, 'ON', 0, '删除站内信消息', 'InternalMessageService', '站内信消息管理服务', 'InternalMessageService_DeleteMessage', '/admin/v1/internal-message/messages/{id}', 'DELETE', 'ADMIN');
INSERT IGNORE INTO `sys_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `status`, `tenant_id`, `description`, `module`, `module_description`, `operation`, `path`, `method`, `scope`) VALUES (23, '2026-10-31T00:07:50.635489+00:00', NULL, NULL, NULL, NULL, NULL, 'ON', 0, '查询站内信消息详情', 'InternalMessageService', '站内信消息管理服务', 'InternalMessageService_GetMessage', '/admin/v1/internal-message/messages/{id}', 'GET', 'ADMIN');
INSERT IGNORE INTO `sys_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `status`, `tenant_id`, `description`, `module`, `module_description`, `operation`, `path`, `method`, `scope`) VALUES (24, '2026-10-31T00:07:50.635489+00:00', NULL, NULL, NULL, NULL, NULL, 'ON', 0, '更新站内信消息', 'InternalMessageService', '站内信消息管理服务', 'InternalMessageService_UpdateMessage', '/admin/v1/internal-message/messages/{id}', 'PUT', 'ADMIN');
INSERT IGNORE INTO `sys_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `status`, `tenant_id`, `description`, `module`, `module_description`, `operation`, `path`, `method`, `scope`) VALUES (25, '2026-10-31T00:07:50.635489+00:00', NULL, NULL, NULL, NULL, NULL, 'ON', 0, '查询权限码列表', 'AdminPortalService', '后台前端初始化数据与配置服务', 'AdminPortalService_GetMyPermissionCode', '/admin/v1/perm-codes', 'GET', 'ADMIN');

-- Table: sys_data_access_audit_logs (2 rows)
INSERT IGNORE INTO `sys_data_access_audit_logs` (`id`, `created_at`, `tenant_id`, `user_id`, `username`, `ip_address`, `geo_location`, `device_info`, `request_id`, `trace_id`, `data_source`, `table_name`, `data_id`, `access_type`, `sql_digest`, `sql_text`, `affected_rows`, `latency_ms`, `success`, `sensitive_level`, `data_masked`, `masking_rules`, `business_purpose`, `data_category`, `db_user`, `log_hash`, `signature`) VALUES (1, '2026-12-02T08:34:49.188749+00:00', 1, 2, 'tenant_admin', '127.0.0.1', NULL, NULL, 'req-data-001', 'trace-data-001', 'postgres', 'sal_customers', '1', 'SELECT', 'digest-demo-001', 'SELECT * FROM sal_customers WHERE id = $1', 1, 8, 1, 'NORMAL', 0, NULL, '客户对账', 'MASTER_DATA', 'postgres', 'hash-data-001', NULL);
INSERT IGNORE INTO `sys_data_access_audit_logs` (`id`, `created_at`, `tenant_id`, `user_id`, `username`, `ip_address`, `geo_location`, `device_info`, `request_id`, `trace_id`, `data_source`, `table_name`, `data_id`, `access_type`, `sql_digest`, `sql_text`, `affected_rows`, `latency_ms`, `success`, `sensitive_level`, `data_masked`, `masking_rules`, `business_purpose`, `data_category`, `db_user`, `log_hash`, `signature`) VALUES (2, '2026-12-02T08:34:49.188749+00:00', 1, 3, 'zhangsan', '127.0.0.1', NULL, NULL, 'req-data-002', 'trace-data-002', 'postgres', 'fin_receivables', '1', 'SELECT', 'digest-demo-002', 'SELECT * FROM fin_receivables WHERE id = $1', 1, 6, 1, 'SENSITIVE', 1, 'phone:mask', '账龄分析', 'FINANCE', 'postgres', 'hash-data-002', NULL);

-- Table: sys_languages (7 rows)
INSERT IGNORE INTO `sys_languages` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `sort_order`, `is_enabled`, `language_code`, `language_name`, `native_name`, `is_default`) VALUES (1, '2026-10-31T00:07:49.419398+00:00', NULL, NULL, NULL, NULL, NULL, 0, 1, 'zh-CN', '中文（简体）', '简体中文', 1);
INSERT IGNORE INTO `sys_languages` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `sort_order`, `is_enabled`, `language_code`, `language_name`, `native_name`, `is_default`) VALUES (2, '2026-10-31T00:07:49.426409+00:00', NULL, NULL, NULL, NULL, NULL, 100, 1, 'zh-TW', '中文（繁体）', '繁體中文', 0);
INSERT IGNORE INTO `sys_languages` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `sort_order`, `is_enabled`, `language_code`, `language_name`, `native_name`, `is_default`) VALUES (3, '2026-10-31T00:07:49.431375+00:00', NULL, NULL, NULL, NULL, NULL, 1, 1, 'en-US', '英语', 'English', 0);
INSERT IGNORE INTO `sys_languages` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `sort_order`, `is_enabled`, `language_code`, `language_name`, `native_name`, `is_default`) VALUES (4, '2026-10-31T00:07:49.434565+00:00', NULL, NULL, NULL, NULL, NULL, 100, 1, 'ja-JP', '日语', '日本語', 0);
INSERT IGNORE INTO `sys_languages` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `sort_order`, `is_enabled`, `language_code`, `language_name`, `native_name`, `is_default`) VALUES (5, '2026-10-31T00:07:49.437855+00:00', NULL, NULL, NULL, NULL, NULL, 100, 1, 'ko-KR', '韩语', '한국어', 0);
INSERT IGNORE INTO `sys_languages` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `sort_order`, `is_enabled`, `language_code`, `language_name`, `native_name`, `is_default`) VALUES (6, '2026-10-31T00:07:49.441364+00:00', NULL, NULL, NULL, NULL, NULL, 100, 1, 'es-ES', '西班牙语', 'Español', 0);
INSERT IGNORE INTO `sys_languages` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `sort_order`, `is_enabled`, `language_code`, `language_name`, `native_name`, `is_default`) VALUES (7, '2026-10-31T00:07:49.444858+00:00', NULL, NULL, NULL, NULL, NULL, 100, 1, 'fr-FR', '法语', 'Français', 0);

-- Table: sys_login_audit_logs (3 rows)
INSERT IGNORE INTO `sys_login_audit_logs` (`id`, `created_at`, `tenant_id`, `user_id`, `username`, `ip_address`, `geo_location`, `session_id`, `device_info`, `request_id`, `trace_id`, `action_type`, `status`, `login_method`, `failure_reason`, `mfa_status`, `risk_score`, `risk_level`, `risk_factors`, `log_hash`, `signature`) VALUES (1, '2026-10-31T00:08:27.111332+00:00', 0, NULL, 'admin', '127.0.0.1', '{"isp": "", "city": "局域网", "province": "局域网", "country_code": "局域网"}', NULL, '{"os_name": "", "platform": "Other", "client_id": "", "os_version": "", "user_agent": "curl/8.21.0", "client_name": "", "device_type": 5, "browser_name": "curl", "browser_version": "8.21.0"}', '833426080b7f44f080107715d8a34b97', NULL, 'LOGIN', 'FAILED', NULL, 'BAD_REQUEST', NULL, 60, 'MEDIUM', '["FAILED_LOGIN", "INTERNAL_IP", "MEDIUM_RISK_SCORE", "NO_SESSION", "UNKNOWN_DEVICE", "UNKNOWN_USER"]', 'c38f6ac117fdb87d475398ee37bddb60351e0c93644a33865abddcfac2dd5c27', '\\x3045022076a10c9b283496bd483f94685dd304ce6b59fe1d27c6d1b4566634e09c2259e9022100bec313a46dd307e053d570dde44ee70dda0dfd80fac3fb7d7c3bce4a12a171b7');
INSERT IGNORE INTO `sys_login_audit_logs` (`id`, `created_at`, `tenant_id`, `user_id`, `username`, `ip_address`, `geo_location`, `session_id`, `device_info`, `request_id`, `trace_id`, `action_type`, `status`, `login_method`, `failure_reason`, `mfa_status`, `risk_score`, `risk_level`, `risk_factors`, `log_hash`, `signature`) VALUES (2, '2026-10-31T00:09:31.989384+00:00', 0, NULL, 'admin', '127.0.0.1', '{"isp": "", "city": "局域网", "province": "局域网", "country_code": "局域网"}', NULL, '{"os_name": "", "platform": "Other", "client_id": "", "os_version": "", "user_agent": "curl/8.21.0", "client_name": "", "device_type": 5, "browser_name": "curl", "browser_version": "8.21.0"}', '8c9e42327e7a458394e7046c2f1e43db', NULL, 'LOGIN', 'SUCCESS', NULL, '', NULL, 10, 'LOW', '["INTERNAL_IP", "LOW_RISK_SCORE", "NO_SESSION", "UNKNOWN_DEVICE", "UNKNOWN_USER"]', 'e41bbd0b7dd8678e578d19882d3d9a2263c7c9dffc70a65be561ae6793b4c786', '\\x30440220112fda00d22805eb70f06a71f9923c18cd6922684211ef7ed27978a92210eba2022065bdd8bc4cf7f7d423c4e74c3b7044fab712ebce5539d6746f1ac1f7e70a9d4d');
INSERT IGNORE INTO `sys_login_audit_logs` (`id`, `created_at`, `tenant_id`, `user_id`, `username`, `ip_address`, `geo_location`, `session_id`, `device_info`, `request_id`, `trace_id`, `action_type`, `status`, `login_method`, `failure_reason`, `mfa_status`, `risk_score`, `risk_level`, `risk_factors`, `log_hash`, `signature`) VALUES (3, '2026-10-31T00:12:48.053876+00:00', 0, NULL, 'admin', '::1', '{"isp": "", "city": "局域网", "province": "局域网", "country_code": "局域网"}', NULL, '{"os_name": "Windows", "platform": "DesktopWindows", "client_id": "", "os_version": "10.0", "user_agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) ZCode/3.17.1 Chrome/152.0.7977.130 Electron/44.7.0 Safari/537.36", "client_name": "PC", "device_type": 1, "browser_name": "ZCode", "browser_version": "3.17.1"}', 'e34af338-32af-4d20-a83d-68f885dc8b65', NULL, 'LOGIN', 'SUCCESS', NULL, '', NULL, 10, 'LOW', '["INTERNAL_IP", "LOW_RISK_SCORE", "NO_SESSION", "UNKNOWN_DEVICE", "UNKNOWN_USER"]', 'cedfc08bae753288489478cd22a98516664ec30e6b0551e7464d9b945e319d80', '\\x304502210084eb1bc0d7e77e4f7ef88d71d60e9df567d1a23fdb279484910abfc0c70e2d98022022b40ed35917ba49e3369512ee139c2a409cd9fec5e0fab55be2d6f8c521a261');

-- Table: sys_membership_org_units (3 rows)
INSERT IGNORE INTO `sys_membership_org_units` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `remark`, `membership_id`, `org_unit_id`, `position_id`, `role_id`, `start_at`, `end_at`, `assigned_at`, `assigned_by`, `is_primary`, `status`) VALUES (1, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, 1, '总部', 1, 1, 1, 7, '2026-01-01T00:00:00+00:00', NULL, '2026-01-01T00:00:00+00:00', 1, 1, 'ACTIVE');
INSERT IGNORE INTO `sys_membership_org_units` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `remark`, `membership_id`, `org_unit_id`, `position_id`, `role_id`, `start_at`, `end_at`, `assigned_at`, `assigned_by`, `is_primary`, `status`) VALUES (2, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, 1, '技术部', 2, 2, 2, 7, '2026-01-15T00:00:00+00:00', NULL, '2026-01-15T00:00:00+00:00', 2, 1, 'ACTIVE');
INSERT IGNORE INTO `sys_membership_org_units` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `remark`, `membership_id`, `org_unit_id`, `position_id`, `role_id`, `start_at`, `end_at`, `assigned_at`, `assigned_by`, `is_primary`, `status`) VALUES (3, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, 1, '财务部', 3, 3, 12, 7, '2026-02-01T00:00:00+00:00', NULL, '2026-02-01T00:00:00+00:00', 2, 1, 'ACTIVE');

-- Table: sys_membership_positions (3 rows)
INSERT IGNORE INTO `sys_membership_positions` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `remark`, `membership_id`, `position_id`, `is_primary`, `start_at`, `end_at`, `assigned_at`, `assigned_by`, `status`) VALUES (1, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, 1, NULL, 1, 1, 1, '2026-01-01T00:00:00+00:00', NULL, '2026-01-01T00:00:00+00:00', 1, 'ACTIVE');
INSERT IGNORE INTO `sys_membership_positions` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `remark`, `membership_id`, `position_id`, `is_primary`, `start_at`, `end_at`, `assigned_at`, `assigned_by`, `status`) VALUES (2, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, 1, NULL, 2, 2, 1, '2026-01-15T00:00:00+00:00', NULL, '2026-01-15T00:00:00+00:00', 2, 'ACTIVE');
INSERT IGNORE INTO `sys_membership_positions` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `remark`, `membership_id`, `position_id`, `is_primary`, `start_at`, `end_at`, `assigned_at`, `assigned_by`, `status`) VALUES (3, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, 1, NULL, 3, 12, 1, '2026-02-01T00:00:00+00:00', NULL, '2026-02-01T00:00:00+00:00', 2, 'ACTIVE');

-- Table: sys_membership_roles (3 rows)
INSERT IGNORE INTO `sys_membership_roles` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `membership_id`, `role_id`, `start_at`, `end_at`, `assigned_at`, `assigned_by`, `is_primary`, `status`) VALUES (1, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, 1, 1, 7, '2026-01-01T00:00:00+00:00', NULL, '2026-01-01T00:00:00+00:00', 1, 1, 'ACTIVE');
INSERT IGNORE INTO `sys_membership_roles` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `membership_id`, `role_id`, `start_at`, `end_at`, `assigned_at`, `assigned_by`, `is_primary`, `status`) VALUES (2, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, 1, 2, 7, '2026-01-15T00:00:00+00:00', NULL, '2026-01-15T00:00:00+00:00', 2, 1, 'ACTIVE');
INSERT IGNORE INTO `sys_membership_roles` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `membership_id`, `role_id`, `start_at`, `end_at`, `assigned_at`, `assigned_by`, `is_primary`, `status`) VALUES (3, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, 1, 3, 7, '2026-02-01T00:00:00+00:00', NULL, '2026-02-01T00:00:00+00:00', 2, 1, 'ACTIVE');

-- Table: sys_memberships (3 rows)
INSERT IGNORE INTO `sys_memberships` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `remark`, `user_id`, `org_unit_id`, `position_id`, `role_id`, `is_primary`, `start_at`, `end_at`, `assigned_at`, `assigned_by`, `joined_at`, `status`) VALUES (1, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, 1, '租户管理员', 2, 1, 1, 7, 1, '2026-01-01T00:00:00+00:00', NULL, '2026-01-01T00:00:00+00:00', 1, '2026-01-01T00:00:00+00:00', 'ACTIVE');
INSERT IGNORE INTO `sys_memberships` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `remark`, `user_id`, `org_unit_id`, `position_id`, `role_id`, `is_primary`, `start_at`, `end_at`, `assigned_at`, `assigned_by`, `joined_at`, `status`) VALUES (2, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, 1, '技术部经理', 3, 2, 2, 7, 1, '2026-01-15T00:00:00+00:00', NULL, '2026-01-15T00:00:00+00:00', 2, '2026-01-15T00:00:00+00:00', 'ACTIVE');
INSERT IGNORE INTO `sys_memberships` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `remark`, `user_id`, `org_unit_id`, `position_id`, `role_id`, `is_primary`, `start_at`, `end_at`, `assigned_at`, `assigned_by`, `joined_at`, `status`) VALUES (3, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, 1, '财务总监', 4, 3, 12, 7, 1, '2026-02-01T00:00:00+00:00', NULL, '2026-02-01T00:00:00+00:00', 2, '2026-02-01T00:00:00+00:00', 'ACTIVE');

-- Table: sys_menus (15 rows)
INSERT IGNORE INTO `sys_menus` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `status`, `tenant_id`, `type`, `path`, `redirect`, `alias`, `name`, `component`, `meta`, `parent_id`) VALUES (1, '2026-10-31T00:07:49.600115+00:00', NULL, NULL, NULL, NULL, NULL, NULL, 'ON', 0, 'CATALOG', '/dashboard', NULL, NULL, 'Dashboard', 'BasicLayout', '{"icon": "lucide:layout-dashboard", "order": -1, "title": "page.dashboard.title", "authority": ["sys:platform_admin", "sys:tenant_manager"]}', NULL);
INSERT IGNORE INTO `sys_menus` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `status`, `tenant_id`, `type`, `path`, `redirect`, `alias`, `name`, `component`, `meta`, `parent_id`) VALUES (2, '2026-10-31T00:07:49.611285+00:00', NULL, NULL, NULL, NULL, NULL, NULL, 'ON', 0, 'MENU', '/analytics', NULL, NULL, 'Analytics', 'dashboard/analytics/index.vue', '{"icon": "lucide:area-chart", "order": -1, "title": "page.dashboard.analytics", "affixTab": true, "authority": ["sys:platform_admin", "sys:tenant_manager"]}', 1);
INSERT IGNORE INTO `sys_menus` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `status`, `tenant_id`, `type`, `path`, `redirect`, `alias`, `name`, `component`, `meta`, `parent_id`) VALUES (3, '2026-10-31T00:07:49.614835+00:00', NULL, NULL, NULL, NULL, NULL, NULL, 'ON', 0, 'CATALOG', '/profile', NULL, NULL, 'Profile', 'BasicLayout', '{"title": "menu.profile.settings", "hideInMenu": true}', NULL);
INSERT IGNORE INTO `sys_menus` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `status`, `tenant_id`, `type`, `path`, `redirect`, `alias`, `name`, `component`, `meta`, `parent_id`) VALUES (4, '2026-10-31T00:07:49.618296+00:00', NULL, NULL, NULL, NULL, NULL, NULL, 'ON', 0, 'MENU', '/profile', NULL, NULL, 'ProfilePage', 'profile/index.vue', '{"icon": "lucide:user-pen", "title": "menu.profile.settings", "hideInMenu": true}', 3);
INSERT IGNORE INTO `sys_menus` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `status`, `tenant_id`, `type`, `path`, `redirect`, `alias`, `name`, `component`, `meta`, `parent_id`) VALUES (5, '2026-10-31T00:07:49.622203+00:00', NULL, NULL, NULL, NULL, NULL, NULL, 'ON', 0, 'CATALOG', '/inbox', NULL, NULL, 'Inbox', 'BasicLayout', '{"title": "menu.profile.internalMessage", "hideInMenu": true}', NULL);
INSERT IGNORE INTO `sys_menus` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `status`, `tenant_id`, `type`, `path`, `redirect`, `alias`, `name`, `component`, `meta`, `parent_id`) VALUES (6, '2026-10-31T00:07:49.625768+00:00', NULL, NULL, NULL, NULL, NULL, NULL, 'ON', 0, 'MENU', '/inbox', NULL, NULL, 'InboxPage', 'message/index.vue', '{"icon": "lucide:message-circle-more", "title": "menu.profile.internalMessage", "hideInMenu": true}', 5);
INSERT IGNORE INTO `sys_menus` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `status`, `tenant_id`, `type`, `path`, `redirect`, `alias`, `name`, `component`, `meta`, `parent_id`) VALUES (10, '2026-10-31T00:07:49.629755+00:00', NULL, NULL, NULL, NULL, NULL, NULL, 'ON', 0, 'CATALOG', '/tenant', '/tenant/members', NULL, 'TenantManagement', 'BasicLayout', '{"icon": "lucide:building-2", "order": 2000, "title": "menu.tenant.moduleName", "authority": ["sys:platform_admin"]}', NULL);
INSERT IGNORE INTO `sys_menus` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `status`, `tenant_id`, `type`, `path`, `redirect`, `alias`, `name`, `component`, `meta`, `parent_id`) VALUES (11, '2026-10-31T00:07:49.633735+00:00', NULL, NULL, NULL, NULL, NULL, NULL, 'ON', 0, 'MENU', 'members', NULL, NULL, 'TenantMemberManagement', 'app/tenant/tenant/index.vue', '{"icon": "lucide:users", "order": 1, "title": "menu.tenant.member", "affixTab": true, "authority": ["sys:platform_admin"]}', 10);
INSERT IGNORE INTO `sys_menus` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `status`, `tenant_id`, `type`, `path`, `redirect`, `alias`, `name`, `component`, `meta`, `parent_id`) VALUES (20, '2026-10-31T00:07:49.638024+00:00', NULL, NULL, NULL, NULL, NULL, NULL, 'ON', 0, 'CATALOG', '/opm', '/opm/users', NULL, 'OrganizationalPersonnelManagement', 'BasicLayout', '{"icon": "lucide:users", "order": 2001, "title": "menu.opm.moduleName", "authority": ["sys:platform_admin", "sys:tenant_manager"], "keepAlive": true}', NULL);
INSERT IGNORE INTO `sys_menus` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `status`, `tenant_id`, `type`, `path`, `redirect`, `alias`, `name`, `component`, `meta`, `parent_id`) VALUES (21, '2026-10-31T00:07:49.641553+00:00', NULL, NULL, NULL, NULL, NULL, NULL, 'ON', 0, 'MENU', 'org-units', NULL, NULL, 'OrgUnitManagement', 'app/opm/org_unit/index.vue', '{"icon": "lucide:layers", "order": 1, "title": "menu.opm.orgUnit", "authority": ["sys:platform_admin", "sys:tenant_manager"]}', 20);
INSERT IGNORE INTO `sys_menus` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `status`, `tenant_id`, `type`, `path`, `redirect`, `alias`, `name`, `component`, `meta`, `parent_id`) VALUES (22, '2026-10-31T00:07:49.646138+00:00', NULL, NULL, NULL, NULL, NULL, NULL, 'ON', 0, 'MENU', 'positions', NULL, NULL, 'PositionManagement', 'app/opm/position/index.vue', '{"icon": "lucide:briefcase", "order": 2, "title": "menu.opm.position", "authority": ["sys:platform_admin", "sys:tenant_manager"]}', 20);
INSERT IGNORE INTO `sys_menus` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `status`, `tenant_id`, `type`, `path`, `redirect`, `alias`, `name`, `component`, `meta`, `parent_id`) VALUES (23, '2026-10-31T00:07:49.649145+00:00', NULL, NULL, NULL, NULL, NULL, NULL, 'ON', 0, 'MENU', 'users', NULL, NULL, 'UserManagement', 'app/opm/position/index.vue', '{"icon": "lucide:user", "order": 3, "title": "menu.opm.user", "authority": ["sys:platform_admin", "sys:tenant_manager"]}', 20);
INSERT IGNORE INTO `sys_menus` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `status`, `tenant_id`, `type`, `path`, `redirect`, `alias`, `name`, `component`, `meta`, `parent_id`) VALUES (24, '2026-10-31T00:07:49.651987+00:00', NULL, NULL, NULL, NULL, NULL, NULL, 'ON', 0, 'MENU', 'users/detail/:id', NULL, NULL, 'UserDetail', 'app/opm/user/detail/index.vue', '{"title": "menu.opm.userDetail", "authority": ["sys:platform_admin", "sys:tenant_manager"], "hideInMenu": true}', 20);
INSERT IGNORE INTO `sys_menus` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `status`, `tenant_id`, `type`, `path`, `redirect`, `alias`, `name`, `component`, `meta`, `parent_id`) VALUES (30, '2026-10-31T00:07:49.655558+00:00', NULL, NULL, NULL, NULL, NULL, NULL, 'ON', 0, 'CATALOG', '/permission', '/permission/codes', NULL, 'PermissionManagement', 'BasicLayout', '{"icon": "lucide:shield-check", "order": 2002, "title": "menu.permission.moduleName", "authority": ["sys:platform_admin", "sys:tenant_manager"], "keepAlive": true}', NULL);
INSERT IGNORE INTO `sys_menus` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `remark`, `status`, `tenant_id`, `type`, `path`, `redirect`, `alias`, `name`, `component`, `meta`, `parent_id`) VALUES (31, '2026-10-31T00:07:49.65806+00:00', NULL, NULL, NULL, NULL, NULL, NULL, 'ON', 0, 'MENU', 'codes', NULL, NULL, 'PermissionPointManagement', 'app/permission/permission/index.vue', '{"icon": "lucide:shield-ellipsis", "order": 1, "title": "menu.permission.permission", "authority": ["sys:platform_admin"]}', 30);

-- Table: sys_operation_audit_logs (2 rows)
INSERT IGNORE INTO `sys_operation_audit_logs` (`id`, `created_at`, `tenant_id`, `user_id`, `username`, `resource_type`, `resource_id`, `action`, `before_data`, `after_data`, `sensitive_level`, `request_id`, `trace_id`, `success`, `failure_reason`, `ip_address`, `geo_location`, `device_info`, `log_hash`, `signature`) VALUES (1, '2026-12-02T08:34:49.188749+00:00', 1, 2, 'tenant_admin', 'SALES_ORDER', '1', 'CREATE', NULL, '{"status": "APPROVED", "soNumber": "SO-2026-0001"}', 'NORMAL', 'req-demo-001', 'trace-demo-001', 1, NULL, '127.0.0.1', NULL, NULL, 'hash-demo-001', NULL);
INSERT IGNORE INTO `sys_operation_audit_logs` (`id`, `created_at`, `tenant_id`, `user_id`, `username`, `resource_type`, `resource_id`, `action`, `before_data`, `after_data`, `sensitive_level`, `request_id`, `trace_id`, `success`, `failure_reason`, `ip_address`, `geo_location`, `device_info`, `log_hash`, `signature`) VALUES (2, '2026-12-02T08:34:49.188749+00:00', 1, 3, 'zhangsan', 'PURCHASE_ORDER', '1', 'APPROVE', '{"status": "SUBMITTED"}', '{"status": "APPROVED"}', 'NORMAL', 'req-demo-002', 'trace-demo-002', 1, NULL, '127.0.0.1', NULL, NULL, 'hash-demo-002', NULL);

-- Table: sys_permission_apis (25 rows)
INSERT IGNORE INTO `sys_permission_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `api_id`) VALUES (1, '2026-10-31T00:07:49.741638+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 1);
INSERT IGNORE INTO `sys_permission_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `api_id`) VALUES (2, '2026-10-31T00:07:49.741638+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 2);
INSERT IGNORE INTO `sys_permission_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `api_id`) VALUES (3, '2026-10-31T00:07:49.741638+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 3);
INSERT IGNORE INTO `sys_permission_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `api_id`) VALUES (4, '2026-10-31T00:07:49.741638+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 4);
INSERT IGNORE INTO `sys_permission_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `api_id`) VALUES (5, '2026-10-31T00:07:49.741638+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 5);
INSERT IGNORE INTO `sys_permission_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `api_id`) VALUES (6, '2026-10-31T00:07:49.741638+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 6);
INSERT IGNORE INTO `sys_permission_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `api_id`) VALUES (7, '2026-10-31T00:07:49.741638+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 7);
INSERT IGNORE INTO `sys_permission_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `api_id`) VALUES (8, '2026-10-31T00:07:49.741638+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 8);
INSERT IGNORE INTO `sys_permission_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `api_id`) VALUES (9, '2026-10-31T00:07:49.741638+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 9);
INSERT IGNORE INTO `sys_permission_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `api_id`) VALUES (10, '2026-10-31T00:07:49.741638+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 10);
INSERT IGNORE INTO `sys_permission_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `api_id`) VALUES (11, '2026-10-31T00:07:49.741638+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 11);
INSERT IGNORE INTO `sys_permission_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `api_id`) VALUES (12, '2026-10-31T00:07:49.741638+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 12);
INSERT IGNORE INTO `sys_permission_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `api_id`) VALUES (13, '2026-10-31T00:07:49.741638+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 13);
INSERT IGNORE INTO `sys_permission_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `api_id`) VALUES (14, '2026-10-31T00:07:49.741638+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 14);
INSERT IGNORE INTO `sys_permission_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `api_id`) VALUES (15, '2026-10-31T00:07:49.741638+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 15);
INSERT IGNORE INTO `sys_permission_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `api_id`) VALUES (16, '2026-10-31T00:07:49.741638+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 16);
INSERT IGNORE INTO `sys_permission_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `api_id`) VALUES (17, '2026-10-31T00:07:49.741638+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 17);
INSERT IGNORE INTO `sys_permission_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `api_id`) VALUES (18, '2026-10-31T00:07:49.741638+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 18);
INSERT IGNORE INTO `sys_permission_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `api_id`) VALUES (19, '2026-10-31T00:07:49.741638+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 19);
INSERT IGNORE INTO `sys_permission_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `api_id`) VALUES (20, '2026-10-31T00:07:49.741638+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 20);
INSERT IGNORE INTO `sys_permission_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `api_id`) VALUES (21, '2026-10-31T00:07:49.741638+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 21);
INSERT IGNORE INTO `sys_permission_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `api_id`) VALUES (22, '2026-10-31T00:07:49.741638+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 22);
INSERT IGNORE INTO `sys_permission_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `api_id`) VALUES (23, '2026-10-31T00:07:49.741638+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 23);
INSERT IGNORE INTO `sys_permission_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `api_id`) VALUES (24, '2026-10-31T00:07:49.741638+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 24);
INSERT IGNORE INTO `sys_permission_apis` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `api_id`) VALUES (25, '2026-10-31T00:07:49.741638+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 25);

-- Table: sys_permission_audit_logs (2 rows)
INSERT IGNORE INTO `sys_permission_audit_logs` (`id`, `created_at`, `tenant_id`, `operator_id`, `target_type`, `target_id`, `action`, `old_value`, `new_value`, `ip_address`, `request_id`, `reason`, `log_hash`, `signature`) VALUES (1, '2026-12-02T08:34:49.188749+00:00', 1, 2, 'ROLE', '7', 'GRANT', '{}', '{"permission": "sys:tenant_manager"}', '127.0.0.1', 'req-perm-001', '租户管理员授权', 'hash-perm-001', NULL);
INSERT IGNORE INTO `sys_permission_audit_logs` (`id`, `created_at`, `tenant_id`, `operator_id`, `target_type`, `target_id`, `action`, `old_value`, `new_value`, `ip_address`, `request_id`, `reason`, `log_hash`, `signature`) VALUES (2, '2026-12-02T08:34:49.188749+00:00', 1, 2, 'USER', '3', 'ASSIGN_ROLE', '{}', '{"role": "tenant:manager"}', '127.0.0.1', 'req-perm-002', '新员工入职授权', 'hash-perm-002', NULL);

-- Table: sys_permission_groups (5 rows)
INSERT IGNORE INTO `sys_permission_groups` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `description`, `status`, `sort_order`, `path`, `tenant_id`, `name`, `module`, `parent_id`) VALUES (1, '2026-10-31T00:07:49.949165+00:00', NULL, NULL, NULL, NULL, NULL, NULL, 'ON', 1, '/', 0, '系统管理', 'sys', NULL);
INSERT IGNORE INTO `sys_permission_groups` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `description`, `status`, `sort_order`, `path`, `tenant_id`, `name`, `module`, `parent_id`) VALUES (2, '2026-10-31T00:07:49.9571+00:00', NULL, NULL, NULL, NULL, NULL, NULL, 'ON', 1, '/2/', 0, '系统权限', 'sys', 1);
INSERT IGNORE INTO `sys_permission_groups` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `description`, `status`, `sort_order`, `path`, `tenant_id`, `name`, `module`, `parent_id`) VALUES (3, '2026-10-31T00:07:49.963688+00:00', NULL, NULL, NULL, NULL, NULL, NULL, 'ON', 2, '/3/', 0, '租户管理', 'sys', 1);
INSERT IGNORE INTO `sys_permission_groups` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `description`, `status`, `sort_order`, `path`, `tenant_id`, `name`, `module`, `parent_id`) VALUES (4, '2026-10-31T00:07:49.968687+00:00', NULL, NULL, NULL, NULL, NULL, NULL, 'ON', 3, '/4/', 0, '审计管理', 'sys', 1);
INSERT IGNORE INTO `sys_permission_groups` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `description`, `status`, `sort_order`, `path`, `tenant_id`, `name`, `module`, `parent_id`) VALUES (5, '2026-10-31T00:07:49.973805+00:00', NULL, NULL, NULL, NULL, NULL, NULL, 'ON', 4, '/5/', 0, '安全策略', 'sys', 1);

-- Table: sys_permission_menus (30 rows)
INSERT IGNORE INTO `sys_permission_menus` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `menu_id`) VALUES (1, '2026-10-31T00:07:49.830867+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 1);
INSERT IGNORE INTO `sys_permission_menus` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `menu_id`) VALUES (2, '2026-10-31T00:07:49.830867+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 2);
INSERT IGNORE INTO `sys_permission_menus` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `menu_id`) VALUES (3, '2026-10-31T00:07:49.830867+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 3);
INSERT IGNORE INTO `sys_permission_menus` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `menu_id`) VALUES (4, '2026-10-31T00:07:49.830867+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 4);
INSERT IGNORE INTO `sys_permission_menus` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `menu_id`) VALUES (5, '2026-10-31T00:07:49.830867+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 5);
INSERT IGNORE INTO `sys_permission_menus` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `menu_id`) VALUES (6, '2026-10-31T00:07:49.830867+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 6);
INSERT IGNORE INTO `sys_permission_menus` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `menu_id`) VALUES (7, '2026-10-31T00:07:49.830867+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 10);
INSERT IGNORE INTO `sys_permission_menus` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `menu_id`) VALUES (8, '2026-10-31T00:07:49.830867+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 11);
INSERT IGNORE INTO `sys_permission_menus` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `menu_id`) VALUES (9, '2026-10-31T00:07:49.830867+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 20);
INSERT IGNORE INTO `sys_permission_menus` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `menu_id`) VALUES (10, '2026-10-31T00:07:49.830867+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 21);
INSERT IGNORE INTO `sys_permission_menus` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `menu_id`) VALUES (11, '2026-10-31T00:07:49.830867+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 22);
INSERT IGNORE INTO `sys_permission_menus` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `menu_id`) VALUES (12, '2026-10-31T00:07:49.830867+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 23);
INSERT IGNORE INTO `sys_permission_menus` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `menu_id`) VALUES (13, '2026-10-31T00:07:49.830867+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 24);
INSERT IGNORE INTO `sys_permission_menus` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `menu_id`) VALUES (14, '2026-10-31T00:07:49.830867+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 30);
INSERT IGNORE INTO `sys_permission_menus` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `menu_id`) VALUES (15, '2026-10-31T00:07:49.830867+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 31);
INSERT IGNORE INTO `sys_permission_menus` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `menu_id`) VALUES (16, '2026-10-31T00:07:49.830867+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 32);
INSERT IGNORE INTO `sys_permission_menus` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `menu_id`) VALUES (17, '2026-10-31T00:07:49.830867+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 40);
INSERT IGNORE INTO `sys_permission_menus` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `menu_id`) VALUES (18, '2026-10-31T00:07:49.830867+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 41);
INSERT IGNORE INTO `sys_permission_menus` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `menu_id`) VALUES (19, '2026-10-31T00:07:49.830867+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 42);
INSERT IGNORE INTO `sys_permission_menus` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `menu_id`) VALUES (20, '2026-10-31T00:07:49.830867+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 50);
INSERT IGNORE INTO `sys_permission_menus` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `menu_id`) VALUES (21, '2026-10-31T00:07:49.830867+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 51);
INSERT IGNORE INTO `sys_permission_menus` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `menu_id`) VALUES (22, '2026-10-31T00:07:49.830867+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 52);
INSERT IGNORE INTO `sys_permission_menus` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `menu_id`) VALUES (23, '2026-10-31T00:07:49.830867+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 53);
INSERT IGNORE INTO `sys_permission_menus` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `menu_id`) VALUES (24, '2026-10-31T00:07:49.830867+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 54);
INSERT IGNORE INTO `sys_permission_menus` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `menu_id`) VALUES (25, '2026-10-31T00:07:49.830867+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 55);
INSERT IGNORE INTO `sys_permission_menus` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `menu_id`) VALUES (26, '2026-10-31T00:07:49.830867+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 60);
INSERT IGNORE INTO `sys_permission_menus` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `menu_id`) VALUES (27, '2026-10-31T00:07:49.830867+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 61);
INSERT IGNORE INTO `sys_permission_menus` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `menu_id`) VALUES (28, '2026-10-31T00:07:49.830867+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 62);
INSERT IGNORE INTO `sys_permission_menus` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `menu_id`) VALUES (29, '2026-10-31T00:07:49.830867+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 63);
INSERT IGNORE INTO `sys_permission_menus` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `permission_id`, `menu_id`) VALUES (30, '2026-10-31T00:07:49.830867+00:00', NULL, NULL, NULL, NULL, NULL, 0, 2, 64);

-- Table: sys_permission_policies (1 rows)
INSERT IGNORE INTO `sys_permission_policies` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `status`, `tenant_id`, `permission_id`, `policy_engine`, `definition`, `version`, `eval_order`, `cache_ttl`) VALUES (1, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, 'ON', 1, 3, 'CASBIN', '{"model": "RBAC", "rules": [{"role": "tenant:manager", "action": "*", "resource": "/admin/v1/*"}]}', 1, 0, 300);

-- Table: sys_permissions (5 rows)
INSERT IGNORE INTO `sys_permissions` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `status`, `description`, `tenant_id`, `name`, `code`, `group_id`) VALUES (1, '2026-10-31T00:07:49.727214+00:00', NULL, NULL, NULL, NULL, NULL, 'ON', '允许用户访问系统后台管理界面', 0, '访问后台', 'sys:access_backend', 2);
INSERT IGNORE INTO `sys_permissions` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `status`, `description`, `tenant_id`, `name`, `code`, `group_id`) VALUES (2, '2026-10-31T00:07:49.733176+00:00', NULL, NULL, NULL, NULL, NULL, 'ON', '拥有系统所有功能的操作权限，可管理租户、用户、角色及所有资源', 0, '平台管理员权限', 'sys:platform_admin', 2);
INSERT IGNORE INTO `sys_permissions` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `status`, `description`, `tenant_id`, `name`, `code`, `group_id`) VALUES (3, '2026-10-31T00:07:49.854645+00:00', NULL, NULL, NULL, NULL, NULL, 'ON', '拥有租户内所有功能的操作权限，可管理用户、角色及租户内所有资源', 0, '租户管理员权限', 'sys:tenant_manager', 3);
INSERT IGNORE INTO `sys_permissions` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `status`, `description`, `tenant_id`, `name`, `code`, `group_id`) VALUES (4, '2026-10-31T00:07:49.939975+00:00', NULL, NULL, NULL, NULL, NULL, 'ON', '允许创建/修改/删除租户', 0, '管理租户', 'sys:manage_tenants', 3);
INSERT IGNORE INTO `sys_permissions` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `status`, `description`, `tenant_id`, `name`, `code`, `group_id`) VALUES (5, '2026-10-31T00:07:49.943418+00:00', NULL, NULL, NULL, NULL, NULL, 'ON', '允许查看系统操作日志', 0, '查看审计日志', 'sys:audit_logs', 4);

-- Table: sys_policy_evaluation_logs (2 rows)
INSERT IGNORE INTO `sys_policy_evaluation_logs` (`id`, `created_at`, `tenant_id`, `user_id`, `membership_id`, `permission_id`, `policy_id`, `request_path`, `request_method`, `result`, `effect_details`, `scope_sql`, `ip_address`, `trace_id`, `evaluation_context`, `log_hash`, `signature`) VALUES (1, '2026-12-02T08:34:49.188749+00:00', 1, 2, 1, 1, 1, '/admin/v1/sales-orders', 'GET', 1, 'ALLOW', 'tenant_id = 1', '127.0.0.1', 'trace-pol-001', '{"role":"tenant:manager"}', 'hash-pol-001', NULL);
INSERT IGNORE INTO `sys_policy_evaluation_logs` (`id`, `created_at`, `tenant_id`, `user_id`, `membership_id`, `permission_id`, `policy_id`, `request_path`, `request_method`, `result`, `effect_details`, `scope_sql`, `ip_address`, `trace_id`, `evaluation_context`, `log_hash`, `signature`) VALUES (2, '2026-12-02T08:34:49.188749+00:00', 1, 3, 2, 1, 1, '/admin/v1/finance/ledger', 'GET', 0, 'DENY: missing permission', NULL, '127.0.0.1', 'trace-pol-002', '{"role":"tenant:manager"}', 'hash-pol-002', NULL);

-- Table: sys_user_org_units (3 rows)
INSERT IGNORE INTO `sys_user_org_units` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `remark`, `user_id`, `org_unit_id`, `position_id`, `start_at`, `end_at`, `assigned_at`, `assigned_by`, `is_primary`, `status`) VALUES (1, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, 1, '总部', 2, 1, 1, '2026-01-01T00:00:00+00:00', NULL, '2026-01-01T00:00:00+00:00', 1, 1, 'ACTIVE');
INSERT IGNORE INTO `sys_user_org_units` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `remark`, `user_id`, `org_unit_id`, `position_id`, `start_at`, `end_at`, `assigned_at`, `assigned_by`, `is_primary`, `status`) VALUES (2, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, 1, '技术部', 3, 2, 2, '2026-01-15T00:00:00+00:00', NULL, '2026-01-15T00:00:00+00:00', 2, 1, 'ACTIVE');
INSERT IGNORE INTO `sys_user_org_units` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `remark`, `user_id`, `org_unit_id`, `position_id`, `start_at`, `end_at`, `assigned_at`, `assigned_by`, `is_primary`, `status`) VALUES (3, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, 1, '财务部', 4, 3, 12, '2026-02-01T00:00:00+00:00', NULL, '2026-02-01T00:00:00+00:00', 2, 1, 'ACTIVE');

-- Table: sys_user_positions (3 rows)
INSERT IGNORE INTO `sys_user_positions` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `remark`, `user_id`, `position_id`, `is_primary`, `start_at`, `end_at`, `assigned_at`, `assigned_by`, `status`) VALUES (1, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, 1, NULL, 2, 1, 1, '2026-01-01T00:00:00+00:00', NULL, '2026-01-01T00:00:00+00:00', 1, 'ACTIVE');
INSERT IGNORE INTO `sys_user_positions` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `remark`, `user_id`, `position_id`, `is_primary`, `start_at`, `end_at`, `assigned_at`, `assigned_by`, `status`) VALUES (2, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, 1, NULL, 3, 2, 1, '2026-01-15T00:00:00+00:00', NULL, '2026-01-15T00:00:00+00:00', 2, 'ACTIVE');
INSERT IGNORE INTO `sys_user_positions` (`id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`, `tenant_id`, `remark`, `user_id`, `position_id`, `is_primary`, `start_at`, `end_at`, `assigned_at`, `assigned_by`, `status`) VALUES (3, '2026-12-02T08:34:49.188749+00:00', NULL, NULL, NULL, NULL, NULL, 1, NULL, 4, 12, 1, '2026-02-01T00:00:00+00:00', NULL, '2026-02-01T00:00:00+00:00', 2, 'ACTIVE');
