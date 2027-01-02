<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';
import type { Dayjs } from 'dayjs';

import { computed, onMounted, reactive, ref } from 'vue';

import { Page } from '@vben/common-ui';
import {
  IconifyIcon,
  LucideDownload,
  LucidePrinter,
  LucideRotateCcw,
} from '@vben/icons';
import { $t } from '@vben/locales';

import {
  Button as AButton,
  RangePicker as ARangePicker,
  Segmented as ASegmented,
  Select as ASelect,
  Tag as ATag,
  notification,
} from 'ant-design-vue';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import {
  apiClient,
  centsToYuan,
  fetchListCustomers,
  fetchListSuppliers,
  PaginationQuery,
} from '#/api';
import { getCommonDateRangePresets } from '#/utils/date-presets';
import { exportRowsToExcel } from '#/utils/export-excel';
import { escapeHtml, printHtml } from '#/utils/print';

defineOptions({ name: 'PartnerStatementManagement' });

const form = reactive({
  partnerType: 'CUSTOMER' as 'CUSTOMER' | 'SUPPLIER',
  partnerCode: undefined as string | undefined,
  dateRange: undefined as [Dayjs, Dayjs] | undefined,
});

const partnerOptions = ref<Array<{ label: string; value: string }>>([]);
const partnersLoading = ref(false);
const statement = ref<any>(null);

const partnerTypeOptions = computed(() => [
  { value: 'CUSTOMER', label: $t('page.statement.customer') },
  { value: 'SUPPLIER', label: $t('page.statement.supplier') },
]);

const hasRows = computed(() => (statement.value?.rows ?? []).length > 0);

function formatMoney(cents?: null | number | string): string {
  const num = Number(cents ?? 0);
  if (Number.isNaN(num)) return '0.00';
  return (num / 100).toLocaleString('zh-CN', {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  });
}

async function loadPartners() {
  partnersLoading.value = true;
  try {
    const fetcher =
      form.partnerType === 'CUSTOMER' ? fetchListCustomers : fetchListSuppliers;
    const resp = await fetcher(
      new PaginationQuery({ paging: { page: 1, pageSize: 500 } }),
    );
    partnerOptions.value = (resp?.items ?? [])
      .filter((p: any) => p.enable !== false && p.code)
      .map((p: any) => ({
        label: p.name ? `${p.code} — ${p.name}` : p.code,
        value: p.code,
      }));
    // 首次进入或切换往来类型后自动选中第一条并查询，避免页面空白
    if (!form.partnerCode && partnerOptions.value.length > 0) {
      form.partnerCode = partnerOptions.value[0]?.value;
      if (form.partnerCode) {
        gridApi.query();
      }
    }
  } catch {
    partnerOptions.value = [];
  } finally {
    partnersLoading.value = false;
  }
}

function onTypeChange() {
  form.partnerCode = undefined;
  statement.value = null;
  gridApi.grid?.loadData([]);
  loadPartners();
}

const gridOptions: VxeGridProps<any> = {
  toolbarConfig: { custom: true, refresh: false, zoom: true },
  height: 'auto',
  pagerConfig: { enabled: false },
  rowConfig: { isHover: true },
  columnConfig: { resizable: true },
  showFooter: true,
  footerMethod: () => {
    if (!statement.value) return [];
    return [
      [
        $t('page.aging.total'),
        '',
        '',
        '',
        `¥ ${formatMoney(statement.value.totalDebit)}`,
        `¥ ${formatMoney(statement.value.totalCredit)}`,
      ],
    ];
  },
  proxyConfig: {
    autoLoad: false,
    ajax: {
      query: async () => {
        if (!form.partnerCode) {
          return { items: [], total: 0 };
        }
        const resp = await apiClient.financeReportService.GetPartnerStatement({
          partnerType: form.partnerType,
          partnerCode: form.partnerCode,
          fromDate: form.dateRange?.[0]
            ? form.dateRange[0].startOf('day').toISOString()
            : undefined,
          toDate: form.dateRange?.[1]
            ? form.dateRange[1].endOf('day').toISOString()
            : undefined,
        } as any);
        statement.value = resp;
        const items = (resp?.rows ?? []) as any[];
        return { items, total: items.length };
      },
    },
  },
  columns: [
    {
      title: $t('page.statement.date'),
      field: 'date',
      formatter: ({ cellValue }) =>
        cellValue ? String(cellValue).slice(0, 10) : '—',
      width: 120,
      className: 'font-mono tabular-nums',
    },
    {
      title: $t('page.statement.docType'),
      field: 'docType',
      width: 110,
      align: 'center',
      slots: { default: 'docType' },
    },
    {
      title: $t('page.statement.docRef'),
      field: 'docRef',
      minWidth: 160,
      className: 'font-mono text-xs',
    },
    {
      title: $t('page.statement.summary'),
      field: 'summary',
      minWidth: 220,
      showOverflow: 'tooltip',
    },
    {
      title: $t('page.statement.debit'),
      field: 'debit',
      align: 'right',
      width: 145,
      slots: { default: 'debit' },
    },
    {
      title: $t('page.statement.credit'),
      field: 'credit',
      align: 'right',
      width: 145,
      slots: { default: 'credit' },
    },
  ],
};

// 传入空 formOptions 以确保 Vben Grid 正常渲染 #form 插槽
const [Grid, gridApi] = useVbenVxeGrid({
  formOptions: { schema: [], showDefaultActions: false },
  gridOptions,
});

function load() {
  if (!form.partnerCode) {
    notification.warning({ message: $t('page.statement.partnerRequired') });
    return;
  }
  gridApi.query();
}

function handleReset() {
  form.partnerCode = undefined;
  form.dateRange = undefined;
  statement.value = null;
  gridApi.grid?.loadData([]);
}

onMounted(() => {
  loadPartners();
});

function handleExport() {
  const st = statement.value;
  if (!st) return;
  exportRowsToExcel(
    `对账单_${form.partnerCode}_${new Date().toISOString().slice(0, 10)}`,
    '对账单',
    ['日期', '类型', '单据', '摘要', '发生额（元）', '核销额（元）'],
    (st.rows ?? []).map((r: any) => [
      String(r.date ?? '').slice(0, 10),
      r.docType ?? '',
      r.docRef ?? '',
      r.summary ?? '',
      centsToYuan(Number(r.debit ?? 0)),
      centsToYuan(Number(r.credit ?? 0)),
    ]),
  );
}

function handlePrint() {
  const st = statement.value;
  if (!st) return;
  const partnerLabel =
    partnerOptions.value.find((p) => p.value === form.partnerCode)?.label ??
    form.partnerCode ??
    '';
  const typeLabel =
    form.partnerType === 'CUSTOMER'
      ? $t('page.statement.customer')
      : $t('page.statement.supplier');
  const printTime = new Date().toLocaleString('zh-CN');
  const rows = (st.rows ?? [])
    .map(
      (r: any) =>
        `<tr>
          <td>${escapeHtml(String(r.date ?? '').slice(0, 10))}</td>
          <td>${escapeHtml(r.docType ?? '')}</td>
          <td>${escapeHtml(r.docRef ?? '')}</td>
          <td>${escapeHtml(r.summary ?? '')}</td>
          <td class="num">${escapeHtml(formatMoney(r.debit))}</td>
          <td class="num">${escapeHtml(formatMoney(r.credit))}</td>
        </tr>`,
    )
    .join('');

  const html = `
<div class="doc">
  <div class="doc-body">
    <div class="doc-header">
      <div>
        <div class="doc-brand">GOWIND ERP</div>
        <h1 class="doc-title">${escapeHtml($t('page.statement.title'))}</h1>
      </div>
      <div class="doc-meta">
        <div>${escapeHtml(typeLabel)}：<strong>${escapeHtml(partnerLabel)}</strong></div>
        <div>${escapeHtml($t('page.doc.printTime'))}：${escapeHtml(printTime)}</div>
      </div>
    </div>
    <table class="doc-items">
      <thead><tr>
        <th>${escapeHtml($t('page.statement.date'))}</th>
        <th>${escapeHtml($t('page.statement.docType'))}</th>
        <th>${escapeHtml($t('page.statement.docRef'))}</th>
        <th>${escapeHtml($t('page.statement.summary'))}</th>
        <th class="num">${escapeHtml($t('page.statement.debit'))}</th>
        <th class="num">${escapeHtml($t('page.statement.credit'))}</th>
      </tr></thead>
      <tbody>${rows}</tbody>
    </table>
    <div class="doc-total">
      <span>${escapeHtml($t('page.statement.totalDebit'))}：¥ ${escapeHtml(formatMoney(st.totalDebit))}</span>
      <span>${escapeHtml($t('page.statement.totalCredit'))}：¥ ${escapeHtml(formatMoney(st.totalCredit))}</span>
      <span class="amount">${escapeHtml($t('page.statement.balance'))}：¥ ${escapeHtml(formatMoney(st.balance))}</span>
    </div>
    <table class="doc-sign"><tr>
      <td>${escapeHtml($t('page.doc.sign.creator'))}：<span class="sign-line"></span></td>
      <td>${escapeHtml($t('page.statement.partnerConfirm'))}：<span class="sign-line"></span></td>
    </tr></table>
  </div>
  <div class="doc-footer">
    <span>GoWind ERP · ${escapeHtml($t('page.statement.title'))}</span>
    <span>${escapeHtml(partnerLabel)} · ${escapeHtml(printTime)}</span>
  </div>
</div>`;
  printHtml($t('page.statement.title'), html);
}
</script>

<template>
  <Page auto-content-height>
    <div class="flex h-full min-h-0 flex-col gap-3">
      <!-- 对账汇总 KPI 卡片（查询后展示） -->
      <div v-if="statement" class="grid grid-cols-1 gap-3 sm:grid-cols-3">
        <div class="bg-card border-border rounded-lg border px-4 py-3.5">
          <div class="text-muted-foreground text-xs">
            {{ $t('page.statement.totalDebit') }}
          </div>
          <div
            class="text-foreground mt-1.5 font-mono text-xl font-semibold tabular-nums"
          >
            <span class="text-muted-foreground mr-0.5 text-sm font-normal">¥</span>
            {{ formatMoney(statement.totalDebit) }}
          </div>
        </div>

        <div class="bg-card border-border rounded-lg border px-4 py-3.5">
          <div class="text-muted-foreground text-xs">
            {{ $t('page.statement.totalCredit') }}
          </div>
          <div
            class="mt-1.5 font-mono text-xl font-semibold text-emerald-500 tabular-nums"
          >
            <span class="mr-0.5 text-sm font-normal opacity-80">¥</span>
            {{ formatMoney(statement.totalCredit) }}
          </div>
        </div>

        <div class="bg-card border-border rounded-lg border px-4 py-3.5">
          <div class="text-muted-foreground text-xs">
            {{ $t('page.statement.balance') }}
          </div>
          <div
            :class="
              Number(statement.balance ?? 0) > 0
                ? 'text-amber-500'
                : 'text-foreground'
            "
            class="mt-1.5 font-mono text-xl font-semibold tabular-nums"
          >
            <span class="mr-0.5 text-sm font-normal opacity-80">¥</span>
            {{ formatMoney(statement.balance) }}
          </div>
        </div>
      </div>

      <div class="min-h-0 flex-1">
        <Grid :table-title="$t('menu.finance.statement')">
          <template #form>
            <div class="flex flex-wrap items-center gap-3 pt-0.5 pb-5">
              <ASegmented
                v-model:value="form.partnerType"
                :options="partnerTypeOptions"
                @change="onTypeChange"
              />

              <ASelect
                v-model:value="form.partnerCode"
                :loading="partnersLoading"
                :options="partnerOptions"
                :placeholder="$t('page.statement.partnerPlaceholder')"
                allow-clear
                class="w-72"
                option-filter-prop="label"
                show-search
                @change="() => form.partnerCode && load()"
              />

              <div
                class="bg-muted/40 border-border/80 flex items-center rounded-md border pl-2.5"
              >
                <span
                  class="text-muted-foreground mr-2 shrink-0 text-xs font-medium whitespace-nowrap"
                >
                  {{ $t('ui.dateRange.range') }}
                </span>
                <ARangePicker
                  v-model:value="form.dateRange"
                  :bordered="false"
                  :presets="getCommonDateRangePresets()"
                  allow-clear
                  class="w-60 !px-1 !py-0.5"
                  size="small"
                  @change="() => form.partnerCode && load()"
                />
              </div>

              <div class="ml-auto flex shrink-0 items-center gap-2">
                <AButton
                  class="inline-flex items-center gap-1"
                  @click="handleReset"
                >
                  <template #icon>
                    <LucideRotateCcw class="size-3.5" />
                  </template>
                  {{ $t('ui.button.reset') }}
                </AButton>
                <AButton
                  class="inline-flex items-center gap-1"
                  type="primary"
                  @click="load"
                >
                  <template #icon>
                    <IconifyIcon class="size-3.5" icon="lucide:search" />
                  </template>
                  {{ $t('ui.button.search') }}
                </AButton>
              </div>
            </div>
          </template>

          <template #toolbar-tools>
            <AButton
              :disabled="!hasRows"
              class="mr-2 inline-flex items-center gap-1"
              @click="handleExport"
            >
              <template #icon>
                <LucideDownload class="size-3.5" />
              </template>
              {{ $t('page.salesRanking.export') }}
            </AButton>
            <AButton
              :disabled="!hasRows"
              class="mr-2 inline-flex items-center gap-1"
              @click="handlePrint"
            >
              <template #icon>
                <LucidePrinter class="size-3.5" />
              </template>
              {{ $t('page.purchaseOrder.button.print') }}
            </AButton>
          </template>

          <template #docType="{ row }">
            <ATag class="!m-0 text-xs">{{ row.docType || '—' }}</ATag>
          </template>

          <template #debit="{ row }">
            <span
              :class="
                Number(row.debit ?? 0) === 0
                  ? 'text-muted-foreground/60'
                  : 'text-foreground font-medium'
              "
              class="font-mono tabular-nums"
            >
              {{ formatMoney(row.debit) }}
            </span>
          </template>

          <template #credit="{ row }">
            <span
              :class="
                Number(row.credit ?? 0) === 0
                  ? 'text-muted-foreground/60'
                  : 'text-emerald-500 font-medium'
              "
              class="font-mono tabular-nums"
            >
              {{ formatMoney(row.credit) }}
            </span>
          </template>
        </Grid>
      </div>
    </div>
  </Page>
</template>
