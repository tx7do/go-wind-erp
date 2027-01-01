<script lang="ts" setup>
import { computed, onMounted, ref, shallowRef, watch } from 'vue';
import { useRouter } from 'vue-router';

import type { EchartsUIType } from '@vben/plugins/echarts';

import {
  LucideArrowRight,
  LucideBuilding,
  LucideCoins,
  LucideInbox,
  LucideNotebookPen,
  LucidePencil,
  LucideRefreshCw,
  LucideTrendingDown,
  LucideTrendingUp,
  LucideWallet,
} from '@vben/icons';
import { EchartsUI, useEcharts } from '@vben/plugins/echarts';
import { usePreferences } from '@vben/preferences';

import { notification } from 'ant-design-vue';
import { VxeColumn, VxeTable } from '@vben/plugins/vxe-table';

import {
  centsToYuan,
  fetchFinanceSummary,
  fetchListStockLots,
  fetchMovementTrend,
  fetchStockQuantOverview,
  formatLotExpiry,
  PaginationQuery,
  type financeservicev1_FinanceSummaryResponse as FinanceSummary,
  type inventoryservicev1_MovementTrendResponse as MovementTrendResponse,
  type inventoryservicev1_StockQuantOverview as StockQuantOverview,
} from '#/api';
import { $t } from '#/locales';

defineOptions({ name: 'Analytics' });

const router = useRouter();
const { isDark } = usePreferences();

const trendChartRef = shallowRef<EchartsUIType>();
const financeChartRef = shallowRef<EchartsUIType>();
const { renderEcharts: renderTrendChart } = useEcharts(trendChartRef);
const { renderEcharts: renderFinanceChart } = useEcharts(financeChartRef);

const loading = ref(true);
const overview = ref<StockQuantOverview>();
const trend = ref<MovementTrendResponse>();
const summary = ref<FinanceSummary>();
const expiringLots = ref<any[]>([]);

const profitMargin = computed(() => {
  const rev = Number(summary.value?.revenueMonth ?? 0);
  const prof = Number(summary.value?.profitMonth ?? 0);
  if (rev <= 0) return null;
  return ((prof / rev) * 100).toFixed(1);
});

const netArAp = computed(() => {
  const ar = Number(summary.value?.arBalance ?? 0);
  const ap = Number(summary.value?.apBalance ?? 0);
  return centsToYuan(ar - ap);
});

const financeCards = computed(() => [
  {
    key: 'revenueMonth',
    label: $t('page.dashboard.revenueMonth'),
    icon: LucideTrendingUp,
    color: '#16a34a',
    value: centsToYuan(summary.value?.revenueMonth ?? 0),
    sub: $t('page.dashboard.currentMonth'),
  },
  {
    key: 'cogsMonth',
    label: $t('page.dashboard.cogsMonth'),
    icon: LucideTrendingDown,
    color: '#f97316',
    value: centsToYuan(summary.value?.cogsMonth ?? 0),
    sub: $t('page.dashboard.currentMonth'),
  },
  {
    key: 'profitMonth',
    label: $t('page.dashboard.profitMonth'),
    icon: LucideCoins,
    color: '#2563eb',
    value: centsToYuan(summary.value?.profitMonth ?? 0),
    sub:
      profitMargin.value !== null
        ? `${$t('page.dashboard.grossMargin')} ${profitMargin.value}%`
        : $t('page.dashboard.currentMonth'),
  },
  {
    key: 'arApBalance',
    label: $t('page.dashboard.arApNet'),
    icon: LucideWallet,
    color: '#7c3aed',
    value: netArAp.value,
    sub: `AR ${centsToYuan(summary.value?.arBalance ?? 0)} / AP ${centsToYuan(summary.value?.apBalance ?? 0)}`,
  },
]);

const inventoryCards = computed(() => [
  {
    key: 'warehouseCount',
    label: $t('page.dashboard.warehouseCount'),
    icon: LucideBuilding,
    color: '#1677ff',
    value: overview.value?.warehouseCount ?? '-',
  },
  {
    key: 'skuCount',
    label: $t('page.dashboard.skuCount'),
    icon: LucideInbox,
    color: '#0891b2',
    value: overview.value?.skuCount ?? '-',
  },
  {
    key: 'totalQuantity',
    label: $t('page.dashboard.totalQuantity'),
    icon: LucideNotebookPen,
    color: '#4f46e5',
    value: overview.value?.totalQuantity ?? '-',
  },
  {
    key: 'movementCount',
    label: $t('page.dashboard.movementCount'),
    icon: LucidePencil,
    color: '#ea580c',
    value: overview.value?.movementCount ?? '-',
  },
]);

const expiringColumns = [
  { title: $t('page.stockLot.name'), dataIndex: 'name', ellipsis: true },
  { title: $t('page.stockLot.skuCode'), dataIndex: 'skuCode', width: 140 },
  { title: $t('page.stockLot.expiryDate'), dataIndex: 'expiryDate', width: 120 },
  {
    title: $t('page.stockLot.remainingQuantity'),
    dataIndex: 'remainingQuantity',
    width: 90,
    align: 'right' as const,
  },
];

const lowStockColumns = [
  { title: $t('page.stockQuant.locationId'), dataIndex: 'locationId', width: 110 },
  { title: $t('page.stockQuant.productCode'), dataIndex: 'productCode', ellipsis: true },
  {
    title: $t('page.stockQuant.quantity'),
    dataIndex: 'quantity',
    width: 100,
    align: 'right' as const,
  },
];

function drawTrend() {
  const pts = (trend.value?.points ?? []).filter(
    (p) => p.date !== undefined && p.count !== undefined,
  );
  if (!pts.length) return;
  const dark = isDark.value;
  renderTrendChart({
    tooltip: {
      trigger: 'axis',
      backgroundColor: dark ? '#161f30' : '#ffffff',
      borderColor: dark ? '#263349' : '#e5eaf2',
      textStyle: { color: dark ? '#f8fafc' : '#0f172a' },
    },
    grid: { top: 24, right: 20, bottom: 28, left: 44 },
    xAxis: {
      type: 'category',
      boundaryGap: false,
      data: pts.map((p) => p.date as string),
      axisLine: { lineStyle: { color: dark ? '#263349' : '#e2e8f0' } },
      axisLabel: { color: dark ? '#94a3b8' : '#64748b' },
    },
    yAxis: {
      type: 'value',
      minInterval: 1,
      axisLabel: { color: dark ? '#94a3b8' : '#64748b' },
      splitLine: {
        lineStyle: {
          color: dark ? 'rgba(148,163,184,0.12)' : 'rgba(15,23,42,0.06)',
        },
      },
    },
    series: [
      {
        name: $t('page.dashboard.movementCount'),
        type: 'line',
        smooth: true,
        symbolSize: 6,
        lineStyle: { color: '#2563eb', width: 2.5 },
        itemStyle: { color: '#2563eb' },
        areaStyle: {
          color: {
            type: 'linear',
            x: 0,
            y: 0,
            x2: 0,
            y2: 1,
            colorStops: [
              { offset: 0, color: 'rgba(37, 99, 235, 0.28)' },
              { offset: 1, color: 'rgba(37, 99, 235, 0.02)' },
            ],
          },
        },
        data: pts.map((p) => p.count as number),
      },
    ],
  });
}

function drawFinance() {
  const dark = isDark.value;
  const rev = Number(summary.value?.revenueMonth ?? 0) / 100;
  const cogs = Number(summary.value?.cogsMonth ?? 0) / 100;
  const prof = Number(summary.value?.profitMonth ?? 0) / 100;
  const ar = Number(summary.value?.arBalance ?? 0) / 100;
  const ap = Number(summary.value?.apBalance ?? 0) / 100;

  renderFinanceChart({
    tooltip: {
      trigger: 'axis',
      axisPointer: { type: 'shadow' },
      backgroundColor: dark ? '#161f30' : '#ffffff',
      borderColor: dark ? '#263349' : '#e5eaf2',
      textStyle: { color: dark ? '#f8fafc' : '#0f172a' },
    },
    grid: { top: 12, right: 20, bottom: 16, left: 12, containLabel: true },
    xAxis: {
      type: 'value',
      axisLabel: { color: dark ? '#94a3b8' : '#64748b' },
      splitLine: {
        lineStyle: {
          color: dark ? 'rgba(148,163,184,0.12)' : 'rgba(15,23,42,0.06)',
        },
      },
    },
    yAxis: {
      type: 'category',
      data: [
        $t('page.dashboard.apBalance'),
        $t('page.dashboard.arBalance'),
        $t('page.dashboard.profitShort'),
        $t('page.dashboard.cogsShort'),
        $t('page.dashboard.revenueShort'),
      ],
      axisLine: { lineStyle: { color: dark ? '#263349' : '#e2e8f0' } },
      axisLabel: { color: dark ? '#cbd5e1' : '#334155', width: 72, overflow: 'truncate' },
    },
    series: [
      {
        type: 'bar',
        barMaxWidth: 22,
        itemStyle: { borderRadius: [0, 6, 6, 0] },
        data: [
          { value: ap, itemStyle: { color: '#7c3aed' } },
          { value: ar, itemStyle: { color: '#0891b2' } },
          { value: prof, itemStyle: { color: '#2563eb' } },
          { value: cogs, itemStyle: { color: '#f97316' } },
          { value: rev, itemStyle: { color: '#16a34a' } },
        ],
      },
    ],
  });
}

async function loadAll() {
  loading.value = true;
  try {
    await Promise.allSettled([
      fetchStockQuantOverview({}).then((res) => {
        overview.value = res;
      }),
      fetchFinanceSummary().then((res) => {
        summary.value = res;
      }),
      fetchMovementTrend().then((res) => {
        trend.value = res;
      }),
      fetchListStockLots(
        new PaginationQuery({
          paging: { page: 1, pageSize: 50 },
          formValues: { lotStatus: 'LOT_EXPIRING' },
        }),
      ).then((res) => {
        expiringLots.value = (res?.items ?? []).filter(
          (l: any) => (l.remainingQuantity ?? 0) > 0,
        );
      }),
    ]);
    drawTrend();
    drawFinance();
  } catch {
    notification.error({
      message: $t('ui.notification.operation_failed'),
    });
  } finally {
    loading.value = false;
  }
}

watch(isDark, () => {
  drawTrend();
  drawFinance();
});

onMounted(() => {
  loadAll();
});
</script>

<template>
  <div class="space-y-4 p-4 sm:p-5">
    <!-- 顶部标题栏 -->
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h1 class="text-foreground m-0 text-xl font-semibold tracking-tight">
          {{ $t('page.dashboard.analytics') }}
        </h1>
        <p class="text-muted-foreground mb-0 mt-0.5 text-sm">
          {{ $t('page.dashboard.analyticsSubtitle') }}
        </p>
      </div>
      <div class="flex items-center gap-2">
        <a-button @click="router.push('/workbench')">
          {{ $t('page.dashboard.workbench') }}
        </a-button>
        <a-button type="primary" :loading="loading" @click="loadAll">
          <template #icon>
            <LucideRefreshCw class="h-4 w-4" />
          </template>
          {{ $t('common.refresh') }}
        </a-button>
      </div>
    </div>

    <a-spin :spinning="loading">
      <!-- 经营财务 KPI -->
      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <div
          v-for="card in financeCards"
          :key="card.key"
          class="bg-card border-border rounded-xl border p-5 transition-colors hover:border-[hsl(var(--primary)/40%)]"
        >
          <div class="flex items-start justify-between gap-3">
            <div class="min-w-0">
              <div class="text-muted-foreground text-xs font-medium">
                {{ card.label }}
              </div>
              <div
                class="text-foreground mt-2 truncate text-2xl font-bold tabular-nums"
              >
                {{ card.value }}
              </div>
              <div class="text-muted-foreground mt-1.5 truncate text-xs">
                {{ card.sub }}
              </div>
            </div>
            <div
              class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl"
              :style="{ backgroundColor: `${card.color}1a` }"
            >
              <component
                :is="card.icon"
                class="h-5 w-5"
                :style="{ color: card.color }"
              />
            </div>
          </div>
        </div>
      </div>

      <!-- 仓储库存 KPI -->
      <div class="mt-4 grid grid-cols-2 gap-4 lg:grid-cols-4">
        <div
          v-for="card in inventoryCards"
          :key="card.key"
          class="bg-card border-border flex items-center gap-3.5 rounded-xl border p-4"
        >
          <div
            class="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg"
            :style="{ backgroundColor: `${card.color}1a` }"
          >
            <component
              :is="card.icon"
              class="h-5 w-5"
              :style="{ color: card.color }"
            />
          </div>
          <div class="min-w-0">
            <div class="text-muted-foreground truncate text-xs">
              {{ card.label }}
            </div>
            <div class="text-foreground text-xl font-bold tabular-nums">
              {{ card.value }}
            </div>
          </div>
        </div>
      </div>

      <!-- 图表双栏 -->
      <div class="mt-4 grid grid-cols-1 gap-4 lg:grid-cols-12">
        <div class="bg-card border-border rounded-xl border p-5 lg:col-span-8">
          <div class="mb-3 flex items-center justify-between">
            <h2 class="text-foreground m-0 text-base font-semibold">
              {{ $t('page.dashboard.movementTrendTitle') }}
            </h2>
            <a-button
              type="link"
              size="small"
              class="!px-0"
              @click="router.push('/wms/stock-pickings')"
            >
              {{ $t('page.dashboard.viewAll') }}
              <LucideArrowRight class="ml-1 inline h-3.5 w-3.5" />
            </a-button>
          </div>
          <EchartsUI ref="trendChartRef" height="300px" />
        </div>

        <div class="bg-card border-border rounded-xl border p-5 lg:col-span-4">
          <div class="mb-3 flex items-center justify-between">
            <h2 class="text-foreground m-0 text-base font-semibold">
              {{ $t('page.dashboard.financeCompareTitle') }}
            </h2>
            <a-button
              type="link"
              size="small"
              class="!px-0"
              @click="router.push('/finance/profit')"
            >
              {{ $t('page.dashboard.details') }}
            </a-button>
          </div>
          <EchartsUI ref="financeChartRef" height="300px" />
        </div>
      </div>

      <!-- 风险预警表格双栏 -->
      <div class="mt-4 grid grid-cols-1 gap-4 lg:grid-cols-12">
        <div class="bg-card border-border rounded-xl border lg:col-span-6">
          <div
            class="border-border flex items-center justify-between border-b px-5 py-3.5"
          >
            <h2 class="text-foreground m-0 text-base font-semibold">
              {{ $t('page.dashboard.lowStockTitle') }}
            </h2>
            <a-button
              type="link"
              size="small"
              class="!px-0"
              @click="router.push('/wms/stock-quants')"
            >
              {{ $t('page.dashboard.viewAll') }}
            </a-button>
          </div>
          <vxe-table
            :data="overview?.lowStockItems ?? []"
            :border="false"
            size="small"
            show-overflow
            :empty-text="$t('page.dashboard.lowStockEmpty')"
          >
            <vxe-column
              field="locationId"
              :title="$t('page.stockQuant.locationId')"
              width="110"
            />
            <vxe-column
              field="productCode"
              :title="$t('page.stockQuant.productCode')"
            />
            <vxe-column
              field="quantity"
              :title="$t('page.stockQuant.quantity')"
              width="100"
              align="right"
            >
              <template #default="{ row }">
                <span class="font-semibold tabular-nums text-red-500">
                  {{ row.quantity }}
                </span>
              </template>
            </vxe-column>
          </vxe-table>
        </div>

        <div class="bg-card border-border rounded-xl border lg:col-span-6">
          <div
            class="border-border flex items-center justify-between border-b px-5 py-3.5"
          >
            <h2 class="text-foreground m-0 text-base font-semibold">
              {{ $t('page.dashboard.expiringLotsTitle') }}
            </h2>
            <span class="text-xs font-medium text-orange-500">
              {{
                $t('page.dashboard.expiringLotsCount', {
                  count: expiringLots.length,
                })
              }}
            </span>
          </div>
          <vxe-table
            :data="expiringLots"
            :border="false"
            size="small"
            show-overflow
            :empty-text="$t('common.noData')"
          >
            <vxe-column field="name" :title="$t('page.stockLot.name')" />
            <vxe-column
              field="skuCode"
              :title="$t('page.stockLot.skuCode')"
              width="140"
            />
            <vxe-column
              field="expiryDate"
              :title="$t('page.stockLot.expiryDate')"
              width="120"
            >
              <template #default="{ row }">
                <a-tag color="orange" class="!m-0">
                  {{ formatLotExpiry(row.expiryDate) }}
                </a-tag>
              </template>
            </vxe-column>
            <vxe-column
              field="remainingQuantity"
              :title="$t('page.stockLot.remainingQuantity')"
              width="90"
              align="right"
            >
              <template #default="{ row }">
                <span class="font-semibold tabular-nums">
                  {{ row.remainingQuantity }}
                </span>
              </template>
            </vxe-column>
          </vxe-table>
        </div>
      </div>
    </a-spin>
  </div>
</template>
