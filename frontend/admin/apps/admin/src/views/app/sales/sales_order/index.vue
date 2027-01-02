<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';
import type { SearchFieldDef } from '#/components/DynamicSearchBar.vue';
import type { ErpGridQueryParams } from '#/components/ErpListGrid.vue';

import { computed, h, ref } from 'vue';

import { Page, useVbenDrawer } from '@vben/common-ui';
import {
  IconifyIcon,
  LucideFilePenLine,
  LucidePlus,
  LucidePrinter,
  LucideTrash2,
} from '@vben/icons';

import {
  Button as AButton,
  Tag as ATag,
  message,
  notification,
} from 'ant-design-vue';

import {
  apiClient,
  fetchListSalesOrders,
  PaginationQuery,
  type salesservicev1_SalesOrder as SalesOrder,
  salesOrderStatusList,
  salesOrderStatusToColor,
  salesOrderStatusToName,
} from '#/api';
import ErpListGrid from '#/components/ErpListGrid.vue';
import TableActions, { type TableAction } from '#/components/TableActions.vue';
import { $t } from '#/locales';
import { getCommonDateRangePresets } from '#/utils/date-presets';
import { printSalesOrderById } from '#/utils/order-print';

import SalesOrderDrawer from './sales_order-drawer.vue';

const gridRef = ref<InstanceType<typeof ErpListGrid>>();

const searchFields = computed<SearchFieldDef[]>(() => [
  {
    key: 'soNumber',
    label: $t('page.salesOrder.soNumber'),
    type: 'text',
    defaultVisible: true,
    placeholder: $t('ui.placeholder.input'),
    widthClass: 'w-40',
  },
  {
    key: 'customerCode',
    label: $t('page.salesOrder.customerCode'),
    type: 'text',
    defaultVisible: true,
    placeholder: $t('ui.placeholder.input'),
    widthClass: 'w-36',
  },
  {
    key: 'status',
    label: $t('page.salesOrder.status'),
    type: 'select',
    defaultVisible: true,
    options: salesOrderStatusList.value,
    placeholder: $t('ui.placeholder.select'),
    widthClass: 'w-32',
  },
  {
    key: 'createdAt',
    label: $t('ui.table.createdAt'),
    type: 'dateRange',
    defaultVisible: false,
    rangeKeys: ['created_at__gte', 'created_at__lte'],
    presets: getCommonDateRangePresets(),
  },
  {
    key: 'warehouseCode',
    label: $t('page.salesOrder.warehouseCode'),
    type: 'text',
    defaultVisible: false,
    placeholder: $t('ui.placeholder.input'),
    widthClass: 'w-36',
  },
  {
    key: 'totalAmountRange',
    label: $t('page.salesOrder.amountRangeLabel'),
    type: 'numberRange',
    defaultVisible: false,
    rangeKeys: ['total_amount__gte', 'total_amount__lte'],
    toCents: true,
  },
  {
    key: 'remark',
    label: $t('ui.table.remark'),
    type: 'text',
    defaultVisible: false,
    placeholder: $t('ui.placeholder.input'),
    widthClass: 'w-44',
  },
]);

const columns: VxeGridProps<SalesOrder>['columns'] = [
  { title: $t('ui.table.seq'), type: 'seq', width: 60, align: 'center' },
  {
    title: $t('page.salesOrder.soNumber'),
    field: 'soNumber',
    minWidth: 180,
    slots: { default: 'soNumber' },
  },
  {
    title: $t('page.salesOrder.customerCode'),
    field: 'customerCode',
    minWidth: 140,
    slots: { default: 'customerCode' },
  },
  {
    title: $t('page.salesOrder.status'),
    field: 'status',
    width: 110,
    align: 'center',
    slots: { default: 'status' },
  },
  {
    title: $t('page.salesOrder.totalAmount'),
    field: 'totalAmount',
    width: 155,
    align: 'right',
    slots: { default: 'totalAmount' },
  },
  {
    title: $t('ui.table.createdAt'),
    field: 'createdAt',
    formatter: 'formatDateTime',
    width: 175,
    className: 'tabular-nums',
  },
  {
    title: $t('ui.table.action'),
    field: 'action',
    fixed: 'right',
    slots: { default: 'action' },
    width: 220,
    align: 'center',
  },
];

function queryFn({ page, pageSize, formValues }: ErpGridQueryParams) {
  return fetchListSalesOrders(
    new PaginationQuery({
      paging: { page, pageSize },
      formValues,
    }),
  );
}

function formatMoney(cents?: null | number | string): string {
  const num = Number(cents ?? 0);
  if (Number.isNaN(num)) return '0.00';
  return (num / 100).toLocaleString('zh-CN', {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  });
}

function buildActions(row: SalesOrder): TableAction[] {
  return [
    {
      key: 'print',
      label: $t('page.salesOrder.button.print'),
      icon: h(LucidePrinter),
      onClick: (r) => handlePrint(r),
    },
    {
      key: 'edit',
      label: $t('common.edit'),
      icon: h(LucideFilePenLine),
      onClick: (r) => handleEdit(r),
    },
    {
      key: 'delete',
      label: $t('common.delete'),
      icon: h(LucideTrash2),
      danger: true,
      disabled: row.status !== 'DRAFT' && row.status !== 'CANCELLED',
      confirm: {
        title: $t('ui.text.do_you_want_delete', {
          moduleName: $t('page.salesOrder.moduleName'),
        }),
      },
      onClick: (r) => handleDelete(r),
    },
  ];
}

const [Drawer, drawerApi] = useVbenDrawer({
  connectedComponent: SalesOrderDrawer,
  onOpenChange(isOpen: boolean) {
    if (!isOpen) gridRef.value?.reload();
  },
});

function handleCreate() {
  drawerApi.setData({ create: true });
  drawerApi.open();
}

function handleEdit(row: SalesOrder) {
  drawerApi.setData({ create: false, row });
  drawerApi.open();
}

async function handleCopyNumber(soNumber?: string) {
  if (!soNumber) return;
  try {
    await navigator.clipboard.writeText(soNumber);
    message.success($t('page.salesOrder.copied'));
  } catch {
    // ignore clipboard errors
  }
}

async function handlePrint(row: SalesOrder) {
  if (!row.id) return;
  try {
    await printSalesOrderById(Number(row.id));
  } catch {
    notification.error({ message: $t('ui.notification.operation_failed') });
  }
}

async function handleDelete(row: SalesOrder) {
  if (!row.id) return;
  try {
    await apiClient.salesOrderService.Delete({ id: row.id });
    notification.success({ message: $t('ui.notification.delete_success') });
    await gridRef.value?.reload();
  } catch {
    notification.error({ message: $t('ui.notification.delete_failed') });
  }
}
</script>

<template>
  <Page auto-content-height>
    <ErpListGrid
      ref="gridRef"
      :columns="columns"
      :query-fn="queryFn"
      :search-fields="searchFields"
      :title="$t('menu.sales.salesOrder')"
      storage-key="erp-so-search-fields"
    >
      <template #toolbar-tools>
        <AButton
          class="mr-2 inline-flex items-center gap-1"
          type="primary"
          @click="handleCreate"
        >
          <template #icon>
            <LucidePlus class="size-4" />
          </template>
          {{ $t('page.salesOrder.button.create') }}
        </AButton>
      </template>

      <template #soNumber="{ row }">
        <div class="group/code inline-flex items-center gap-1.5">
          <button
            type="button"
            class="hover:text-primary cursor-pointer font-mono text-xs font-medium tracking-wide transition-colors"
            @click="handleEdit(row)"
          >
            {{ row.soNumber || '—' }}
          </button>
          <button
            v-if="row.soNumber"
            type="button"
            class="text-muted-foreground/0 hover:text-primary group-hover/code:text-muted-foreground cursor-pointer transition-colors"
            :title="$t('page.salesOrder.soNumber')"
            @click.stop="handleCopyNumber(row.soNumber)"
          >
            <IconifyIcon class="size-3.5" icon="lucide:copy" />
          </button>
        </div>
      </template>

      <template #customerCode="{ row }">
        <span class="font-mono text-xs">{{ row.customerCode || '—' }}</span>
      </template>

      <template #status="{ row }">
        <ATag :color="salesOrderStatusToColor(row.status)" class="!m-0">
          {{ salesOrderStatusToName(row.status) }}
        </ATag>
      </template>

      <template #totalAmount="{ row }">
        <span class="font-mono font-medium tabular-nums">
          <span class="text-muted-foreground mr-0.5 text-xs">¥</span>
          {{ formatMoney(row.totalAmount) }}
        </span>
      </template>

      <template #action="{ row }">
        <TableActions :actions="buildActions(row)" :row="row" />
      </template>
    </ErpListGrid>

    <Drawer />
  </Page>
</template>
