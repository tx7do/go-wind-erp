<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';
import type { SearchFieldDef } from '#/components/DynamicSearchBar.vue';
import type { ErpGridQueryParams } from '#/components/ErpListGrid.vue';

import { computed } from 'vue';

import { Page } from '@vben/common-ui';
import { IconifyIcon } from '@vben/icons';

import { Tag as ATag, message } from 'ant-design-vue';

import {
  fetchListStockLots,
  formatLotExpiry,
  lotStatusList,
  lotStatusToColor,
  lotStatusToName,
  PaginationQuery,
  type inventoryservicev1_StockLot as StockLot,
} from '#/api';
import ErpListGrid from '#/components/ErpListGrid.vue';
import { $t } from '#/locales';
import { getCommonDateRangePresets } from '#/utils/date-presets';

const searchFields = computed<SearchFieldDef[]>(() => [
  {
    key: 'skuCode',
    label: $t('page.stockLot.skuCode'),
    type: 'text',
    defaultVisible: true,
    placeholder: $t('ui.placeholder.input'),
    widthClass: 'w-40',
  },
  {
    key: 'lotStatus',
    label: $t('page.stockLot.lotStatus'),
    type: 'select',
    defaultVisible: true,
    options: lotStatusList.value,
    placeholder: $t('ui.placeholder.select'),
    widthClass: 'w-32',
  },
  {
    key: 'name',
    label: $t('page.stockLot.name'),
    type: 'text',
    defaultVisible: false,
    placeholder: $t('ui.placeholder.input'),
    widthClass: 'w-44',
  },
  {
    key: 'expiryDateRange',
    label: $t('page.stockLot.expiryDate'),
    type: 'dateRange',
    defaultVisible: false,
    rangeKeys: ['expiry_date__gte', 'expiry_date__lte'],
    presets: getCommonDateRangePresets(),
  },
  {
    key: 'remainingQtyRange',
    label: $t('page.stockLot.remainingQuantity'),
    type: 'numberRange',
    defaultVisible: false,
    rangeKeys: ['remaining_quantity__gte', 'remaining_quantity__lte'],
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

const columns: VxeGridProps<StockLot>['columns'] = [
  { title: $t('ui.table.seq'), type: 'seq', width: 60, align: 'center' },
  {
    title: $t('page.stockLot.name'),
    field: 'name',
    minWidth: 190,
    slots: { default: 'name' },
  },
  {
    title: $t('page.stockLot.skuCode'),
    field: 'skuCode',
    minWidth: 150,
    slots: { default: 'skuCode' },
  },
  {
    title: $t('page.stockLot.expiryDate'),
    field: 'expiryDate',
    formatter: ({ cellValue }) => formatLotExpiry(cellValue),
    width: 130,
    align: 'center',
    className: 'font-mono tabular-nums',
  },
  {
    title: $t('page.stockLot.remainingQuantity'),
    field: 'remainingQuantity',
    width: 130,
    align: 'right',
    slots: { default: 'remainingQuantity' },
  },
  {
    title: $t('page.stockLot.lotStatus'),
    field: 'lotStatus',
    slots: { default: 'lotStatus' },
    width: 110,
    align: 'center',
  },
  {
    title: $t('ui.table.createdAt'),
    field: 'createdAt',
    formatter: 'formatDateTime',
    width: 175,
    className: 'tabular-nums',
  },
];

function queryFn({ page, pageSize, formValues }: ErpGridQueryParams) {
  return fetchListStockLots(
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
      :title="$t('menu.wms.stockLot')"
      storage-key="erp-stock-lot-search-fields"
    >
      <template #name="{ row }">
        <div class="group/code inline-flex items-center gap-1.5">
          <span class="font-mono text-xs font-medium tracking-wide">
            {{ row.name || '—' }}
          </span>
          <button
            v-if="row.name"
            type="button"
            class="text-muted-foreground/0 hover:text-primary group-hover/code:text-muted-foreground cursor-pointer transition-colors"
            :title="$t('page.stockLot.name')"
            @click.stop="handleCopy(row.name)"
          >
            <IconifyIcon class="size-3.5" icon="lucide:copy" />
          </button>
        </div>
      </template>

      <template #skuCode="{ row }">
        <div class="group/sku inline-flex items-center gap-1.5">
          <span class="font-mono text-xs">{{ row.skuCode || '—' }}</span>
          <button
            v-if="row.skuCode"
            type="button"
            class="text-muted-foreground/0 hover:text-primary group-hover/sku:text-muted-foreground cursor-pointer transition-colors"
            :title="$t('page.stockLot.skuCode')"
            @click.stop="handleCopy(row.skuCode)"
          >
            <IconifyIcon class="size-3.5" icon="lucide:copy" />
          </button>
        </div>
      </template>

      <template #remainingQuantity="{ row }">
        <span
          :class="
            Number(row.remainingQuantity ?? 0) <= 0
              ? 'text-muted-foreground'
              : 'text-foreground font-semibold'
          "
          class="font-mono tabular-nums"
        >
          {{ formatQty(row.remainingQuantity) }}
        </span>
      </template>

      <template #lotStatus="{ row }">
        <ATag :color="lotStatusToColor(row.lotStatus)" class="!m-0">
          {{ lotStatusToName(row.lotStatus) }}
        </ATag>
      </template>
    </ErpListGrid>
  </Page>
</template>
