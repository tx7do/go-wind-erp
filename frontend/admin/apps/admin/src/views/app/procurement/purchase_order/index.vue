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
  type procurementservicev1_PurchaseOrder as PurchaseOrder,
  fetchListPurchaseOrders,
  PaginationQuery,
  purchaseOrderStatusList,
  purchaseOrderStatusToColor,
  purchaseOrderStatusToName,
} from '#/api';
import ErpListGrid from '#/components/ErpListGrid.vue';
import TableActions, { type TableAction } from '#/components/TableActions.vue';
import { $t } from '#/locales';
import { getCommonDateRangePresets } from '#/utils/date-presets';
import { printPurchaseOrderById } from '#/utils/order-print';

import PurchaseOrderDrawer from './purchase_order-drawer.vue';

const gridRef = ref<InstanceType<typeof ErpListGrid>>();

const searchFields = computed<SearchFieldDef[]>(() => [
  {
    key: 'poNumber',
    label: $t('page.purchaseOrder.poNumber'),
    type: 'text',
    defaultVisible: true,
    placeholder: $t('ui.placeholder.input'),
    widthClass: 'w-40',
  },
  {
    key: 'supplierCode',
    label: $t('page.purchaseOrder.supplierCode'),
    type: 'text',
    defaultVisible: true,
    placeholder: $t('ui.placeholder.input'),
    widthClass: 'w-36',
  },
  {
    key: 'status',
    label: $t('page.purchaseOrder.status'),
    type: 'select',
    defaultVisible: true,
    options: purchaseOrderStatusList.value,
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
    label: $t('page.purchaseOrder.warehouseCode'),
    type: 'text',
    defaultVisible: false,
    placeholder: $t('ui.placeholder.input'),
    widthClass: 'w-36',
  },
  {
    key: 'totalAmountRange',
    label: $t('page.purchaseOrder.totalAmountLabel'),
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

const columns: VxeGridProps<PurchaseOrder>['columns'] = [
  { title: $t('ui.table.seq'), type: 'seq', width: 60, align: 'center' },
  {
    title: $t('page.purchaseOrder.poNumber'),
    field: 'poNumber',
    minWidth: 180,
    slots: { default: 'poNumber' },
  },
  {
    title: $t('page.purchaseOrder.supplierCode'),
    field: 'supplierCode',
    minWidth: 140,
    slots: { default: 'supplierCode' },
  },
  {
    title: $t('page.purchaseOrder.status'),
    field: 'status',
    width: 110,
    align: 'center',
    slots: { default: 'status' },
  },
  {
    title: $t('page.purchaseOrder.totalAmount'),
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
  return fetchListPurchaseOrders(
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

function buildActions(row: PurchaseOrder): TableAction[] {
  return [
    {
      key: 'print',
      label: $t('page.purchaseOrder.button.print'),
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
          moduleName: $t('page.purchaseOrder.moduleName'),
        }),
      },
      onClick: (r) => handleDelete(r),
    },
  ];
}

const [Drawer, drawerApi] = useVbenDrawer({
  connectedComponent: PurchaseOrderDrawer,
  onOpenChange(isOpen: boolean) {
    if (!isOpen) gridRef.value?.reload();
  },
});

function handleCreate() {
  drawerApi.setData({ create: true });
  drawerApi.open();
}

function handleEdit(row: PurchaseOrder) {
  drawerApi.setData({ create: false, row });
  drawerApi.open();
}

async function handleCopyNumber(poNumber?: string) {
  if (!poNumber) return;
  try {
    await navigator.clipboard.writeText(poNumber);
    message.success($t('page.purchaseOrder.copied'));
  } catch {
    // ignore clipboard errors
  }
}

async function handlePrint(row: PurchaseOrder) {
  if (!row.id) return;
  try {
    await printPurchaseOrderById(Number(row.id));
  } catch {
    notification.error({ message: $t('ui.notification.operation_failed') });
  }
}

async function handleDelete(row: PurchaseOrder) {
  if (!row.id) return;
  try {
    await apiClient.purchaseOrderService.Delete({ id: row.id });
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
      :title="$t('menu.procurement.purchaseOrder')"
      storage-key="erp-po-search-fields"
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
          {{ $t('page.purchaseOrder.button.create') }}
        </AButton>
      </template>

      <template #poNumber="{ row }">
        <div class="group/code inline-flex items-center gap-1.5">
          <button
            type="button"
            class="hover:text-primary cursor-pointer font-mono text-xs font-medium tracking-wide transition-colors"
            @click="handleEdit(row)"
          >
            {{ row.poNumber || '—' }}
          </button>
          <button
            v-if="row.poNumber"
            type="button"
            class="text-muted-foreground/0 hover:text-primary group-hover/code:text-muted-foreground cursor-pointer transition-colors"
            :title="$t('page.purchaseOrder.poNumber')"
            @click.stop="handleCopyNumber(row.poNumber)"
          >
            <IconifyIcon class="size-3.5" icon="lucide:copy" />
          </button>
        </div>
      </template>

      <template #supplierCode="{ row }">
        <span class="font-mono text-xs">{{ row.supplierCode || '—' }}</span>
      </template>

      <template #status="{ row }">
        <ATag :color="purchaseOrderStatusToColor(row.status)" class="!m-0">
          {{ purchaseOrderStatusToName(row.status) }}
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
