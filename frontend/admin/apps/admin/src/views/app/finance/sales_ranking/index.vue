<script lang="ts" setup>
import type { EchartsUIType } from '@vben/plugins/echarts';
import type { Dayjs } from 'dayjs';

import { computed, onMounted, ref, shallowRef, watch } from 'vue';

import { Page } from '@vben/common-ui';
import { IconifyIcon, LucideDownload, LucideRotateCcw } from '@vben/icons';
import { EchartsUI, useEcharts } from '@vben/plugins/echarts';

import {
  Button as AButton,
  Card as ACard,
  Empty as AEmpty,
  Progress as AProgress,
  RangePicker as ARangePicker,
  Segmented as ASegmented,
  Select as ASelect,
  Spin as ASpin,
  Tag as ATag,
} from 'ant-design-vue';

import { apiClient, centsToYuan } from '#/api';
import { $t } from '#/locales';
import { getCommonDateRangePresets } from '#/utils/date-presets';
import { exportRowsToExcel } from '#/utils/export-excel';

defineOptions({ name: 'SalesRankingReport' });

interface RankingRow {
  amount?: number | string;
  key?: string;
  label?: string;
  quantity?: number | string;
}

const dimension = ref<'CUSTOMER' | 'SKU'>('SKU');
const dateRange = ref<[Dayjs, Dayjs] | undefined>();
const limit = ref(10);
const loading = ref(false);
const rows = ref<RankingRow[]>([]);

const dimensionOptions = computed(() => [
  { value: 'SKU', label: $t('page.salesRanking.bySku') },
  { value: 'CUSTOMER', label: $t('page.salesRanking.byCustomer') },
]);

const limitOptions = [
  { value: 5, label: 'Top 5' },
  { value: 10, label: 'Top 10' },
  { value: 20, label: 'Top 20' },
  { value: 50, label: 'Top 50' },
];

const totalAmountCents = computed(() =>
  rows.value.reduce((sum, r) => sum + (Number(r.amount) || 0), 0),
);

const totalQuantity = computed(() =>
  rows.value.reduce((sum, r) => sum + (Number(r.quantity) || 0), 0),
);

const topOneRow = computed(() => rows.value[0]);

const topOneShare = computed(() => {
  if (!topOneRow.value || totalAmountCents.value <= 0) return 0;
  return Number(
    ((Number(topOneRow.value.amount ?? 0) / totalAmountCents.value) * 100).toFixed(
      1,
    ),
  );
});

function formatMoney(cents?: null | number | string): string {
  const num = Number(cents ?? 0);
  if (Number.isNaN(num)) return '0.00';
  return (num / 100).toLocaleString('zh-CN', {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  });
}

function formatQty(val?: null | number | string): string {
  const num = Number(val ?? 0);
  if (Number.isNaN(num)) return '0';
  return num.toLocaleString('zh-CN');
}

function getSharePercent(cents?: null | number | string): number {
  if (totalAmountCents.value <= 0) return 0;
  return Number(((Number(cents ?? 0) / totalAmountCents.value) * 100).toFixed(1));
}

function rankTagColor(rank: number): string {
  if (rank === 1) return 'gold';
  if (rank === 2) return 'blue';
  if (rank === 3) return 'orange';
  return 'default';
}

const chartRef = shallowRef<EchartsUIType>();
const { renderEcharts } = useEcharts(chartRef);

function updateChart() {
  if (!rows.value.length) return;
  const chartData = [...rows.value].reverse();
  renderEcharts({
    tooltip: {
      trigger: 'axis',
      axisPointer: { type: 'shadow' },
      valueFormatter: (value: any) =>
        `¥ ${Number(value ?? 0).toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`,
    },
    grid: { top: 12, right: 64, bottom: 24, left: 16, containLabel: true },
    xAxis: {
      type: 'value',
      axisLabel: {
        formatter: (v: number) =>
          v >= 10_000 ? `${(v / 10_000).toFixed(1)}w` : String(v),
      },
    },
    yAxis: {
      type: 'category',
      data: chartData.map((i) => {
        const text = i.label ?? i.key ?? '';
        return text.length > 18 ? `${text.slice(0, 18)}…` : text;
      }),
      axisLabel: { fontSize: 12 },
    },
    series: [
      {
        type: 'bar',
        barMaxWidth: 24,
        data: chartData.map((i) => Number(i.amount ?? 0) / 100),
        itemStyle: {
          borderRadius: [0, 4, 4, 0],
          color: '#3b82f6',
        },
        label: {
          show: true,
          position: 'right',
          formatter: (params: any) =>
            `¥${Number(params.value ?? 0).toLocaleString('zh-CN', { minimumFractionDigits: 0, maximumFractionDigits: 2 })}`,
        },
      },
    ],
  });
}

async function fetchData() {
  loading.value = true;
  try {
    const resp = await apiClient.financeReportService.GetSalesRanking({
      dimension: dimension.value,
      fromDate: dateRange.value?.[0]
        ? dateRange.value[0].startOf('day').toISOString()
        : undefined,
      toDate: dateRange.value?.[1]
        ? dateRange.value[1].endOf('day').toISOString()
        : undefined,
      limit: limit.value,
    } as any);
    rows.value = resp?.items ?? [];
  } finally {
    loading.value = false;
  }
}

function handleReset() {
  dateRange.value = undefined;
  limit.value = 10;
  fetchData();
}

function handleExport() {
  exportRowsToExcel(
    `销售排行_${dimension.value}_${new Date().toISOString().slice(0, 10)}`,
    '销售排行',
    [
      $t('page.salesRanking.rank'),
      $t('page.salesRanking.name'),
      $t('page.salesRanking.quantity'),
      $t('page.salesRanking.amount'),
    ],
    rows.value.map((it, idx) => [
      idx + 1,
      it.label ?? it.key ?? '',
      Number(it.quantity ?? 0),
      centsToYuan(Number(it.amount ?? 0)),
    ]),
  );
}

watch(rows, () => {
  updateChart();
});

onMounted(() => {
  fetchData();
});
</script>

<template>
  <Page>
    <div class="flex flex-col gap-3">
      <!-- 单行筛选栏 -->
      <div class="bg-card border-border rounded-lg border px-4 py-3">
        <div class="flex flex-wrap items-center gap-3">
          <ASegmented
            v-model:value="dimension"
            :options="dimensionOptions"
            @change="fetchData"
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
              v-model:value="dateRange"
              :bordered="false"
              :presets="getCommonDateRangePresets()"
              allow-clear
              class="w-60 !px-1 !py-0.5"
              size="small"
              @change="fetchData"
            />
          </div>

          <ASelect
            v-model:value="limit"
            :options="limitOptions"
            class="w-28"
            @change="fetchData"
          />

          <div class="ml-auto flex shrink-0 items-center gap-2">
            <AButton
              :disabled="loading"
              class="inline-flex items-center gap-1"
              @click="handleReset"
            >
              <template #icon>
                <LucideRotateCcw class="size-3.5" />
              </template>
              {{ $t('ui.button.reset') }}
            </AButton>
            <AButton
              :loading="loading"
              class="inline-flex items-center gap-1"
              type="primary"
              @click="fetchData"
            >
              <template #icon>
                <IconifyIcon class="size-3.5" icon="lucide:search" />
              </template>
              {{ $t('ui.button.search') }}
            </AButton>
            <AButton
              :disabled="rows.length === 0"
              class="inline-flex items-center gap-1"
              @click="handleExport"
            >
              <template #icon>
                <LucideDownload class="size-3.5" />
              </template>
              {{ $t('page.salesRanking.export') }}
            </AButton>
          </div>
        </div>
      </div>

      <!-- KPI 汇总卡片 -->
      <div class="grid grid-cols-2 gap-3 lg:grid-cols-4">
        <div class="bg-card border-border rounded-lg border px-4 py-3.5">
          <div class="text-muted-foreground text-xs">上榜销售总额</div>
          <div
            class="text-foreground mt-1.5 font-mono text-xl font-semibold tabular-nums"
          >
            <span class="text-muted-foreground mr-0.5 text-sm font-normal">¥</span>
            {{ formatMoney(totalAmountCents) }}
          </div>
        </div>

        <div class="bg-card border-border rounded-lg border px-4 py-3.5">
          <div class="text-muted-foreground text-xs">上榜销售总量</div>
          <div
            class="text-foreground mt-1.5 font-mono text-xl font-semibold tabular-nums"
          >
            {{ formatQty(totalQuantity) }}
          </div>
        </div>

        <div class="bg-card border-border rounded-lg border px-4 py-3.5">
          <div class="text-muted-foreground text-xs">Top 1 占比</div>
          <div
            class="text-primary mt-1.5 font-mono text-xl font-semibold tabular-nums"
          >
            {{ topOneShare.toFixed(1) }}%
          </div>
        </div>

        <div class="bg-card border-border rounded-lg border px-4 py-3.5">
          <div class="text-muted-foreground text-xs">上榜数量</div>
          <div
            class="text-foreground mt-1.5 font-mono text-xl font-semibold tabular-nums"
          >
            {{ rows.length }}
          </div>
        </div>
      </div>

      <!-- 表格 + 图表同屏布局 -->
      <ASpin :spinning="loading">
        <div class="grid grid-cols-1 gap-3 xl:grid-cols-12">
          <!-- 排行表 -->
          <ACard
            :body-style="{ padding: 0 }"
            :title="$t('menu.finance.salesRanking')"
            class="xl:col-span-7"
          >
            <div v-if="rows.length > 0" class="overflow-x-auto">
              <table class="w-full text-sm">
                <thead class="bg-muted/40 border-border border-b text-xs">
                  <tr>
                    <th class="w-16 px-3 py-2.5 text-center font-medium">
                      {{ $t('page.salesRanking.rank') }}
                    </th>
                    <th class="px-3 py-2.5 text-left font-medium">
                      {{ $t('page.salesRanking.name') }}
                    </th>
                    <th class="w-24 px-3 py-2.5 text-right font-medium">
                      {{ $t('page.salesRanking.quantity') }}
                    </th>
                    <th class="w-36 px-3 py-2.5 text-right font-medium">
                      {{ $t('page.salesRanking.amount') }}
                    </th>
                    <th class="w-36 px-3 py-2.5 text-left font-medium">占比</th>
                  </tr>
                </thead>
                <tbody class="divide-border divide-y">
                  <tr
                    v-for="(row, idx) in rows"
                    :key="row.key ?? idx"
                    class="hover:bg-muted/30 transition-colors"
                  >
                    <td class="px-3 py-2.5 text-center">
                      <ATag
                        :color="rankTagColor(idx + 1)"
                        class="!m-0 min-w-7 text-center font-mono font-semibold"
                      >
                        {{ idx + 1 }}
                      </ATag>
                    </td>
                    <td class="px-3 py-2.5 font-medium">
                      {{ row.label ?? row.key ?? '—' }}
                    </td>
                    <td class="px-3 py-2.5 text-right font-mono tabular-nums">
                      {{ formatQty(row.quantity) }}
                    </td>
                    <td
                      class="px-3 py-2.5 text-right font-mono font-semibold tabular-nums"
                    >
                      <span class="text-muted-foreground mr-0.5 text-xs font-normal">¥</span>
                      {{ formatMoney(row.amount) }}
                    </td>
                    <td class="px-3 py-2.5">
                      <div class="flex items-center gap-2">
                        <AProgress
                          :percent="getSharePercent(row.amount)"
                          :show-info="false"
                          :stroke-color="idx === 0 ? '#3b82f6' : '#60a5fa'"
                          class="!m-0 flex-1"
                          size="small"
                        />
                        <span
                          class="text-muted-foreground w-12 text-right font-mono text-xs tabular-nums"
                        >
                          {{ getSharePercent(row.amount).toFixed(1) }}%
                        </span>
                      </div>
                    </td>
                  </tr>
                </tbody>
                <tfoot class="bg-muted/30 border-border border-t font-medium">
                  <tr>
                    <td class="px-3 py-2.5 text-center text-xs">合计</td>
                    <td class="text-muted-foreground px-3 py-2.5 text-xs">
                      共 {{ rows.length }} 项
                    </td>
                    <td class="px-3 py-2.5 text-right font-mono tabular-nums">
                      {{ formatQty(totalQuantity) }}
                    </td>
                    <td class="px-3 py-2.5 text-right font-mono tabular-nums">
                      <span class="text-muted-foreground mr-0.5 text-xs font-normal">¥</span>
                      {{ formatMoney(totalAmountCents) }}
                    </td>
                    <td class="text-muted-foreground px-3 py-2.5 font-mono text-xs tabular-nums">
                      100.0%
                    </td>
                  </tr>
                </tfoot>
              </table>
            </div>
            <div v-else class="py-12">
              <AEmpty />
            </div>
          </ACard>

          <!-- 条形图 -->
          <ACard
            :title="$t('page.salesRanking.chartTitle')"
            class="xl:col-span-5"
          >
            <div v-show="rows.length > 0">
              <EchartsUI ref="chartRef" height="360px" />
            </div>
            <div v-if="rows.length === 0" class="py-12">
              <AEmpty />
            </div>
          </ACard>
        </div>
      </ASpin>
    </div>
  </Page>
</template>
