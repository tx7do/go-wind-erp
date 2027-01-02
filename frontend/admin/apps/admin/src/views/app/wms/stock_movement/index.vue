<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';
import type { SearchFieldDef } from '#/components/DynamicSearchBar.vue';
import type { ErpGridQueryParams } from '#/components/ErpListGrid.vue';

import { computed, h, ref } from 'vue';

import { Page, useVbenDrawer } from '@vben/common-ui';
import {
  IconifyIcon,
  LucideArrowLeftRight,
  LucideCheck,
  LucideClipboardCheck,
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
import ErpListGrid from '#/components/ErpListGrid.vue';
import TableActions, { type TableAction } from '#/components/TableActions.vue';
import { $t } from '#/locales';
import { getCommonDateRangePresets } from '#/utils/date-presets';
import { printStockPickingById } from '#/utils/order-print';

import AdjustmentDrawerComponent from './adjustment-drawer.vue';
import StockPickingDrawer from './stock_movement-drawer.vue';
import TransferDrawerComponent from './transfer-drawer.vue';

const gridRef = ref<InstanceType<typeof ErpListGrid>>();

const searchFields = computed<SearchFieldDef[]>(() => [
  {
    key: 'pickingNumber',
    label: $t('page.stockPicking.pickingNumber'),
    type: 'text',
    defaultVisible: true,
    placeholder: $t('ui.placeholder.input'),
    widthClass: 'w-40',
  },
  {
    key: 'pickingType',
    label: $t('page.stockPicking.pickingType'),
    type: 'select',
    defaultVisible: true,
    options: pickingTypeList.value,
    placeholder: $t('ui.placeholder.select'),
    widthClass: 'w-28',
  },
  {
    key: 'derivedState',
    label: $t('page.stockPicking.derivedState'),
    type: 'select',
    defaultVisible: true,
    options: derivedStateList.value,
    placeholder: $t('ui.placeholder.select'),
    widthClass: 'w-28',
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
    key: 'partnerCode',
    label: $t('page.doc.partner'),
    type: 'text',
    defaultVisible: false,
    placeholder: $t('ui.placeholder.input'),
    widthClass: 'w-36',
  },
  {
    key: 'fromWarehouseCode',
    label: $t('page.doc.fromWarehouse'),
    type: 'text',
    defaultVisible: false,
    placeholder: $t('ui.placeholder.input'),
    widthClass: 'w-32',
  },
  {
    key: 'toWarehouseCode',
    label: $t('page.doc.toWarehouse'),
    type: 'text',
    defaultVisible: false,
    placeholder: $t('ui.placeholder.input'),
    widthClass: 'w-32',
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

const columns: VxeGridProps<StockPicking>['columns'] = [
  { title: $t('ui.table.seq'), type: 'seq', width: 60, align: 'center' },
  {
    title: $t('page.stockPicking.pickingNumber'),
    field: 'pickingNumber',
    minWidth: 190,
    slots: { default: 'pickingNumber' },
  },
  {
    title: $t('page.stockPicking.pickingType'),
    field: 'pickingType',
    width: 120,
    align: 'center',
    slots: { default: 'pickingType' },
  },
  {
    title: $t('page.stockPicking.derivedState'),
    field: 'derivedState',
    width: 120,
    align: 'center',
    slots: { default: 'derivedState' },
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
    width: 240,
    align: 'center',
  },
];

function queryFn({ page, pageSize, formValues }: ErpGridQueryParams) {
  return fetchListStockPickings(
    new PaginationQuery({
      paging: { page, pageSize },
      formValues,
    }),
  );
}

const [Drawer, drawerApi] = useVbenDrawer({
  connectedComponent: StockPickingDrawer,
  onOpenChange(isOpen: boolean) {
    if (!isOpen) gridRef.value?.reload();
  },
});

const [TransferDrawer, transferDrawerApi] = useVbenDrawer({
  connectedComponent: TransferDrawerComponent,
  onOpenChange(isOpen: boolean) {
    if (!isOpen) gridRef.value?.reload();
  },
});

const [AdjustmentDrawer, adjustmentDrawerApi] = useVbenDrawer({
  connectedComponent: AdjustmentDrawerComponent,
  onOpenChange(isOpen: boolean) {
    if (!isOpen) gridRef.value?.reload();
  },
});

function handleCreate() {
  drawerApi.setData({ create: true });
  drawerApi.open();
}

function handleTransfer() {
  transferDrawerApi.open();
}

function handleAdjustment() {
  adjustmentDrawerApi.open();
}

async function handleCopyNumber(num?: string) {
  if (!num) return;
  try {
    await navigator.clipboard.writeText(num);
    message.success(num);
  } catch {
    // ignore clipboard errors
  }
}

async function handleDelete(row: StockPicking) {
  const state = row?.derivedState as string | undefined;
  if (state !== 'DRAFT' && state !== 'CANCELLED') {
    notification.error({
      message: $t('page.stockPicking.deleteNotAllowed'),
    });
    return;
  }
  if (!row.id) return;
  try {
    await apiClient.stockPickingService.Delete({ id: row.id });
    notification.success({ message: $t('ui.notification.delete_success') });
    await gridRef.value?.reload();
  } catch {
    notification.error({ message: $t('ui.notification.delete_failed') });
  }
}

async function handleConfirmPicking(row: StockPicking) {
  if (!row.id) return;
  try {
    await apiClient.stockPickingService.Confirm({ id: row.id });
    notification.success({ message: $t('ui.notification.operation_success') });
    await gridRef.value?.reload();
  } catch {
    notification.error({ message: $t('ui.notification.operation_failed') });
  }
}

async function handleValidatePicking(row: StockPicking) {
  if (!row.id) return;
  try {
    await apiClient.stockPickingService.Validate({
      id: row.id,
      lotAssignments: undefined,
    });
    notification.success({ message: $t('ui.notification.operation_success') });
    await gridRef.value?.reload();
  } catch {
    notification.error({ message: $t('ui.notification.operation_failed') });
  }
}

async function handlePrintPicking(row: StockPicking) {
  if (!row.id) return;
  try {
    await printStockPickingById(Number(row.id));
  } catch {
    notification.error({ message: $t('ui.notification.operation_failed') });
  }
}

function buildActions(row: StockPicking): TableAction[] {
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
</script>

<template>
  <Page auto-content-height>
    <ErpListGrid
      ref="gridRef"
      :columns="columns"
      :query-fn="queryFn"
      :search-fields="searchFields"
      :title="$t('menu.wms.stockPicking')"
      storage-key="erp-stock-picking-search-fields"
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
          {{ $t('page.stockPicking.button.create') }}
        </AButton>
        <AButton
          class="mr-2 inline-flex items-center gap-1"
          @click="handleTransfer"
        >
          <template #icon>
            <LucideArrowLeftRight class="size-3.5" />
          </template>
          {{ $t('page.stockPicking.button.transfer') }}
        </AButton>
        <AButton
          class="mr-2 inline-flex items-center gap-1"
          @click="handleAdjustment"
        >
          <template #icon>
            <LucideClipboardCheck class="size-3.5" />
          </template>
          {{ $t('page.stockPicking.button.adjustment') }}
        </AButton>
      </template>

      <template #pickingNumber="{ row }">
        <div class="group/code inline-flex items-center gap-1.5">
          <span class="font-mono text-xs font-medium tracking-wide">
            {{ row.pickingNumber || '—' }}
          </span>
          <button
            v-if="row.pickingNumber"
            type="button"
            class="text-muted-foreground/0 hover:text-primary group-hover/code:text-muted-foreground cursor-pointer transition-colors"
            :title="$t('page.stockPicking.pickingNumber')"
            @click.stop="handleCopyNumber(row.pickingNumber)"
          >
            <IconifyIcon class="size-3.5" icon="lucide:copy" />
          </button>
        </div>
      </template>

      <template #pickingType="{ row }">
        <ATag :color="pickingTypeToColor(row.pickingType)" class="!m-0">
          {{ pickingTypeToName(row.pickingType) }}
        </ATag>
      </template>

      <template #derivedState="{ row }">
        <ATag :color="derivedStateToColor(row.derivedState)" class="!m-0">
          {{ derivedStateToName(row.derivedState) }}
        </ATag>
      </template>

      <template #action="{ row }">
        <TableActions :actions="buildActions(row)" :row="row" />
      </template>
    </ErpListGrid>

    <Drawer />
    <TransferDrawer />
    <AdjustmentDrawer />
  </Page>
</template>
