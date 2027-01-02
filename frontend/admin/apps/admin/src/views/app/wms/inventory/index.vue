<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';
import type { SearchFieldDef } from '#/components/DynamicSearchBar.vue';
import type { ErpGridQueryParams } from '#/components/ErpListGrid.vue';

import { computed } from 'vue';

import { Page } from '@vben/common-ui';
import { IconifyIcon } from '@vben/icons';

import { message } from 'ant-design-vue';

import {
  fetchListStockQuants,
  PaginationQuery,
  type inventoryservicev1_StockQuant as StockQuant,
} from '#/api';
import ErpListGrid from '#/components/ErpListGrid.vue';
import { $t } from '#/locales';
import { getCommonDateRangePresets } from '#/utils/date-presets';

const searchFields = computed<SearchFieldDef[]>(() => [
  {
    key: 'locationId',
    label: $t('page.stockQuant.locationId'),
    type: 'text',
    defaultVisible: true,
    placeholder: $t('ui.placeholder.input'),
    widthClass: 'w-32',
  },
  {
    key: 'productCode',
    label: $t('page.stockQuant.productCode'),
    type: 'text',
    defaultVisible: true,
    placeholder: $t('ui.placeholder.input'),
    widthClass: 'w-40',
  },
  {
    key: 'quantityRange',
    label: $t('page.stockQuant.quantity'),
    type: 'numberRange',
    defaultVisible: false,
    rangeKeys: ['quantity__gte', 'quantity__lte'],
  },
  {
    key: 'createdAt',
    label: $t('ui.table.createdAt'),
    type: 'dateRange',
    defaultVisible: false,
    rangeKeys: ['created_at__gte', 'created_at__lte'],
    presets: getCommonDateRangePresets(),
  },
]);

const columns: VxeGridProps<StockQuant>['columns'] = [
  { title: $t('ui.table.seq'), type: 'seq', width: 60, align: 'center' },
  {
    title: $t('page.stockQuant.locationId'),
    field: 'locationId',
    width: 140,
    align: 'center',
    className: 'font-mono tabular-nums',
  },
  {
    title: $t('page.stockQuant.productCode'),
    field: 'productCode',
    minWidth: 200,
    slots: { default: 'productCode' },
  },
  {
    title: $t('page.stockQuant.quantity'),
    field: 'quantity',
    width: 160,
    align: 'right',
    slots: { default: 'quantity' },
  },
  {
    title: $t('ui.table.createdAt'),
    field: 'createdAt',
    formatter: 'formatDateTime',
    width: 185,
    className: 'tabular-nums',
  },
];

function queryFn({ page, pageSize, formValues }: ErpGridQueryParams) {
  return fetchListStockQuants(
    new PaginationQuery({
      paging: { page, pageSize },
      formValues,
    }),
  );
}

function formatQty(val?: null | number | string): string {
  const num = Number(val ?? 0);
  if (Number.isNaN(num)) return '0';
  return num.toLocaleString('zh-CN');
}

function qtyClass(val?: null | number | string): string {
  const num = Number(val ?? 0);
  if (num <= 0) return 'text-red-500';
  if (num <= 10) return 'text-amber-500';
  return 'text-foreground';
}

async function handleCopyCode(code?: string) {
  if (!code) return;
  try {
    await navigator.clipboard.writeText(code);
    message.success($t('page.stockQuant.copied'));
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
      :title="$t('menu.wms.stockQuant')"
      storage-key="erp-stock-quant-search-fields"
    >
      <template #productCode="{ row }">
        <div class="group/code inline-flex items-center gap-1.5">
          <span class="font-mono text-xs font-medium tracking-wide">
            {{ row.productCode || '—' }}
          </span>
          <button
            v-if="row.productCode"
            type="button"
            class="text-muted-foreground/0 hover:text-primary group-hover/code:text-muted-foreground cursor-pointer transition-colors"
            :title="$t('page.stockQuant.productCode')"
            @click.stop="handleCopyCode(row.productCode)"
          >
            <IconifyIcon class="size-3.5" icon="lucide:copy" />
          </button>
        </div>
      </template>

      <template #quantity="{ row }">
        <span
          :class="qtyClass(row.quantity)"
          class="font-mono font-semibold tabular-nums"
        >
          {{ formatQty(row.quantity) }}
        </span>
      </template>
    </ErpListGrid>
  </Page>
</template>
