<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';
import type { SearchFieldDef } from '#/components/DynamicSearchBar.vue';
import type { ErpGridQueryParams } from '#/components/ErpListGrid.vue';

import { computed, ref } from 'vue';

import { Page } from '@vben/common-ui';
import { IconifyIcon, LucideDownload } from '@vben/icons';
import { VxeColumn, VxeTable } from '@vben/plugins/vxe-table';

import {
  Button as AButton,
  Tag as ATag,
  message,
} from 'ant-design-vue';

import { centsToYuanLedger, fetchJournalEntries } from '#/api';
import ErpListGrid from '#/components/ErpListGrid.vue';
import { $t } from '#/locales';
import { getCommonDateRangePresets } from '#/utils/date-presets';
import { exportRowsToExcel } from '#/utils/export-excel';

defineOptions({ name: 'JournalEntryManagement' });

const gridRef = ref<InstanceType<typeof ErpListGrid>>();
const rowCount = ref(0);

const searchFields = computed<SearchFieldDef[]>(() => [
  {
    key: 'entryDateRange',
    label: $t('page.journal.entryDate'),
    type: 'dateRange',
    defaultVisible: true,
    presets: getCommonDateRangePresets(),
  },
]);

function entryDebitTotal(row: any): number {
  return (row?.lines ?? []).reduce(
    (sum: number, l: any) => sum + (Number(l.debit) || 0),
    0,
  );
}

const columns: VxeGridProps<any>['columns'] = [
  { type: 'expand', width: 50, slots: { content: 'expandContent' } },
  {
    title: $t('page.journal.entryNumber'),
    field: 'entryNumber',
    width: 190,
    slots: { default: 'entryNumber' },
  },
  {
    title: $t('page.journal.entryDate'),
    field: 'entryDate',
    formatter: ({ cellValue }) =>
      cellValue ? String(cellValue).slice(0, 10) : '—',
    width: 130,
    className: 'font-mono tabular-nums',
  },
  {
    title: $t('page.journal.summary'),
    field: 'summary',
    minWidth: 220,
    showOverflow: 'tooltip',
  },
  {
    title: $t('page.journal.bizRef'),
    field: 'bizRef',
    width: 180,
    slots: { default: 'bizRef' },
  },
  {
    title: $t('page.journal.amount'),
    field: 'amount',
    width: 155,
    align: 'right',
    slots: { default: 'amount' },
  },
];

async function queryFn({ page, pageSize, formValues }: ErpGridQueryParams) {
  const range = formValues?.entryDateRange;
  const resp = await fetchJournalEntries({
    page,
    pageSize,
    fromDate:
      Array.isArray(range) && range[0]
        ? range[0].startOf('day').toISOString()
        : undefined,
    toDate:
      Array.isArray(range) && range[1]
        ? range[1].endOf('day').toISOString()
        : undefined,
  } as any);
  const items = resp?.items ?? [];
  rowCount.value = Number(resp?.total ?? 0);
  return { items, total: Number(resp?.total ?? 0) };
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

function handleExport() {
  const tableData = gridRef.value?.gridApi.grid?.getTableData().fullData ?? [];
  exportRowsToExcel(
    `凭证流水_${new Date().toISOString().slice(0, 10)}`,
    '凭证流水',
    ['凭证号', '记账日期', '摘要', '业务来源', '金额（元）'],
    tableData.map((e: any) => [
      e.entryNumber ?? '',
      String(e.entryDate ?? '').slice(0, 10),
      e.summary ?? '',
      e.bizRef ?? '',
      centsToYuanLedger(entryDebitTotal(e)),
    ]),
  );
}
</script>

<template>
  <Page auto-content-height>
    <ErpListGrid
      ref="gridRef"
      :columns="columns"
      :query-fn="queryFn"
      :search-fields="searchFields"
      :title="$t('menu.finance.journal')"
      storage-key="erp-journal-search-fields"
    >
      <template #toolbar-tools>
        <AButton
          :disabled="rowCount === 0"
          class="mr-2 inline-flex items-center gap-1"
          @click="handleExport"
        >
          <template #icon>
            <LucideDownload class="size-3.5" />
          </template>
          {{ $t('page.salesRanking.export') }}
        </AButton>
      </template>

      <template #entryNumber="{ row }">
        <div class="group/code inline-flex items-center gap-1.5">
          <span class="font-mono text-xs font-medium tracking-wide">
            {{ row.entryNumber || '—' }}
          </span>
          <button
            v-if="row.entryNumber"
            type="button"
            class="text-muted-foreground/0 hover:text-primary group-hover/code:text-muted-foreground cursor-pointer transition-colors"
            :title="$t('page.journal.entryNumber')"
            @click.stop="handleCopy(row.entryNumber)"
          >
            <IconifyIcon class="size-3.5" icon="lucide:copy" />
          </button>
        </div>
      </template>

      <template #bizRef="{ row }">
        <ATag v-if="row.bizRef" class="!m-0 font-mono text-xs">
          {{ row.bizRef }}
        </ATag>
        <span v-else class="text-muted-foreground">—</span>
      </template>

      <template #amount="{ row }">
        <span class="font-mono font-semibold tabular-nums">
          <span class="text-muted-foreground mr-0.5 text-xs font-normal">¥</span>
          {{ centsToYuanLedger(entryDebitTotal(row)) }}
        </span>
      </template>

      <template #expandContent="{ row }">
        <div class="bg-muted/20 border-border rounded-md border p-3">
          <VxeTable :border="false" :data="row.lines ?? []" size="small">
            <VxeColumn
              field="accountCode"
              :title="$t('page.journal.account')"
              width="140"
            >
              <template #default="{ row: line }">
                <span class="font-mono text-xs">{{ line.accountCode }}</span>
              </template>
            </VxeColumn>
            <VxeColumn
              field="summary"
              :title="$t('page.journal.lineSummary')"
            />
            <VxeColumn
              align="right"
              field="debit"
              :title="$t('page.journal.debit')"
              width="145"
            >
              <template #default="{ row: line }">
                <span
                  :class="
                    Number(line.debit ?? 0) === 0
                      ? 'text-muted-foreground/60'
                      : 'text-foreground font-medium'
                  "
                  class="font-mono tabular-nums"
                >
                  {{ centsToYuanLedger(Number(line.debit ?? 0)) }}
                </span>
              </template>
            </VxeColumn>
            <VxeColumn
              align="right"
              field="credit"
              :title="$t('page.journal.credit')"
              width="145"
            >
              <template #default="{ row: line }">
                <span
                  :class="
                    Number(line.credit ?? 0) === 0
                      ? 'text-muted-foreground/60'
                      : 'text-emerald-500 font-medium'
                  "
                  class="font-mono tabular-nums"
                >
                  {{ centsToYuanLedger(Number(line.credit ?? 0)) }}
                </span>
              </template>
            </VxeColumn>
          </VxeTable>
        </div>
      </template>
    </ErpListGrid>
  </Page>
</template>
