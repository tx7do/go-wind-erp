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
  fetchListPayables,
  PaginationQuery,
  type financeservicev1_Payable as Payable,
  payableStatusList,
  payableStatusToColor,
  payableStatusToName,
} from '#/api';
import ErpListGrid from '#/components/ErpListGrid.vue';
import TableActions, { type TableAction } from '#/components/TableActions.vue';
import { $t } from '#/locales';
import { getCommonDateRangePresets } from '#/utils/date-presets';

import PayableDrawer from './payable-drawer.vue';

const gridRef = ref<InstanceType<typeof ErpListGrid>>();

const searchFields = computed<SearchFieldDef[]>(() => [
  {
    key: 'payableNumber',
    label: $t('page.payable.payableNumber'),
    type: 'text',
    defaultVisible: true,
    placeholder: $t('ui.placeholder.input'),
    widthClass: 'w-40',
  },
  {
    key: 'supplierCode',
    label: $t('page.payable.supplierCode'),
    type: 'text',
    defaultVisible: true,
    placeholder: $t('ui.placeholder.input'),
    widthClass: 'w-36',
  },
  {
    key: 'status',
    label: $t('page.payable.status'),
    type: 'select',
    defaultVisible: true,
    options: payableStatusList.value,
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
    key: 'poRef',
    label: $t('page.payable.poRef'),
    type: 'text',
    defaultVisible: false,
    placeholder: $t('ui.placeholder.input'),
    widthClass: 'w-40',
  },
  {
    key: 'amountRange',
    label: $t('page.payable.amount'),
    type: 'numberRange',
    defaultVisible: false,
    rangeKeys: ['amount__gte', 'amount__lte'],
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

const columns: VxeGridProps<Payable>['columns'] = [
  { title: $t('ui.table.seq'), type: 'seq', width: 60, align: 'center' },
  {
    title: $t('page.payable.payableNumber'),
    field: 'payableNumber',
    minWidth: 165,
    slots: { default: 'payableNumber' },
  },
  {
    title: $t('page.payable.poRef'),
    field: 'poRef',
    minWidth: 145,
    className: 'font-mono text-xs',
    formatter: ({ cellValue }) => cellValue || '—',
  },
  {
    title: $t('page.payable.supplierCode'),
    field: 'supplierCode',
    width: 120,
    className: 'font-mono text-xs',
  },
  {
    title: $t('page.payable.amount'),
    field: 'amount',
    width: 150,
    align: 'right',
    slots: { default: 'amount' },
  },
  {
    title: $t('page.payable.paidAmount'),
    field: 'paidAmount',
    width: 140,
    align: 'right',
    slots: { default: 'paidAmount' },
  },
  {
    title: $t('page.payable.status'),
    field: 'status',
    width: 110,
    align: 'center',
    slots: { default: 'status' },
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
    width: 155,
    align: 'center',
  },
];

function queryFn({ page, pageSize, formValues }: ErpGridQueryParams) {
  return fetchListPayables(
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

function buildActions(): TableAction[] {
  return [
    {
      key: 'edit',
      label: $t('common.edit'),
      icon: h(LucideFilePenLine),
      onClick: (r) => handleDetail(r),
    },
    {
      key: 'delete',
      label: $t('common.delete'),
      icon: h(LucideTrash2),
      danger: true,
      confirm: {
        title: $t('ui.text.do_you_want_delete', {
          moduleName: $t('page.payable.moduleName'),
        }),
      },
      onClick: (r) => handleDelete(r),
    },
  ];
}

const [Drawer, drawerApi] = useVbenDrawer({
  connectedComponent: PayableDrawer,
  onOpenChange(isOpen: boolean) {
    if (!isOpen) gridRef.value?.reload();
  },
});

function handleCreate() {
  drawerApi.setData({ create: true });
  drawerApi.open();
}

function handleDetail(row: Payable) {
  drawerApi.setData({ create: false, row });
  drawerApi.open();
}

async function handleCopy(val?: string) {
  if (!val) return;
  try {
    await navigator.clipboard.writeText(val);
    message.success(val);
  } catch {
    // ignore clipboard errors
  }
}

async function handleDelete(row: Payable) {
  if (!row.id) return;
  try {
    await apiClient.payableService.Delete({ id: row.id });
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
      :title="$t('menu.finance.payable')"
      storage-key="erp-payable-search-fields"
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
          {{ $t('page.payable.button.create') }}
        </AButton>
      </template>

      <template #payableNumber="{ row }">
        <div class="group/code inline-flex items-center gap-1.5">
          <button
            type="button"
            class="hover:text-primary cursor-pointer font-mono text-xs font-medium tracking-wide transition-colors"
            @click="handleDetail(row)"
          >
            {{ row.payableNumber || '—' }}
          </button>
          <button
            v-if="row.payableNumber"
            type="button"
            class="text-muted-foreground/0 hover:text-primary group-hover/code:text-muted-foreground cursor-pointer transition-colors"
            :title="$t('page.payable.payableNumber')"
            @click.stop="handleCopy(row.payableNumber)"
          >
            <IconifyIcon class="size-3.5" icon="lucide:copy" />
          </button>
        </div>
      </template>

      <template #amount="{ row }">
        <span class="font-mono font-medium tabular-nums">
          <span class="text-muted-foreground mr-0.5 text-xs font-normal">¥</span>
          {{ formatMoney(row.amount) }}
        </span>
      </template>

      <template #paidAmount="{ row }">
        <span
          :class="
            Number(row.paidAmount ?? 0) === 0
              ? 'text-muted-foreground/60'
              : 'text-emerald-500 font-medium'
          "
          class="font-mono tabular-nums"
        >
          {{ formatMoney(row.paidAmount) }}
        </span>
      </template>

      <template #status="{ row }">
        <ATag :color="payableStatusToColor(row.status)" class="!m-0">
          {{ payableStatusToName(row.status) }}
        </ATag>
      </template>

      <template #action="{ row }">
        <TableActions :actions="buildActions()" :row="row" />
      </template>
    </ErpListGrid>

    <Drawer />
  </Page>
</template>
