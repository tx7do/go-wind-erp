<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';
import type {
  financeservicev1_TrialBalanceItem as TrialBalanceItem,
} from '#/api/generated/admin/service/v1';

import { computed, ref } from 'vue';

import { Page } from '@vben/common-ui';

import {
  Input as AInput,
  Select as ASelect,
  Switch as ASwitch,
  Tag as ATag,
} from 'ant-design-vue';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import { fetchTrialBalance } from '#/api';
import { $t } from '#/locales';

defineOptions({ name: 'TrialBalanceManagement' });

const allItems = ref<TrialBalanceItem[]>([]);
const totalDebitCents = ref(0);
const totalCreditCents = ref(0);

const keyword = ref('');
const selectedCategory = ref<string | undefined>();
const nonZeroOnly = ref(false);

const categoryOptions = computed(() => {
  const set = new Set<string>();
  for (const item of allItems.value) {
    if (item.category) set.add(item.category);
  }
  return [...set].sort().map((cat) => ({
    label: formatCategory(cat),
    value: cat,
  }));
});

const filteredItems = computed(() => {
  const kw = keyword.value.trim().toLowerCase();
  return allItems.value
    .filter((item) => {
      if (selectedCategory.value && item.category !== selectedCategory.value) {
        return false;
      }
      if (nonZeroOnly.value) {
        const hasVal =
          Number(item.debitTotal ?? 0) !== 0 ||
          Number(item.creditTotal ?? 0) !== 0 ||
          Number(item.balance ?? 0) !== 0;
        if (!hasVal) return false;
      }
      if (kw) {
        const code = (item.accountCode ?? '').toLowerCase();
        const name = (item.accountName ?? '').toLowerCase();
        return code.includes(kw) || name.includes(kw);
      }
      return true;
    })
    .sort((a, b) =>
      String(a.accountCode ?? '').localeCompare(String(b.accountCode ?? '')),
    );
});

const diffCents = computed(() => totalDebitCents.value - totalCreditCents.value);
const isBalanced = computed(() => diffCents.value === 0);

function formatMoney(cents?: null | number | string): string {
  const num = Number(cents ?? 0);
  if (Number.isNaN(num)) return '0.00';
  return (num / 100).toLocaleString('zh-CN', {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  });
}

function formatCategory(cat?: string): string {
  switch ((cat ?? '').toUpperCase()) {
    case 'ASSET': {
      return '资产';
    }
    case 'COST': {
      return '成本';
    }
    case 'EQUITY': {
      return '所有者权益';
    }
    case 'EXPENSE': {
      return '费用/损益';
    }
    case 'INCOME':
    case 'REVENUE': {
      return '收入/损益';
    }
    case 'LIABILITY': {
      return '负债';
    }
    default: {
      return cat || '—';
    }
  }
}

function formatDirection(dir?: string): string {
  const d = (dir ?? '').toUpperCase();
  if (d === 'DEBIT' || d === 'DR') return '借';
  if (d === 'CREDIT' || d === 'CR') return '贷';
  return dir || '—';
}

function directionColor(dir?: string): string {
  const d = (dir ?? '').toUpperCase();
  if (d === 'DEBIT' || d === 'DR') return 'blue';
  if (d === 'CREDIT' || d === 'CR') return 'orange';
  return 'default';
}

const gridOptions: VxeGridProps<TrialBalanceItem> = {
  toolbarConfig: {
    custom: true,
    export: true,
    refresh: true,
    zoom: true,
  },
  height: 'auto',
  exportConfig: {},
  pagerConfig: { enabled: false },
  rowConfig: { isHover: true },
  columnConfig: { resizable: true },
  showFooter: true,
  footerMethod: () => [
    [
      '',
      '合计',
      '',
      '',
      `¥ ${formatMoney(totalDebitCents.value)}`,
      `¥ ${formatMoney(totalCreditCents.value)}`,
      isBalanced.value
        ? '借贷平衡'
        : `差额 ¥ ${formatMoney(diffCents.value)}`,
    ],
  ],
  proxyConfig: {
    ajax: {
      query: async () => {
        const resp = await fetchTrialBalance({} as any);
        allItems.value = resp?.items ?? [];
        totalDebitCents.value = Number(resp?.totalDebit ?? 0);
        totalCreditCents.value = Number(resp?.totalCredit ?? 0);
        return {
          items: filteredItems.value,
          total: filteredItems.value.length,
        };
      },
    },
  },
  columns: [
    {
      title: $t('page.trialBalance.accountCode'),
      field: 'accountCode',
      width: 130,
      className: 'font-mono font-medium',
    },
    {
      title: $t('page.trialBalance.accountName'),
      field: 'accountName',
      minWidth: 200,
    },
    {
      title: '类别',
      field: 'category',
      width: 120,
      align: 'center',
      slots: { default: 'category' },
    },
    {
      title: '方向',
      field: 'balanceDirection',
      width: 90,
      align: 'center',
      slots: { default: 'direction' },
    },
    {
      title: '借方累计（元）',
      field: 'debitTotal',
      width: 165,
      align: 'right',
      slots: { default: 'debitTotal' },
    },
    {
      title: '贷方累计（元）',
      field: 'creditTotal',
      width: 165,
      align: 'right',
      slots: { default: 'creditTotal' },
    },
    {
      title: $t('page.trialBalance.balance'),
      field: 'balance',
      width: 175,
      align: 'right',
      slots: { default: 'balance' },
    },
  ],
};

const [Grid, gridApi] = useVbenVxeGrid({ gridOptions });

function applyLocalFilter() {
  gridApi.grid?.loadData(filteredItems.value);
}
</script>

<template>
  <Page auto-content-height>
    <div class="flex h-full min-h-0 flex-col gap-3">
      <!-- KPI 试算平衡汇总卡片 -->
      <div class="grid grid-cols-2 gap-3 lg:grid-cols-4">
        <div class="bg-card border-border rounded-lg border px-4 py-3.5">
          <div class="text-muted-foreground text-xs">借方累计合计</div>
          <div
            class="text-foreground mt-1.5 font-mono text-xl font-semibold tabular-nums"
          >
            <span class="text-muted-foreground mr-0.5 text-sm font-normal">¥</span>
            {{ formatMoney(totalDebitCents) }}
          </div>
        </div>

        <div class="bg-card border-border rounded-lg border px-4 py-3.5">
          <div class="text-muted-foreground text-xs">贷方累计合计</div>
          <div
            class="text-foreground mt-1.5 font-mono text-xl font-semibold tabular-nums"
          >
            <span class="text-muted-foreground mr-0.5 text-sm font-normal">¥</span>
            {{ formatMoney(totalCreditCents) }}
          </div>
        </div>

        <div
          class="bg-card border-border rounded-lg border px-4 py-3.5"
          :class="isBalanced ? '!border-emerald-500/30' : '!border-red-500/40'"
        >
          <div class="text-muted-foreground text-xs">试算平衡</div>
          <div class="mt-1.5 flex items-center gap-2">
            <ATag :color="isBalanced ? 'green' : 'red'" class="!m-0 text-sm">
              {{ isBalanced ? '借贷平衡' : '借贷不平' }}
            </ATag>
            <span
              v-if="!isBalanced"
              class="font-mono text-sm font-semibold text-red-500 tabular-nums"
            >
              ¥ {{ formatMoney(diffCents) }}
            </span>
          </div>
        </div>

        <div class="bg-card border-border rounded-lg border px-4 py-3.5">
          <div class="text-muted-foreground text-xs">科目数量</div>
          <div
            class="text-foreground mt-1.5 font-mono text-xl font-semibold tabular-nums"
          >
            {{ filteredItems.length }}
            <span
              v-if="filteredItems.length !== allItems.length"
              class="text-muted-foreground ml-1 text-xs font-normal"
            >
              / {{ allItems.length }}
            </span>
          </div>
        </div>
      </div>

      <!-- 科目余额明细表 -->
      <div class="min-h-0 flex-1">
        <Grid :table-title="$t('menu.finance.trialBalance')">
          <template #toolbar-tools>
            <div class="mr-2 flex flex-wrap items-center gap-2">
              <AInput
                v-model:value="keyword"
                allow-clear
                class="w-44"
                placeholder="搜索科目编码或名称"
                size="small"
                @change="applyLocalFilter"
              />
              <ASelect
                v-model:value="selectedCategory"
                :options="categoryOptions"
                allow-clear
                class="w-32"
                placeholder="科目类别"
                size="small"
                @change="applyLocalFilter"
              />
              <label
                class="text-muted-foreground flex cursor-pointer items-center gap-1.5 text-xs whitespace-nowrap"
              >
                <ASwitch
                  v-model:checked="nonZeroOnly"
                  size="small"
                  @change="applyLocalFilter"
                />
                <span>仅看有发生/余额</span>
              </label>
            </div>
          </template>

          <template #category="{ row }">
            <ATag class="!m-0 text-xs">
              {{ formatCategory(row.category) }}
            </ATag>
          </template>

          <template #direction="{ row }">
            <ATag
              :color="directionColor(row.balanceDirection)"
              class="!m-0 text-xs"
            >
              {{ formatDirection(row.balanceDirection) }}
            </ATag>
          </template>

          <template #debitTotal="{ row }">
            <span
              :class="
                Number(row.debitTotal ?? 0) === 0
                  ? 'text-muted-foreground/60'
                  : 'text-foreground'
              "
              class="font-mono tabular-nums"
            >
              {{ formatMoney(row.debitTotal) }}
            </span>
          </template>

          <template #creditTotal="{ row }">
            <span
              :class="
                Number(row.creditTotal ?? 0) === 0
                  ? 'text-muted-foreground/60'
                  : 'text-foreground'
              "
              class="font-mono tabular-nums"
            >
              {{ formatMoney(row.creditTotal) }}
            </span>
          </template>

          <template #balance="{ row }">
            <span
              :class="
                Number(row.balance ?? 0) === 0
                  ? 'text-muted-foreground/60'
                  : Number(row.balance ?? 0) < 0
                    ? 'text-red-500 font-semibold'
                    : 'text-foreground font-semibold'
              "
              class="font-mono tabular-nums"
            >
              <span class="mr-0.5 text-xs opacity-70">¥</span>
              {{ formatMoney(row.balance) }}
            </span>
          </template>
        </Grid>
      </div>
    </div>
  </Page>
</template>
