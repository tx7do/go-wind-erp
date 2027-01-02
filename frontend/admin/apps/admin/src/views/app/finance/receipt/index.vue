<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';
import type { SearchFieldDef } from '#/components/DynamicSearchBar.vue';
import type { ErpGridQueryParams } from '#/components/ErpListGrid.vue';

import { computed } from 'vue';

import { Page } from '@vben/common-ui';
import { IconifyIcon } from '@vben/icons';

import { Tag as ATag, message } from 'ant-design-vue';

import {
  fetchListReceipts,
  PaginationQuery,
  type financeservicev1_Receipt as Receipt,
  receiptMethodList,
  receiptMethodToName,
  receiptStatusList,
  receiptStatusToColor,
  receiptStatusToName,
} from '#/api';
import ErpListGrid from '#/components/ErpListGrid.vue';
import { $t } from '#/locales';
import { getCommonDateRangePresets } from '#/utils/date-presets';

const searchFields = computed<SearchFieldDef[]>(() => [
  {
    key: 'receiptNumber',
    label: $t('page.receipt.receiptNumber'),
    type: 'text',
    defaultVisible: true,
    placeholder: $t('ui.placeholder.input'),
    widthClass: 'w-40',
  },
  {
    key: 'receivableId',
    label: $t('page.receipt.receivableId'),
    type: 'text',
    defaultVisible: true,
    placeholder: $t('ui.placeholder.input'),
    widthClass: 'w-28',
  },
  {
    key: 'status',
    label: $t('page.receipt.status'),
    type: 'select',
    defaultVisible: true,
    options: receiptStatusList.value,
    placeholder: $t('ui.placeholder.select'),
    widthClass: 'w-28',
  },
  {
    key: 'method',
    label: $t('page.receipt.method'),
    type: 'select',
    defaultVisible: false,
    options: receiptMethodList.value,
    placeholder: $t('ui.placeholder.select'),
    widthClass: 'w-32',
  },
  {
    key: 'amountRange',
    label: $t('page.receipt.amount'),
    type: 'numberRange',
    defaultVisible: false,
    rangeKeys: ['amount__gte', 'amount__lte'],
    toCents: true,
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
    key: 'remark',
    label: $t('ui.table.remark'),
    type: 'text',
    defaultVisible: false,
    placeholder: $t('ui.placeholder.input'),
    widthClass: 'w-44',
  },
]);

const columns: VxeGridProps<Receipt>['columns'] = [
  { title: $t('ui.table.seq'), type: 'seq', width: 60, align: 'center' },
  {
    title: $t('page.receipt.receiptNumber'),
    field: 'receiptNumber',
    minWidth: 165,
    slots: { default: 'receiptNumber' },
  },
  {
    title: $t('page.receipt.receivableId'),
    field: 'receivableId',
    width: 110,
    align: 'center',
    className: 'font-mono tabular-nums',
  },
  {
    title: $t('page.receipt.amount'),
    field: 'amount',
    width: 145,
    align: 'right',
    slots: { default: 'amount' },
  },
  {
    title: $t('page.receipt.method'),
    field: 'method',
    width: 120,
    align: 'center',
    slots: { default: 'method' },
  },
  {
    title: $t('page.receipt.status'),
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
    title: $t('ui.table.remark'),
    field: 'remark',
    minWidth: 180,
    showOverflow: 'tooltip',
    formatter: ({ cellValue }) => cellValue || '—',
  },
];

function queryFn({ page, pageSize, formValues }: ErpGridQueryParams) {
  return fetchListReceipts(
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

async function handleCopy(val?: string) {
  if (!val) return;
  try {
    await navigator.clipboard.writeText(val);
    message.success(val);
  } catch {
    // ignore clipboard errors
  }
}
</script>

<template>
  <Page auto-content-height>
    <ErpListGrid
      :columns="columns"
      :query-fn="queryFn"
      :search-fields="searchFields"
      :title="$t('menu.finance.receipt')"
      storage-key="erp-receipt-search-fields"
    >
      <template #receiptNumber="{ row }">
        <div class="group/code inline-flex items-center gap-1.5">
          <span class="font-mono text-xs font-medium tracking-wide">
            {{ row.receiptNumber || '—' }}
          </span>
          <button
            v-if="row.receiptNumber"
            type="button"
            class="text-muted-foreground/0 hover:text-primary group-hover/code:text-muted-foreground cursor-pointer transition-colors"
            :title="$t('page.receipt.receiptNumber')"
            @click.stop="handleCopy(row.receiptNumber)"
          >
            <IconifyIcon class="size-3.5" icon="lucide:copy" />
          </button>
        </div>
      </template>

      <template #amount="{ row }">
        <span class="font-mono font-semibold text-emerald-500 tabular-nums">
          <span class="mr-0.5 text-xs font-normal opacity-80">¥</span>
          {{ formatMoney(row.amount) }}
        </span>
      </template>

      <template #method="{ row }">
        <ATag class="!m-0 text-xs">{{ receiptMethodToName(row.method) }}</ATag>
      </template>

      <template #status="{ row }">
        <ATag :color="receiptStatusToColor(row.status)" class="!m-0">
          {{ receiptStatusToName(row.status) }}
        </ATag>
      </template>
    </ErpListGrid>
  </Page>
</template>
