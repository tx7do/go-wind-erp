<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';

import { computed, ref } from 'vue';

import { Page } from '@vben/common-ui';

import {
  Alert as AAlert,
  Progress as AProgress,
  Tag as ATag,
} from 'ant-design-vue';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import { fetchAgingReportAr } from '#/api';
import { $t } from '#/locales';

defineOptions({ name: 'ReceivableAgingReport' });

interface AgingBucketRow {
  bucket: string;
  count: number;
  totalAmount: number;
}

const orderedBuckets = [
  'overdue',
  '0_7',
  '8_30',
  '31_90',
  'over_90',
  'no_due_date',
] as const;

const rows = ref<AgingBucketRow[]>([]);

const totalCount = computed(() =>
  rows.value.reduce((sum, r) => sum + (Number(r.count) || 0), 0),
);

const totalAmountCents = computed(() =>
  rows.value.reduce((sum, r) => sum + (Number(r.totalAmount) || 0), 0),
);

const overdueAmountCents = computed(() => {
  const overdue = rows.value.find((r) => r.bucket === 'overdue');
  return Number(overdue?.totalAmount ?? 0);
});

const overdueRatio = computed(() => {
  if (totalAmountCents.value <= 0) return 0;
  return Number(
    ((overdueAmountCents.value / totalAmountCents.value) * 100).toFixed(1),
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

function getBucketPercent(cents?: null | number | string): number {
  if (totalAmountCents.value <= 0) return 0;
  return Number(
    ((Number(cents ?? 0) / totalAmountCents.value) * 100).toFixed(1),
  );
}

function bucketTagColor(bucket: string): string {
  switch (bucket) {
    case 'overdue': {
      return 'red';
    }
    case '0_7': {
      return 'orange';
    }
    case '8_30': {
      return 'gold';
    }
    case '31_90': {
      return 'blue';
    }
    case 'over_90': {
      return 'purple';
    }
    default: {
      return 'default';
    }
  }
}

function bucketStrokeColor(bucket: string): string {
  switch (bucket) {
    case 'overdue': {
      return '#ef4444';
    }
    case '0_7': {
      return '#f97316';
    }
    case '8_30': {
      return '#eab308';
    }
    case '31_90': {
      return '#3b82f6';
    }
    case 'over_90': {
      return '#a855f7';
    }
    default: {
      return '#64748b';
    }
  }
}

const gridOptions: VxeGridProps<AgingBucketRow> = {
  toolbarConfig: { custom: true, export: true, refresh: true, zoom: true },
  height: 'auto',
  exportConfig: {},
  pagerConfig: { enabled: false },
  rowConfig: { isHover: true },
  showFooter: true,
  footerMethod: () => [
    [
      $t('page.agingAr.total'),
      totalCount.value.toLocaleString('zh-CN'),
      `¥ ${formatMoney(totalAmountCents.value)}`,
      totalAmountCents.value > 0 ? '100.0%' : '0.0%',
    ],
  ],
  proxyConfig: {
    ajax: {
      query: async () => {
        const resp = await fetchAgingReportAr();
        const present = new Map<string, AgingBucketRow>();
        for (const b of resp?.buckets ?? []) {
          if (b?.bucket) {
            present.set(b.bucket, {
              bucket: b.bucket,
              count: Number(b.count ?? 0),
              totalAmount: Number(b.totalAmount ?? 0),
            });
          }
        }
        const items = orderedBuckets.map(
          (label) =>
            present.get(label) ?? {
              bucket: label,
              count: 0,
              totalAmount: 0,
            },
        );
        rows.value = items;
        return { items, total: items.length };
      },
    },
  },
  columns: [
    {
      title: $t('page.agingAr.bucket'),
      field: 'bucket',
      slots: { default: 'bucket' },
      width: 160,
    },
    {
      title: $t('page.agingAr.count'),
      field: 'count',
      width: 120,
      align: 'right',
      className: 'font-mono tabular-nums',
      formatter: ({ cellValue }) =>
        Number(cellValue ?? 0).toLocaleString('zh-CN'),
    },
    {
      title: $t('page.agingAr.totalAmount'),
      field: 'totalAmount',
      width: 200,
      align: 'right',
      slots: { default: 'totalAmount' },
    },
    {
      title: $t('page.agingAr.share'),
      field: 'share',
      minWidth: 240,
      slots: { default: 'share' },
    },
  ],
};

const [Grid] = useVbenVxeGrid({ gridOptions });
</script>

<template>
  <Page auto-content-height>
    <div class="flex h-full min-h-0 flex-col gap-3">
      <!-- 说明提示 -->
      <AAlert
        :message="$t('page.agingAr.disclaimer')"
        class="!rounded-lg"
        show-icon
        type="info"
      />

      <!-- 指标汇总卡片 -->
      <div class="grid grid-cols-2 gap-3 lg:grid-cols-4">
        <div class="bg-card border-border rounded-lg border px-4 py-3.5">
          <div class="text-muted-foreground text-xs">
            {{ $t('page.agingAr.summaryTotalAmount') }}
          </div>
          <div
            class="text-foreground mt-1.5 font-mono text-xl font-semibold tabular-nums"
          >
            <span class="text-muted-foreground mr-0.5 text-sm font-normal">¥</span>
            {{ formatMoney(totalAmountCents) }}
          </div>
        </div>

        <div class="bg-card border-border rounded-lg border px-4 py-3.5">
          <div class="text-muted-foreground text-xs">
            {{ $t('page.agingAr.summaryTotalCount') }}
          </div>
          <div
            class="text-foreground mt-1.5 font-mono text-xl font-semibold tabular-nums"
          >
            {{ totalCount.toLocaleString('zh-CN') }}
          </div>
        </div>

        <div
          :class="overdueAmountCents > 0 ? '!border-red-500/40' : ''"
          class="bg-card border-border rounded-lg border px-4 py-3.5"
        >
          <div class="text-muted-foreground text-xs">
            {{ $t('page.agingAr.summaryOverdueAmount') }}
          </div>
          <div
            :class="
              overdueAmountCents > 0 ? 'text-red-500' : 'text-foreground'
            "
            class="mt-1.5 font-mono text-xl font-semibold tabular-nums"
          >
            <span class="mr-0.5 text-sm font-normal opacity-80">¥</span>
            {{ formatMoney(overdueAmountCents) }}
          </div>
        </div>

        <div class="bg-card border-border rounded-lg border px-4 py-3.5">
          <div class="text-muted-foreground text-xs">
            {{ $t('page.agingAr.summaryOverdueRatio') }}
          </div>
          <div
            :class="
              overdueRatio >= 50
                ? 'text-red-500'
                : overdueRatio > 0
                  ? 'text-amber-500'
                  : 'text-foreground'
            "
            class="mt-1.5 font-mono text-xl font-semibold tabular-nums"
          >
            {{ overdueRatio.toFixed(1) }}%
          </div>
        </div>
      </div>

      <!-- 分桶明细表 -->
      <div class="min-h-0 flex-1">
        <Grid :table-title="$t('page.agingAr.title')">
          <template #bucket="{ row }">
            <ATag :color="bucketTagColor(row.bucket)" class="!m-0">
              {{ $t('page.agingAr.bucketLabel.' + row.bucket) }}
            </ATag>
          </template>

          <template #totalAmount="{ row }">
            <span
              :class="[
                Number(row.totalAmount) <= 0
                  ? 'text-muted-foreground'
                  : row.bucket === 'overdue'
                    ? 'text-red-500 font-semibold'
                    : 'text-foreground font-medium',
              ]"
              class="font-mono tabular-nums"
            >
              <span class="mr-0.5 text-xs opacity-75">¥</span>
              {{ formatMoney(row.totalAmount) }}
            </span>
          </template>

          <template #share="{ row }">
            <div class="flex items-center gap-3 pr-2">
              <AProgress
                :percent="getBucketPercent(row.totalAmount)"
                :show-info="false"
                :stroke-color="bucketStrokeColor(row.bucket)"
                class="!m-0 flex-1"
                size="small"
              />
              <span
                class="text-muted-foreground w-14 text-right font-mono text-xs tabular-nums"
              >
                {{ getBucketPercent(row.totalAmount).toFixed(1) }}%
              </span>
            </div>
          </template>
        </Grid>
      </div>
    </div>
  </Page>
</template>
