<script lang="ts" setup>
import { computed, onMounted, ref } from 'vue';
import { useRouter } from 'vue-router';

import {
  LucideArrowRight,
  LucideBell,
  LucideCheckCircle2,
  LucideClipboardCheck,
  LucideFileBarChart2,
  LucidePackageCheck,
  LucideRefreshCw,
  LucideShoppingBag,
  LucideShoppingCart,
  LucideTrendingUp,
  LucideWallet,
  LucideWarehouse,
} from '@vben/icons';
import { preferences } from '@vben/preferences';
import { useUserStore } from '@vben/stores';

import { Segmented as ASegmented } from 'ant-design-vue';

import {
  centsToYuan,
  fetchFinanceSummary,
  fetchListApprovalRequests,
  fetchListStockLots,
  fetchListStockPickings,
  fetchListUserInbox,
  fetchStockQuantOverview,
  formatLotExpiry,
  PaginationQuery,
  pickingTypeToColor,
  pickingTypeToName,
  type financeservicev1_FinanceSummaryResponse as FinanceSummary,
  type inventoryservicev1_StockQuantOverview as StockQuantOverview,
} from '#/api';
import UserAvatar from '#/components/UserAvatar/index.vue';
import { $t } from '#/locales';

defineOptions({ name: 'Workbench' });

const router = useRouter();
const userStore = useUserStore();

const loading = ref(false);
const alertTab = ref<'lowStock' | 'expiring'>('lowStock');

const overview = ref<StockQuantOverview>();
const summary = ref<FinanceSummary>();
const approvals = ref<any[]>([]);
const pickings = ref<any[]>([]);
const expiringLots = ref<any[]>([]);
const inboxMessages = ref<any[]>([]);

const displayName = computed(
  () =>
    userStore.userInfo?.realname ||
    userStore.userInfo?.username ||
    $t('page.dashboard.defaultUser'),
);

const avatarUrl = computed(
  () => userStore.userInfo?.avatar || preferences.app.defaultAvatar,
);

const greeting = computed(() => {
  const hour = new Date().getHours();
  if (hour < 6) return $t('page.dashboard.greetingNight');
  if (hour < 12) return $t('page.dashboard.greetingMorning');
  if (hour < 14) return $t('page.dashboard.greetingNoon');
  if (hour < 18) return $t('page.dashboard.greetingAfternoon');
  return $t('page.dashboard.greetingEvening');
});

const sortedApprovals = computed(() =>
  [...approvals.value].sort((a, b) => {
    const ap = (a.status || '').toUpperCase().includes('PENDING') ? 0 : 1;
    const bp = (b.status || '').toUpperCase().includes('PENDING') ? 0 : 1;
    return ap - bp;
  }),
);

const todayLabel = computed(() => {
  const now = new Date();
  const datePart = new Intl.DateTimeFormat(undefined, {
    year: 'numeric',
    month: 'long',
    day: 'numeric',
  }).format(now);
  const weekPart = new Intl.DateTimeFormat(undefined, {
    weekday: 'long',
  }).format(now);
  return `${datePart} · ${weekPart}`;
});

const lowStockItems = computed(() => overview.value?.lowStockItems ?? []);

const pendingApprovalCount = computed(
  () =>
    approvals.value.filter((r) =>
      (r.status || '').toUpperCase().includes('PENDING'),
    ).length,
);

function statusLabel(status?: string): string {
  const s = (status || '').toUpperCase();
  if (s.includes('PENDING') || s.includes('WAIT'))
    return $t('page.dashboard.statusPending');
  if (s.includes('APPROVED')) return $t('page.dashboard.statusApproved');
  if (s.includes('REJECT')) return $t('page.dashboard.statusRejected');
  if (s.includes('DONE') || s.includes('COMPLETED'))
    return $t('page.dashboard.statusDone');
  if (s.includes('CANCEL')) return $t('page.dashboard.statusCancelled');
  if (s.includes('DRAFT')) return $t('page.dashboard.statusDraft');
  if (s.includes('READY')) return $t('page.dashboard.statusReady');
  return status || '-';
}

const quickActions = computed(() => [
  {
    key: 'purchaseOrders',
    label: $t('menu.procurement.purchaseOrder'),
    desc: $t('page.dashboard.qaPurchaseDesc'),
    icon: LucideShoppingCart,
    color: '#2563eb',
    path: '/procurement/purchase-orders',
  },
  {
    key: 'salesOrders',
    label: $t('menu.sales.salesOrder'),
    desc: $t('page.dashboard.qaSalesDesc'),
    icon: LucideShoppingBag,
    color: '#0891b2',
    path: '/sales/sales-orders',
  },
  {
    key: 'stockPickings',
    label: $t('menu.wms.stockPicking'),
    desc: $t('page.dashboard.qaPickingDesc'),
    icon: LucidePackageCheck,
    color: '#7c3aed',
    path: '/wms/stock-pickings',
  },
  {
    key: 'stockQuants',
    label: $t('menu.wms.stockQuant'),
    desc: $t('page.dashboard.qaQuantDesc'),
    icon: LucideWarehouse,
    color: '#0d9488',
    path: '/wms/stock-quants',
  },
  {
    key: 'approvals',
    label: $t('menu.approval.request'),
    desc: $t('page.dashboard.qaApprovalDesc'),
    icon: LucideClipboardCheck,
    color: '#ea580c',
    path: '/approval/requests',
  },
  {
    key: 'receivables',
    label: $t('menu.finance.receivable'),
    desc: $t('page.dashboard.qaReceivableDesc'),
    icon: LucideTrendingUp,
    color: '#16a34a',
    path: '/finance/receivables',
  },
  {
    key: 'payables',
    label: $t('menu.finance.payable'),
    desc: $t('page.dashboard.qaPayableDesc'),
    icon: LucideWallet,
    color: '#dc2626',
    path: '/finance/payables',
  },
  {
    key: 'profit',
    label: $t('menu.finance.profit'),
    desc: $t('page.dashboard.qaProfitDesc'),
    icon: LucideFileBarChart2,
    color: '#4f46e5',
    path: '/finance/profit',
  },
]);

function navigate(path: string) {
  router.push(path);
}

function statusTagColor(status?: string): string {
  const s = (status || '').toUpperCase();
  if (s.includes('APPROVED') || s.includes('DONE') || s.includes('COMPLETED'))
    return 'success';
  if (s.includes('PENDING') || s.includes('WAIT') || s.includes('READY'))
    return 'processing';
  if (s.includes('REJECT') || s.includes('CANCEL')) return 'error';
  return 'default';
}

function formatDateTime(val?: string) {
  if (!val) return '-';
  const d = new Date(val);
  if (Number.isNaN(d.getTime())) return val;
  return d.toLocaleString(undefined, {
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  });
}

async function loadAll() {
  loading.value = true;
  await Promise.allSettled([
    fetchStockQuantOverview({}).then((res) => {
      overview.value = res;
    }),
    fetchFinanceSummary().then((res) => {
      summary.value = res;
    }),
    fetchListApprovalRequests(
      new PaginationQuery({ paging: { page: 1, pageSize: 5 } }),
    ).then((res) => {
      approvals.value = res?.items ?? [];
    }),
    fetchListStockPickings(
      new PaginationQuery({ paging: { page: 1, pageSize: 5 } }),
    ).then((res) => {
      pickings.value = res?.items ?? [];
    }),
    fetchListStockLots(
      new PaginationQuery({
        paging: { page: 1, pageSize: 10 },
        formValues: { lotStatus: 'LOT_EXPIRING' },
      }),
    ).then((res) => {
      expiringLots.value = (res?.items ?? []).filter(
        (l: any) => (l.remainingQuantity ?? 0) > 0,
      );
    }),
    fetchListUserInbox(
      new PaginationQuery({ paging: { page: 1, pageSize: 4 } }),
    ).then((res) => {
      inboxMessages.value = res?.items ?? [];
    }),
  ]);
  loading.value = false;
}

onMounted(() => {
  loadAll();
});
</script>

<template>
  <div class="space-y-4 p-4 sm:p-5">
    <!-- 顶部欢迎横幅 -->
    <div
      class="bg-card border-border flex flex-col gap-5 rounded-xl border p-5 sm:p-6 lg:flex-row lg:items-center lg:justify-between"
    >
      <div class="flex items-center gap-4">
        <UserAvatar
          :size="56"
          :user="userStore.userInfo"
          :name="displayName"
          class="border-border shrink-0 border"
        />
        <div class="min-w-0">
          <div class="flex flex-wrap items-center gap-3">
            <h1
              class="text-foreground m-0 truncate text-xl font-semibold tracking-tight sm:text-2xl"
            >
              {{ greeting }}，{{ displayName }}
            </h1>
            <span
              class="text-muted-foreground border-border bg-muted/60 rounded-full border px-2.5 py-0.5 text-xs"
            >
              {{ todayLabel }}
            </span>
          </div>
          <p class="text-muted-foreground mb-0 mt-1 text-sm">
            {{ $t('page.dashboard.workbenchSubtitle') }}
          </p>
        </div>
      </div>

      <div class="flex flex-wrap items-center gap-4 sm:gap-6">
        <div
          class="min-w-[68px] cursor-pointer text-center transition-opacity hover:opacity-80"
          @click="navigate('/approval/requests')"
        >
          <div class="text-muted-foreground text-xs">
            {{ $t('page.dashboard.pendingApprovalsStat') }}
          </div>
          <div class="text-foreground mt-0.5 text-2xl font-bold tabular-nums">
            {{ pendingApprovalCount }}
          </div>
        </div>
        <div class="bg-border hidden h-9 w-px sm:block"></div>
        <div
          class="min-w-[68px] cursor-pointer text-center transition-opacity hover:opacity-80"
          @click="
            alertTab = 'lowStock';
            navigate('/wms/stock-quants');
          "
        >
          <div class="text-muted-foreground text-xs">
            {{ $t('page.dashboard.lowStockStat') }}
          </div>
          <div
            class="mt-0.5 text-2xl font-bold tabular-nums"
            :class="
              lowStockItems.length > 0 ? 'text-red-500' : 'text-foreground'
            "
          >
            {{ lowStockItems.length }}
          </div>
        </div>
        <div class="bg-border hidden h-9 w-px sm:block"></div>
        <div
          class="min-w-[68px] cursor-pointer text-center transition-opacity hover:opacity-80"
          @click="navigate('/wms/stock-lots')"
        >
          <div class="text-muted-foreground text-xs">
            {{ $t('page.dashboard.expiringStat') }}
          </div>
          <div
            class="mt-0.5 text-2xl font-bold tabular-nums"
            :class="
              expiringLots.length > 0 ? 'text-orange-500' : 'text-foreground'
            "
          >
            {{ expiringLots.length }}
          </div>
        </div>
        <a-button :loading="loading" @click="loadAll">
          <template #icon>
            <LucideRefreshCw class="h-4 w-4" />
          </template>
          {{ $t('common.refresh') }}
        </a-button>
      </div>
    </div>

    <!-- 主体双栏网格 -->
    <div class="grid grid-cols-1 gap-4 lg:grid-cols-12">
      <!-- 左侧 8 列：快捷入口 + 待审批 + 近期出入库 -->
      <div class="space-y-4 lg:col-span-8">
        <!-- 快捷入口 -->
        <div class="bg-card border-border rounded-xl border p-5">
          <div class="mb-4 flex items-center justify-between">
            <h2 class="text-foreground m-0 text-base font-semibold">
              {{ $t('page.dashboard.quickActions') }}
            </h2>
            <a-button
              type="link"
              size="small"
              class="!px-0"
              @click="navigate('/analytics')"
            >
              {{ $t('page.dashboard.goAnalytics') }}
              <LucideArrowRight class="ml-1 inline h-3.5 w-3.5" />
            </a-button>
          </div>
          <div class="grid grid-cols-2 gap-3 sm:grid-cols-4">
            <button
              v-for="item in quickActions"
              :key="item.key"
              type="button"
              class="border-border/70 bg-muted/30 hover:border-[hsl(var(--primary)/50%)] hover:bg-accent/60 group flex cursor-pointer flex-col items-start gap-2 rounded-lg border p-3.5 text-left transition-all dark:border-[#263349] dark:bg-[#161f30]/55"
              @click="navigate(item.path)"
            >
              <div
                class="flex h-9 w-9 items-center justify-center rounded-lg transition-transform group-hover:scale-105"
                :style="{ backgroundColor: `${item.color}1a` }"
              >
                <component
                  :is="item.icon"
                  class="h-4 w-4"
                  :style="{ color: item.color }"
                />
              </div>
              <div class="min-w-0">
                <div class="text-foreground truncate text-sm font-medium">
                  {{ item.label }}
                </div>
                <div class="text-muted-foreground mt-0.5 truncate text-xs">
                  {{ item.desc }}
                </div>
              </div>
            </button>
          </div>
        </div>

        <!-- 审批待办 -->
        <div class="bg-card border-border rounded-xl border">
          <div
            class="border-border flex items-center justify-between border-b px-5 py-3.5"
          >
            <h2 class="text-foreground m-0 text-base font-semibold">
              {{ $t('page.dashboard.approvalListTitle') }}
            </h2>
            <a-button
              type="link"
              size="small"
              class="!px-0"
              @click="navigate('/approval/requests')"
            >
              {{ $t('page.dashboard.viewAll') }}
              <LucideArrowRight class="ml-1 inline h-3.5 w-3.5" />
            </a-button>
          </div>
          <div v-if="approvals.length === 0" class="px-5 py-8 text-center">
            <LucideCheckCircle2
              class="mx-auto mb-2 h-8 w-8 text-emerald-500 opacity-75"
            />
            <div class="text-muted-foreground text-sm">
              {{ $t('page.dashboard.noPendingApprovals') }}
            </div>
          </div>
          <div v-else class="divide-border divide-y">
            <div
              v-for="row in sortedApprovals"
              :key="row.id"
              class="hover:bg-accent/40 flex cursor-pointer items-center justify-between gap-3 px-5 py-3 transition-colors"
              @click="navigate('/approval/requests')"
            >
              <div class="min-w-0 flex-1">
                <div class="text-foreground truncate text-sm font-medium">
                  {{ row.title || row.bizType || `#${row.id}` }}
                </div>
                <div class="text-muted-foreground mt-0.5 truncate text-xs">
                  <template v-if="row.applicantName || row.createdBy">
                    {{ row.applicantName || row.createdBy }} ·
                  </template>
                  {{ formatDateTime(row.createdAt) }}
                </div>
              </div>
              <a-tag :color="statusTagColor(row.status)" class="!m-0 shrink-0">
                {{ statusLabel(row.status) }}
              </a-tag>
            </div>
          </div>
        </div>
      </div>

      <!-- 右侧 4 列：经营快照 + 库存预警 + 近期单据 + 站内消息 -->
      <div class="space-y-4 lg:col-span-4">
        <!-- 经营快照 -->
        <div class="bg-card border-border rounded-xl border p-5">
          <div class="mb-3.5 flex items-center justify-between">
            <h2 class="text-foreground m-0 text-base font-semibold">
              {{ $t('page.dashboard.financeSnapshot') }}
            </h2>
            <a-button
              type="link"
              size="small"
              class="!px-0"
              @click="navigate('/analytics')"
            >
              {{ $t('page.dashboard.details') }}
            </a-button>
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div
              class="border-border/60 rounded-lg border bg-[#f8fafc] p-3 dark:border-[#263349] dark:bg-[#161f30]"
            >
              <div class="text-muted-foreground text-xs">
                {{ $t('page.dashboard.revenueMonth') }}
              </div>
              <div
                class="mt-1 text-lg font-semibold tabular-nums text-emerald-500"
              >
                {{ centsToYuan(summary?.revenueMonth ?? 0) }}
              </div>
            </div>
            <div
              class="border-border/60 rounded-lg border bg-[#f8fafc] p-3 dark:border-[#263349] dark:bg-[#161f30]"
            >
              <div class="text-muted-foreground text-xs">
                {{ $t('page.dashboard.profitMonth') }}
              </div>
              <div
                class="mt-1 text-lg font-semibold tabular-nums text-[hsl(var(--primary))]"
              >
                {{ centsToYuan(summary?.profitMonth ?? 0) }}
              </div>
            </div>
            <div
              class="border-border/60 rounded-lg border bg-[#f8fafc] p-3 dark:border-[#263349] dark:bg-[#161f30]"
            >
              <div class="text-muted-foreground text-xs">
                {{ $t('page.dashboard.arBalance') }}
              </div>
              <div
                class="text-foreground mt-1 text-lg font-semibold tabular-nums"
              >
                {{ centsToYuan(summary?.arBalance ?? 0) }}
              </div>
            </div>
            <div
              class="border-border/60 rounded-lg border bg-[#f8fafc] p-3 dark:border-[#263349] dark:bg-[#161f30]"
            >
              <div class="text-muted-foreground text-xs">
                {{ $t('page.dashboard.apBalance') }}
              </div>
              <div
                class="text-foreground mt-1 text-lg font-semibold tabular-nums"
              >
                {{ centsToYuan(summary?.apBalance ?? 0) }}
              </div>
            </div>
          </div>
        </div>

        <!-- 库存风险预警 -->
        <div class="bg-card border-border rounded-xl border">
          <div
            class="border-border flex flex-wrap items-center justify-between gap-2 border-b px-5 py-3"
          >
            <h2 class="text-foreground m-0 text-base font-semibold">
              {{ $t('page.dashboard.inventoryAlerts') }}
            </h2>
            <ASegmented
              v-model:value="alertTab"
              size="small"
              :options="[
                {
                  label: `${$t('page.dashboard.lowStockShort')} (${lowStockItems.length})`,
                  value: 'lowStock',
                },
                {
                  label: `${$t('page.dashboard.expiringShort')} (${expiringLots.length})`,
                  value: 'expiring',
                },
              ]"
            />
          </div>

          <template v-if="alertTab === 'lowStock'">
            <div
              v-if="lowStockItems.length === 0"
              class="text-muted-foreground px-5 py-7 text-center text-sm"
            >
              {{ $t('page.dashboard.lowStockEmpty') }}
            </div>
            <div v-else class="divide-border divide-y">
              <div
                v-for="(item, idx) in lowStockItems.slice(0, 6)"
                :key="`${item.locationId}-${item.productCode}-${idx}`"
                class="hover:bg-accent/40 flex cursor-pointer items-center justify-between px-5 py-2.5 text-sm"
                @click="navigate('/wms/stock-quants')"
              >
                <div class="min-w-0">
                  <div class="text-foreground truncate font-mono font-medium">
                    {{ item.productCode }}
                  </div>
                  <div class="text-muted-foreground text-xs">
                    {{ $t('page.stockQuant.locationId') }}:
                    {{ item.locationId }}
                  </div>
                </div>
                <span class="shrink-0 font-semibold tabular-nums text-red-500">
                  {{ item.quantity }}
                </span>
              </div>
            </div>
          </template>

          <template v-else>
            <div
              v-if="expiringLots.length === 0"
              class="text-muted-foreground px-5 py-7 text-center text-sm"
            >
              {{ $t('common.noData') }}
            </div>
            <div v-else class="divide-border divide-y">
              <div
                v-for="lot in expiringLots.slice(0, 6)"
                :key="lot.id"
                class="hover:bg-accent/40 flex cursor-pointer items-center justify-between px-5 py-2.5 text-sm"
                @click="navigate('/wms/stock-lots')"
              >
                <div class="min-w-0">
                  <div class="text-foreground truncate font-medium">
                    {{ lot.name || lot.skuCode }}
                  </div>
                  <div class="text-muted-foreground font-mono text-xs">
                    {{ lot.skuCode }}
                  </div>
                </div>
                <a-tag color="orange" class="!m-0 shrink-0">
                  {{ formatLotExpiry(lot.expiryDate) }}
                </a-tag>
              </div>
            </div>
          </template>
        </div>

        <!-- 近期出入库单据（置于右栏平衡左右高度） -->
        <div class="bg-card border-border rounded-xl border">
          <div
            class="border-border flex items-center justify-between border-b px-5 py-3.5"
          >
            <h2 class="text-foreground m-0 text-base font-semibold">
              {{ $t('page.dashboard.recentPickingsTitle') }}
            </h2>
            <a-button
              type="link"
              size="small"
              class="!px-0"
              @click="navigate('/wms/stock-pickings')"
            >
              {{ $t('page.dashboard.viewAll') }}
              <LucideArrowRight class="ml-1 inline h-3.5 w-3.5" />
            </a-button>
          </div>
          <div v-if="pickings.length === 0" class="px-5 py-7 text-center">
            <div class="text-muted-foreground text-sm">
              {{ $t('common.noData') }}
            </div>
          </div>
          <div v-else class="divide-border divide-y">
            <div
              v-for="row in pickings"
              :key="row.id"
              class="hover:bg-accent/40 flex cursor-pointer items-center justify-between gap-2.5 px-5 py-2.5 transition-colors"
              @click="navigate('/wms/stock-pickings')"
            >
              <div class="min-w-0 flex-1">
                <div class="flex items-center gap-2">
                  <span
                    class="text-foreground truncate font-mono text-sm font-medium"
                  >
                    {{ row.name || row.code || `#${row.id}` }}
                  </span>
                  <a-tag
                    v-if="row.pickingType"
                    :color="pickingTypeToColor(row.pickingType)"
                    class="!m-0 shrink-0 text-xs"
                  >
                    {{ pickingTypeToName(row.pickingType) }}
                  </a-tag>
                </div>
                <div class="text-muted-foreground mt-0.5 text-xs">
                  {{ formatDateTime(row.createdAt || row.scheduledDate) }}
                </div>
              </div>
              <a-tag :color="statusTagColor(row.status)" class="!m-0 shrink-0">
                {{ statusLabel(row.status) }}
              </a-tag>
            </div>
          </div>
        </div>

        <!-- 站内消息 -->
        <div class="bg-card border-border rounded-xl border">
          <div
            class="border-border flex items-center justify-between border-b px-5 py-3.5"
          >
            <div class="flex items-center gap-2">
              <LucideBell class="h-4 w-4 text-[hsl(var(--primary))]" />
              <h2 class="text-foreground m-0 text-base font-semibold">
                {{ $t('page.dashboard.recentMessages') }}
              </h2>
            </div>
            <a-button
              type="link"
              size="small"
              class="!px-0"
              @click="navigate('/internal-message/messages')"
            >
              {{ $t('page.dashboard.viewAll') }}
            </a-button>
          </div>
          <div
            v-if="inboxMessages.length === 0"
            class="text-muted-foreground px-5 py-7 text-center text-sm"
          >
            {{ $t('ui.widgets.noMessages') }}
          </div>
          <div v-else class="divide-border divide-y">
            <div
              v-for="msg in inboxMessages"
              :key="msg.id"
              class="hover:bg-accent/40 flex cursor-pointer items-start gap-2.5 px-5 py-3"
              @click="navigate('/internal-message/messages')"
            >
              <span
                class="mt-1.5 h-2 w-2 shrink-0 rounded-full"
                :class="
                  msg.status === 'READ'
                    ? 'bg-border'
                    : 'bg-[hsl(var(--primary))]'
                "
              ></span>
              <div class="min-w-0 flex-1">
                <div class="text-foreground truncate text-sm font-medium">
                  {{ msg.title || msg.subject || `#${msg.id}` }}
                </div>
                <div class="text-muted-foreground mt-0.5 text-xs">
                  {{ formatDateTime(msg.createdAt) }}
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
