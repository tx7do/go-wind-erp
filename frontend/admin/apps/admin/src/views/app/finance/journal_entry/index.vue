<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';

import { ref } from 'vue';

import { Page, type VbenFormProps } from '@vben/common-ui';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import { VxeColumn, VxeTable } from '@vben/plugins/vxe-table';
import { centsToYuanLedger, fetchJournalEntries } from '#/api';
import { $t } from '#/locales';
import { exportRowsToExcel } from '#/utils/export-excel';

defineOptions({ name: 'JournalEntryManagement' });

// 行数状态（导出按钮 disabled 用，避免模板里调 grid 实例方法）。
const rowCount = ref(0);

const formOptions: VbenFormProps = {
  collapsed: false,
  showCollapseButton: false,
  submitOnEnter: true,
  schema: [
    {
      component: 'DatePicker',
      fieldName: 'fromDate',
      label: $t('page.trialBalance.fromDate'),
      componentProps: {
        valueFormat: 'YYYY-MM-DD',
        placeholder: $t('ui.placeholder.select'),
        allowClear: true,
      },
    },
    {
      component: 'DatePicker',
      fieldName: 'toDate',
      label: $t('page.trialBalance.toDate'),
      componentProps: {
        valueFormat: 'YYYY-MM-DD',
        placeholder: $t('ui.placeholder.select'),
        allowClear: true,
      },
    },
  ],
};

const gridOptions: VxeGridProps<any> = {
  toolbarConfig: { custom: true, refresh: true, zoom: true },
  height: 'auto',
  exportConfig: {},
  pagerConfig: {},
  proxyConfig: {
    ajax: {
      query: async ({ page }, formValues) => {
        const resp = await fetchJournalEntries({
          page: page.currentPage,
          pageSize: page.pageSize,
          fromDate: formValues?.fromDate
            ? new Date(`${formValues.fromDate}T00:00:00Z`)
            : undefined,
          toDate: formValues?.toDate
            ? new Date(`${formValues.toDate}T23:59:59Z`)
            : undefined,
        } as any);
        const items = resp?.items ?? [];
        rowCount.value = Number(resp?.total ?? 0);
        return { items, total: Number(resp?.total ?? 0) };
      },
    },
  },
  columns: [
    { type: 'expand', width: 50, slots: { content: 'expandContent' } },
    {
      title: $t('page.journal.entryNumber'),
      field: 'entryNumber',
      width: 170,
    },
    {
      title: $t('page.journal.entryDate'),
      field: 'entryDate',
      formatter: ({ cellValue }) =>
        cellValue ? String(cellValue).slice(0, 10) : '—',
      width: 120,
    },
    { title: $t('page.journal.summary'), field: 'summary' },
    { title: $t('page.journal.bizRef'), field: 'bizRef' },
    {
      title: $t('page.journal.amount'),
      field: 'amount',
      align: 'right',
      formatter: ({ row }) =>
        centsToYuanLedger(
          (row.lines ?? []).reduce((s: number, l: any) => s + (l.debit ?? 0), 0),
        ),
    },
  ],
};

const [Grid, gridApi] = useVbenVxeGrid({ gridOptions, formOptions });

function handleExport() {
  const tableData = gridApi.grid?.getTableData().fullData ?? [];
  exportRowsToExcel(
    '凭证流水_' + new Date().toISOString().slice(0, 10),
    '凭证流水',
    ['凭证号', '日期', '摘要', '业务来源', '金额'],
    tableData.map((e: any) => [
      e.entryNumber ?? '',
      String(e.entryDate ?? '').slice(0, 10),
      e.summary ?? '',
      e.bizRef ?? '',
      centsToYuanLedger(
        (e.lines ?? []).reduce((s: number, l: any) => s + (l.debit ?? 0), 0),
      ),
    ]),
  );
}
</script>

<template>
  <Page auto-content-height>
    <Grid :table-title="$t('menu.finance.journal')">
      <template #toolbar-tools>
        <a-button
          class="mr-2"
          :disabled="rowCount === 0"
          @click="handleExport"
        >
          {{ $t('page.salesRanking.export') }}
        </a-button>
      </template>
      <!-- 分录行放在展开行（与原 a-table expandedRowRender 等价） -->
      <template #expandContent="{ row }">
        <vxe-table :data="row.lines ?? []" :border="false" size="small">
          <vxe-column
            field="accountCode"
            :title="$t('page.journal.account')"
            width="140"
          />
          <vxe-column
            field="summary"
            :title="$t('page.journal.lineSummary')"
          />
          <vxe-column
            field="debit"
            :title="$t('page.journal.debit')"
            align="right"
            width="140"
          >
            <template #default="{ row: line }">
              <span class="tabular-nums">{{
                centsToYuanLedger(line.debit)
              }}</span>
            </template>
          </vxe-column>
          <vxe-column
            field="credit"
            :title="$t('page.journal.credit')"
            align="right"
            width="140"
          >
            <template #default="{ row: line }">
              <span class="tabular-nums">{{
                centsToYuanLedger(line.credit)
              }}</span>
            </template>
          </vxe-column>
        </vxe-table>
      </template>
    </Grid>
  </Page>
</template>
