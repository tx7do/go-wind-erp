<script lang="ts" setup>
import type { EchartsUIType } from '@vben/plugins/echarts';

import { computed, onMounted, ref, shallowRef, watch } from 'vue';

import { Page } from '@vben/common-ui';
import { LucideDownload, LucideRefreshCw } from '@vben/icons';
import { EchartsUI, useEcharts } from '@vben/plugins/echarts';

import {
  Alert as AAlert,
  Button as AButton,
  Card as ACard,
  Empty as AEmpty,
  Spin as ASpin,
} from 'ant-design-vue';

import { apiClient, centsToYuan } from '#/api';
import { $t } from '#/locales';
import { exportRowsToExcel } from '#/utils/export-excel';

defineOptions({ name: 'ProfitReport' });

interface ProfitRow {
  cogs?: number | string;
  month?: string;
  profit?: number | string;
  revenue?: number | string;
}

const loading = ref(false);
const rows = ref<ProfitRow[]>([]);

const totalRevenueCents = computed(() =>
  rows.value.reduce((sum, r) => sum + (Number(r.revenue) || 0), 0),
);

const totalCogsCents = computed(() =>
  rows.value.reduce((sum, r) => sum + (Number(r.cogs) || 0), 0),
);

const totalProfitCents = computed(() =>
  rows.value.reduce((sum, r) => sum + (Number(r.profit) || 0), 0),
);

const totalMargin = computed(() => {
  if (totalRevenueCents.value <= 0) return null;
  return (totalProfitCents.value / totalRevenueCents.value) * 100;
});

function formatMoney(cents?: null | number | string): string {
  const num = Number(cents ?? 0);
  if (Number.isNaN(num)) return '0.00';
  return (num / 100).toLocaleString('zh-CN', {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  });
}

function rowMargin(row: ProfitRow): null | number {
  const rev = Number(row.revenue ?? 0);
  if (rev <= 0) return null;
  return ((Number(row.profit ?? 0) / rev) * 100);
}

const chartRef = shallowRef<EchartsUIType>();
const { renderEcharts } = useEcharts(chartRef);

function updateChart() {
  if (!rows.value.length) return;
  renderEcharts({
    tooltip: {
      trigger: 'axis',
      axisPointer: { type: 'shadow' },
    },
    legend: {
      top: 0,
      textStyle: { fontSize: 12 },
    },
    grid: { top: 36, right: 20, bottom: 28, left: 20, containLabel: true },
    xAxis: {
      type: 'category',
      data: rows.value.map((r) => r.month ?? ''),
    },
    yAxis: {
      type: 'value',
      axisLabel: {
        formatter: (v: number) =>
          Math.abs(v) >= 10_000 ? `${(v / 10_000).toFixed(1)}w` : String(v),
      },
    },
    series: [
      {
        name: $t('page.profit.revenue'),
        type: 'bar',
        barMaxWidth: 20,
        data: rows.value.map((r) => Number(r.revenue ?? 0) / 100),
        itemStyle: { color: '#3b82f6', borderRadius: [3, 3, 0, 0] },
      },
      {
        name: $t('page.profit.cogs'),
        type: 'bar',
        barMaxWidth: 20,
        data: rows.value.map((r) => Number(r.cogs ?? 0) / 100),
        itemStyle: { color: '#f59e0b', borderRadius: [3, 3, 0, 0] },
      },
      {
        name: $t('page.profit.profit'),
        type: 'line',
        smooth: true,
        symbolSize: 6,
        data: rows.value.map((r) => Number(r.profit ?? 0) / 100),
        itemStyle: { color: '#10b981' },
        lineStyle: { width: 2 },
      },
    ],
  });
}

async function fetchData() {
  loading.value = true;
  try {
    const resp = await apiClient.financeReportService.ProfitReport({});
    rows.value = resp?.items ?? [];
  } finally {
    loading.value = false;
  }
}

function handleExport() {
  exportRowsToExcel(
    `利润报表_${new Date().toISOString().slice(0, 10)}`,
    '利润报表',
    [
      $t('page.profit.month'),
      $t('page.profit.revenue'),
      $t('page.profit.cogs'),
      $t('page.profit.profit'),
      '毛利率(%)',
    ],
    rows.value.map((r) => {
      const m = rowMargin(r);
      return [
        r.month ?? '',
        centsToYuan(Number(r.revenue ?? 0)),
        centsToYuan(Number(r.cogs ?? 0)),
        centsToYuan(Number(r.profit ?? 0)),
        m === null ? '—' : `${m.toFixed(1)}%`,
      ];
    }),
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
      <!-- 免责声明 -->
      <AAlert
        :message="$t('page.profit.disclaimer')"
        class="!rounded-lg"
        show-icon
        type="info"
      />

      <!-- 4 张 KPI 汇总卡片 -->
      <div class="grid grid-cols-2 gap-3 lg:grid-cols-4">
        <div class="bg-card border-border rounded-lg border px-4 py-3.5">
          <div class="text-muted-foreground text-xs">累计收入</div>
          <div
            class="text-foreground mt-1.5 font-mono text-xl font-semibold tabular-nums"
          >
            <span class="text-muted-foreground mr-0.5 text-sm font-normal">¥</span>
            {{ formatMoney(totalRevenueCents) }}
          </div>
        </div>

        <div class="bg-card border-border rounded-lg border px-4 py-3.5">
          <div class="text-muted-foreground text-xs">累计销售成本</div>
          <div
            class="text-foreground mt-1.5 font-mono text-xl font-semibold tabular-nums"
          >
            <span class="text-muted-foreground mr-0.5 text-sm font-normal">¥</span>
            {{ formatMoney(totalCogsCents) }}
          </div>
        </div>

        <div class="bg-card border-border rounded-lg border px-4 py-3.5">
          <div class="text-muted-foreground text-xs">累计利润</div>
          <div
            :class="
              totalProfitCents > 0
                ? 'text-emerald-500'
                : totalProfitCents < 0
                  ? 'text-red-500'
                  : 'text-foreground'
            "
            class="mt-1.5 font-mono text-xl font-semibold tabular-nums"
          >
            <span class="mr-0.5 text-sm font-normal opacity-80">¥</span>
            {{ formatMoney(totalProfitCents) }}
          </div>
        </div>

        <div class="bg-card border-border rounded-lg border px-4 py-3.5">
          <div class="text-muted-foreground text-xs">综合毛利率</div>
          <div
            :class="
              totalMargin === null
                ? 'text-muted-foreground'
                : totalMargin >= 0
                  ? 'text-emerald-500'
                  : 'text-red-500'
            "
            class="mt-1.5 font-mono text-xl font-semibold tabular-nums"
          >
            {{ totalMargin === null ? '—' : `${totalMargin.toFixed(1)}%` }}
          </div>
        </div>
      </div>

      <ASpin :spinning="loading">
        <div class="flex flex-col gap-3">
          <!-- 月度收支与利润趋势图 -->
          <ACard :title="$t('page.profit.title')">
            <template #extra>
              <div class="flex items-center gap-2">
                <AButton
                  :loading="loading"
                  class="inline-flex items-center gap-1"
                  size="small"
                  @click="fetchData"
                >
                  <template #icon>
                    <LucideRefreshCw class="size-3.5" />
                  </template>
                  {{ $t('ui.button.refresh') }}
                </AButton>
                <AButton
                  :disabled="rows.length === 0"
                  class="inline-flex items-center gap-1"
                  size="small"
                  @click="handleExport"
                >
                  <template #icon>
                    <LucideDownload class="size-3.5" />
                  </template>
                  {{ $t('page.salesRanking.export') }}
                </AButton>
              </div>
            </template>

            <div v-show="rows.length > 0">
              <EchartsUI ref="chartRef" height="280px" />
            </div>
            <div v-if="rows.length === 0" class="py-10">
              <AEmpty />
            </div>
          </ACard>

          <!-- 月度明细表 -->
          <ACard :body-style="{ padding: 0 }">
            <div v-if="rows.length > 0" class="overflow-x-auto">
              <table class="w-full text-sm">
                <thead class="bg-muted/40 border-border border-b text-xs">
                  <tr>
                    <th class="w-36 px-4 py-2.5 text-left font-medium">
                      {{ $t('page.profit.month') }}
                    </th>
                    <th class="px-4 py-2.5 text-right font-medium">
                      {{ $t('page.profit.revenue') }}
                    </th>
                    <th class="px-4 py-2.5 text-right font-medium">
                      {{ $t('page.profit.cogs') }}
                    </th>
                    <th class="px-4 py-2.5 text-right font-medium">
                      {{ $t('page.profit.profit') }}
                    </th>
                    <th class="w-32 px-4 py-2.5 text-right font-medium">
                      毛利率
                    </th>
                  </tr>
                </thead>
                <tbody class="divide-border divide-y">
                  <tr
                    v-for="(row, idx) in rows"
                    :key="row.month ?? idx"
                    class="hover:bg-muted/30 transition-colors"
                  >
                    <td class="px-4 py-2.5 font-mono text-xs font-medium">
                      {{ row.month || '—' }}
                    </td>
                    <td
                      :class="
                        Number(row.revenue ?? 0) === 0
                          ? 'text-muted-foreground/60'
                          : 'text-foreground'
                      "
                      class="px-4 py-2.5 text-right font-mono tabular-nums"
                    >
                      {{ formatMoney(row.revenue) }}
                    </td>
                    <td
                      :class="
                        Number(row.cogs ?? 0) === 0
                          ? 'text-muted-foreground/60'
                          : 'text-foreground'
                      "
                      class="px-4 py-2.5 text-right font-mono tabular-nums"
                    >
                      {{ formatMoney(row.cogs) }}
                    </td>
                    <td
                      :class="
                        Number(row.profit ?? 0) > 0
                          ? 'text-emerald-500 font-semibold'
                          : Number(row.profit ?? 0) < 0
                            ? 'text-red-500 font-semibold'
                            : 'text-muted-foreground/60'
                      "
                      class="px-4 py-2.5 text-right font-mono tabular-nums"
                    >
                      {{ formatMoney(row.profit) }}
                    </td>
                    <td
                      :class="
                        rowMargin(row) === null
                          ? 'text-muted-foreground/60'
                          : (rowMargin(row) as number) >= 0
                            ? 'text-emerald-500'
                            : 'text-red-500'
                      "
                      class="px-4 py-2.5 text-right font-mono text-xs tabular-nums"
                    >
                      {{
                        rowMargin(row) === null
                          ? '—'
                          : `${(rowMargin(row) as number).toFixed(1)}%`
                      }}
                    </td>
                  </tr>
                </tbody>
                <tfoot class="bg-muted/30 border-border border-t font-medium">
                  <tr>
                    <td class="px-4 py-2.5 text-xs">合计</td>
                    <td class="px-4 py-2.5 text-right font-mono tabular-nums">
                      <span class="text-muted-foreground mr-0.5 text-xs font-normal">¥</span>
                      {{ formatMoney(totalRevenueCents) }}
                    </td>
                    <td class="px-4 py-2.5 text-right font-mono tabular-nums">
                      <span class="text-muted-foreground mr-0.5 text-xs font-normal">¥</span>
                      {{ formatMoney(totalCogsCents) }}
                    </td>
                    <td
                      :class="
                        totalProfitCents > 0
                          ? 'text-emerald-500'
                          : totalProfitCents < 0
                            ? 'text-red-500'
                            : 'text-foreground'
                      "
                      class="px-4 py-2.5 text-right font-mono tabular-nums"
                    >
                      <span class="mr-0.5 text-xs font-normal opacity-80">¥</span>
                      {{ formatMoney(totalProfitCents) }}
                    </td>
                    <td
                      class="px-4 py-2.5 text-right font-mono text-xs tabular-nums"
                    >
                      {{
                        totalMargin === null
                          ? '—'
                          : `${totalMargin.toFixed(1)}%`
                      }}
                    </td>
                  </tr>
                </tfoot>
              </table>
            </div>
            <div v-else class="py-10">
              <AEmpty />
            </div>
          </ACard>
        </div>
      </ASpin>
    </div>
  </Page>
</template>
