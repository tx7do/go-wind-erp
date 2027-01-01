<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';

import { h } from 'vue';

import {
  Page,
  useVbenDrawer,
  type VbenFormProps,
} from '@vben/common-ui';
import {
  LucideArrowLeftRight,
  LucideCheck,
  LucidePrinter,
  LucideTrash2,
} from '@vben/icons';

import dayjs from 'dayjs';
import { notification } from 'ant-design-vue';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import {
  apiClient,
  derivedStateList,
  derivedStateToColor,
  derivedStateToName,
  fetchListStockPickings,
  PaginationQuery,
  pickingTypeList,
  pickingTypeToColor,
  pickingTypeToName,
  type inventoryservicev1_StockPicking as StockPicking,
} from '#/api';
import { $t } from '#/locales';
import TableActions, { type TableAction } from '#/components/TableActions.vue';
import { printStockPickingById } from '#/utils/order-print';

import StockPickingDrawer from './stock_movement-drawer.vue';
import AdjustmentDrawerComponent from './adjustment-drawer.vue';
import TransferDrawerComponent from './transfer-drawer.vue';

const formOptions: VbenFormProps = {
  collapsed: false,
  showCollapseButton: false,
  submitOnEnter: true,
  wrapperClass: 'grid-cols-1 md:grid-cols-2 lg:grid-cols-4',
  schema: [
    {
      component: 'Input',
      fieldName: 'pickingNumber',
      label: $t('page.stockPicking.pickingNumber'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'Select',
      fieldName: 'pickingType',
      label: $t('page.stockPicking.pickingType'),
      componentProps: {
        options: pickingTypeList,
        placeholder: $t('ui.placeholder.select'),
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        allowClear: true,
        showSearch: true,
      },
    },
    {
      component: 'Select',
      fieldName: 'derivedState',
      label: $t('page.stockPicking.derivedState'),
      componentProps: {
        options: derivedStateList,
        placeholder: $t('ui.placeholder.select'),
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        allowClear: true,
        showSearch: true,
      },
    },
    {
      component: 'RangePicker',
      fieldName: 'createdAt',
      label: $t('ui.table.createdAt'),
      componentProps: {
        allowClear: true,
        presets: [
          { label: $t('ui.dateRange.today'), value: [dayjs().startOf('day'), dayjs().endOf('day')] },
          { label: $t('ui.dateRange.yesterday'), value: [dayjs().subtract(1, 'day').startOf('day'), dayjs().subtract(1, 'day').endOf('day')] },
          { label: $t('ui.dateRange.thisWeek'), value: [dayjs().startOf('week'), dayjs().endOf('week')] },
          { label: $t('ui.dateRange.lastWeek'), value: [dayjs().subtract(1, 'week').startOf('week'), dayjs().subtract(1, 'week').endOf('week')] },
          { label: $t('ui.dateRange.thisMonth'), value: [dayjs().startOf('month'), dayjs().endOf('month')] },
          { label: $t('ui.dateRange.lastMonth'), value: [dayjs().subtract(1, 'month').startOf('month'), dayjs().subtract(1, 'month').endOf('month')] },
        ],
      },
    },
  ],
};

const gridOptions: VxeGridProps<StockPicking> = {
  toolbarConfig: {
    custom: true,
    export: true,
    refresh: true,
    zoom: true,
  },
  height: 'auto',
  exportConfig: {},
  pagerConfig: {},
  rowConfig: {
    isHover: true,
  },

  proxyConfig: {
    ajax: {
      query: async ({ page }, formValues) => {
        const { createdAt, ...rest } = formValues;
        return await fetchListStockPickings(
          new PaginationQuery({
            paging: { page: page.currentPage, pageSize: page.pageSize },
            formValues: {
              ...rest,
              ...(createdAt?.length === 2
                ? {
                    created_at__gte: dayjs(createdAt[0]).startOf('day').format('YYYY-MM-DD HH:mm:ss'),
                    created_at__lte: dayjs(createdAt[1]).endOf('day').format('YYYY-MM-DD HH:mm:ss'),
                  }
                : {}),
            },
          }),
        );
      },
    },
  },

  columns: [
    { title: $t('ui.table.seq'), type: 'seq', width: 50 },
    { title: $t('page.stockPicking.pickingNumber'), field: 'pickingNumber' },
    {
      title: $t('page.stockPicking.pickingType'),
      field: 'pickingType',
      slots: { default: 'pickingType' },
    },
    {
      title: $t('page.stockPicking.derivedState'),
      field: 'derivedState',
      slots: { default: 'derivedState' },
    },
    {
      title: $t('ui.table.createdAt'),
      field: 'createdAt',
      formatter: 'formatDateTime',
      width: 140,
    },
    {
      title: $t('ui.table.action'),
      field: 'action',
      fixed: 'right',
      slots: { default: 'action' },
      width: 240,
    },
  ],
};

const [Grid, gridApi] = useVbenVxeGrid({ gridOptions, formOptions });

const [Drawer, drawerApi] = useVbenDrawer({
  connectedComponent: StockPickingDrawer,

  onOpenChange(isOpen: boolean) {
    if (!isOpen) {
      gridApi.reload();
    }
  },
});

const [TransferDrawer, transferDrawerApi] = useVbenDrawer({
  connectedComponent: TransferDrawerComponent,

  onOpenChange(isOpen: boolean) {
    if (!isOpen) {
      gridApi.reload();
    }
  },
});

const [AdjustmentDrawer, adjustmentDrawerApi] = useVbenDrawer({
  connectedComponent: AdjustmentDrawerComponent,

  onOpenChange(isOpen: boolean) {
    if (!isOpen) {
      gridApi.reload();
    }
  },
});

function openModal(create: boolean, row?: any) {
  drawerApi.setData({
    create,
    row,
  });

  drawerApi.open();
}

function handleCreate() {
  openModal(true);
}

function handleTransfer() {
  transferDrawerApi.open();
}

function handleAdjustment() {
  adjustmentDrawerApi.open();
}

async function handleDelete(row: any) {
  const state = row?.derivedState as string | undefined;
  if (state !== 'DRAFT' && state !== 'CANCELLED') {
    notification.error({
      message: $t('page.stockPicking.deleteNotAllowed'),
    });
    return;
  }
  try {
    await apiClient.stockPickingService.Delete({ id: row.id });

    notification.success({
      message: $t('ui.notification.delete_success'),
    });

    await gridApi.reload();
  } catch {
    notification.error({
      message: $t('ui.notification.delete_failed'),
    });
  }
}

// 拣货执行动作：DRAFT→Confirm（锁定计划），CONFIRMED→Validate（执行回写库存）。
// 服务端是权威守卫，前端按钮按当前派生态显隐。
async function handleConfirmPicking(row: any) {
  try {
    await apiClient.stockPickingService.Confirm({ id: row.id });

    notification.success({
      message: $t('ui.notification.operation_success'),
    });

    await gridApi.reload();
  } catch {
    notification.error({
      message: $t('ui.notification.operation_failed'),
    });
  }
}

// 行级打印：先拉完整拣货单（列表行不含 moves）再打印。
function buildActions(row: any): TableAction[] {
  return [
    {
      key: 'confirm',
      label: $t('page.stockPicking.button.confirm'),
      icon: h(LucideCheck),
      success: true,
      hidden: row.derivedState !== 'DRAFT',
      onClick: (r) => handleConfirmPicking(r),
    },
    {
      key: 'validate',
      label: $t('page.stockPicking.button.validate'),
      icon: h(LucideCheck),
      success: true,
      hidden: row.derivedState !== 'CONFIRMED',
      onClick: (r) => handleValidatePicking(r),
    },
    {
      key: 'print',
      label: $t('page.purchaseOrder.button.print'),
      icon: h(LucidePrinter),
      onClick: (r) => handlePrintPicking(r),
    },
    {
      key: 'delete',
      label: $t('common.delete'),
      icon: h(LucideTrash2),
      danger: true,
      confirm: {
        title: $t('ui.text.do_you_want_delete', {
          moduleName: $t('page.stockPicking.moduleName'),
        }),
      },
      onClick: (r) => handleDelete(r),
    },
  ];
}

async function handlePrintPicking(row: any) {
  try {
    await printStockPickingById(row.id);
  } catch {
    notification.error({
      message: $t('ui.notification.operation_failed'),
    });
  }
}

async function handleValidatePicking(row: any) {
  try {
    await apiClient.stockPickingService.Validate({
      id: row.id,
      lotAssignments: undefined,
    });

    notification.success({
      message: $t('ui.notification.operation_success'),
    });

    await gridApi.reload();
  } catch {
    notification.error({
      message: $t('ui.notification.operation_failed'),
    });
  }
}
</script>

<template>
  <Page auto-content-height>
    <Grid :table-title="$t('menu.wms.stockPicking')">
      <template #toolbar-tools>
        <a-button class="mr-2" type="primary" @click="handleCreate">
          {{ $t('page.stockPicking.button.create') }}
        </a-button>
        <a-button class="mr-2" :icon="h(LucideArrowLeftRight)" @click="handleTransfer">
          {{ $t('page.stockPicking.button.transfer') }}
        </a-button>
        <a-button class="mr-2" @click="handleAdjustment">
          {{ $t('page.stockPicking.button.adjustment') }}
        </a-button>
      </template>

      <template #pickingType="{ row }">
        <a-tag :color="pickingTypeToColor(row.pickingType)">
          {{ pickingTypeToName(row.pickingType) }}
        </a-tag>
      </template>
      <template #derivedState="{ row }">
        <a-tag :color="derivedStateToColor(row.derivedState)">
          {{ derivedStateToName(row.derivedState) }}
        </a-tag>
      </template>
      <template #action="{ row }">
        <TableActions :row="row" :actions="buildActions(row)" />
      </template>
    </Grid>
    <Drawer />
    <TransferDrawer />
    <AdjustmentDrawer />
  </Page>
</template>
