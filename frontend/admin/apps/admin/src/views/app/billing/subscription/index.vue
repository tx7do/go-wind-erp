<script lang="ts" setup>
import { computed, onMounted, ref } from 'vue';

import { Page } from '@vben/common-ui';
import { IconifyIcon } from '@vben/icons';
import { $t } from '@vben/locales';
import { useUserStore } from '@vben/stores';

import {
  Alert,
  Button,
  Empty,
  notification,
  Popconfirm,
  Progress,
  Skeleton,
  Tag,
} from 'ant-design-vue';

import {
  centsToYuanMonthly,
  fetchListPlans,
  fetchMySubscription,
  limitLabel,
  useChangePlan,
  useRenew,
} from '#/api';

interface PlanItem {
  code?: string;
  description?: string;
  id?: number | string;
  maxOrdersMonthly?: number;
  maxUsers?: number;
  name?: string;
  priceCents?: number;
}

defineOptions({ name: 'BillingSubscription' });

const loading = ref(true);
const loadError = ref(false);
const noTenantContext = ref(false);
const actingPlanCode = ref<string | null>(null);

const userStore = useUserStore();
const hasTenantContext = computed(
  () => Number((userStore.userInfo as any)?.tenantId ?? 0) > 0,
);

const usage = ref<Awaited<ReturnType<typeof fetchMySubscription>> | null>(null);
const plans = ref<PlanItem[]>([]);

const { mutateAsync: changePlan, isPending: isChangingPlan } = useChangePlan();
const { mutateAsync: renew, isPending: isRenewing } = useRenew();

const busy = computed(() => isChangingPlan.value || isRenewing.value);

const currentPlanCode = computed(() => usage.value?.plan?.code ?? 'FREE');
const currentPlanPrice = computed(() =>
  Number(usage.value?.plan?.priceCents ?? 0),
);
const isFreePlan = computed(
  () => currentPlanCode.value === 'FREE' || currentPlanPrice.value <= 0,
);

const userCount = computed(() => Number(usage.value?.userCount ?? 0));
const maxUsers = computed(() => Number(usage.value?.plan?.maxUsers ?? 0));
const userPct = computed(() => usagePercent(userCount.value, maxUsers.value));

const orderCount = computed(() => Number(usage.value?.orderCountMonth ?? 0));
const maxOrders = computed(() =>
  Number(usage.value?.plan?.maxOrdersMonthly ?? 0),
);
const orderPct = computed(() => usagePercent(orderCount.value, maxOrders.value));

const sortedPlans = computed(() =>
  [...plans.value].sort(
    (a, b) => Number(a.priceCents ?? 0) - Number(b.priceCents ?? 0),
  ),
);

async function load() {
  loading.value = true;
  loadError.value = false;
  noTenantContext.value = false;
  try {
    // 平台管理员无租户上下文时直接跳过 my-subscription 请求，避免 400 控制台报错
    if (!hasTenantContext.value) {
      usage.value = null;
      noTenantContext.value = true;
      try {
        const p = await fetchListPlans();
        plans.value = (p?.items ?? []) as PlanItem[];
      } catch {
        loadError.value = true;
        notification.error({ message: $t('ui.notification.load_failed') });
      }
      return;
    }

    const [uRes, pRes] = await Promise.allSettled([
      fetchMySubscription(),
      fetchListPlans(),
    ]);

    if (pRes.status === 'fulfilled') {
      plans.value = (pRes.value?.items ?? []) as PlanItem[];
    } else {
      loadError.value = true;
    }

    if (uRes.status === 'fulfilled') {
      usage.value = uRes.value;
    } else {
      const msg = String(
        (uRes.reason as any)?.response?.data?.message ??
          (uRes.reason as any)?.message ??
          '',
      ).toLowerCase();
      if (msg.includes('tenant context required')) {
        usage.value = null;
        noTenantContext.value = true;
      } else {
        loadError.value = true;
        notification.error({ message: $t('ui.notification.load_failed') });
      }
    }

    if (pRes.status === 'rejected' && !noTenantContext.value) {
      notification.error({ message: $t('ui.notification.load_failed') });
    }
  } finally {
    loading.value = false;
  }
}

onMounted(load);

function usagePercent(current: number, max?: number | null): number {
  if (!max || max <= 0) return 0;
  return Math.min(100, Math.round((current / max) * 100));
}

function progressStrokeColor(pct: number): string {
  if (pct >= 90) return '#ef4444';
  if (pct >= 75) return '#f59e0b';
  return '#3b82f6';
}

function progressStatus(pct: number): 'active' | 'exception' | 'normal' {
  if (pct >= 95) return 'exception';
  return 'normal';
}

async function handleChangePlan(code?: string) {
  if (!code || busy.value) return;
  actingPlanCode.value = code;
  try {
    await changePlan({ planCode: code });
    notification.success({ message: $t('page.billing.planChanged') });
    await load();
  } catch {
    notification.error({ message: $t('page.billing.planChangeFailed') });
  } finally {
    actingPlanCode.value = null;
  }
}

async function handleRenew() {
  if (busy.value) return;
  try {
    await renew();
    notification.success({ message: $t('page.billing.renewed') });
    await load();
  } catch {
    notification.error({ message: $t('page.billing.renewFailed') });
  }
}

function isCurrentPlan(code?: string): boolean {
  return currentPlanCode.value === code;
}

function isUpgrade(plan: PlanItem): boolean {
  return Number(plan.priceCents ?? 0) > Number(currentPlanPrice.value ?? 0);
}

function formatDate(v?: string | null): string {
  if (!v) return '—';
  return v.substring(0, 10);
}

function remainingDays(v?: string | null): null | number {
  if (!v) return null;
  const target = new Date(v).getTime();
  if (Number.isNaN(target)) return null;
  return Math.ceil((target - Date.now()) / (1000 * 60 * 60 * 24));
}

const expiryDays = computed(() =>
  remainingDays(usage.value?.subscription?.periodEnd),
);
</script>

<template>
  <Page :title="$t('page.billing.moduleName')">
    <template #extra>
      <Button :loading="loading" @click="load">
        <template #icon>
          <IconifyIcon class="size-4" icon="lucide:refresh-cw" />
        </template>
        {{ $t('ui.button.refresh') }}
      </Button>
    </template>

    <!-- 加载骨架 -->
    <div v-if="loading && !usage" class="space-y-6">
      <div
        class="rounded-xl border border-border bg-card p-6"
      >
        <Skeleton active :paragraph="{ rows: 3 }" />
      </div>
      <div class="grid gap-4 md:grid-cols-3">
        <div
          v-for="i in 3"
          :key="i"
          class="rounded-xl border border-border bg-card p-6"
        >
          <Skeleton active :paragraph="{ rows: 4 }" />
        </div>
      </div>
    </div>

    <!-- 加载失败 -->
    <div
      v-else-if="loadError && !usage && !noTenantContext"
      class="flex flex-col items-center justify-center rounded-xl border border-border bg-card py-16"
    >
      <Empty :description="$t('ui.notification.load_failed')">
        <Button type="primary" @click="load">
          {{ $t('ui.button.refresh') }}
        </Button>
      </Empty>
    </div>

    <!-- 正常内容（含平台视角无租户上下文） -->
    <div v-else-if="usage || noTenantContext" class="flex flex-col gap-6">
      <!-- 平台管理视角提示 -->
      <Alert
        v-if="noTenantContext"
        type="info"
        show-icon
        message="当前为平台管理视角（无租户上下文）"
        description="订阅用量统计、套餐切换与续费仅对租户账号生效。下方仍展示全部可售套餐定价供参考。"
        class="rounded-xl"
      />

      <!-- 过期告警 -->
      <Alert
        v-if="usage?.expired"
        type="error"
        show-icon
        :message="$t('page.billing.expiredBanner')"
        class="rounded-xl"
      >
        <template #action>
          <Popconfirm
            :title="`${$t('page.billing.renew')}?`"
            @confirm="handleRenew"
          >
            <Button danger size="small" type="primary" :loading="isRenewing">
              {{ $t('page.billing.renew') }}
            </Button>
          </Popconfirm>
        </template>
      </Alert>

      <!-- 当前订阅概览 -->
      <div
        v-if="usage"
        class="overflow-hidden rounded-xl border border-border bg-card shadow-sm"
      >
        <!-- 顶部信息栏 -->
        <div
          class="flex flex-wrap items-center justify-between gap-4 border-b border-border bg-muted/30 px-6 py-4"
        >
          <div class="flex items-center gap-3">
            <div
              class="flex size-10 items-center justify-center rounded-lg bg-primary/10 text-primary"
            >
              <IconifyIcon class="size-5" icon="lucide:crown" />
            </div>
            <div>
              <div class="flex flex-wrap items-center gap-2">
                <span class="text-xs text-muted-foreground">
                  {{ $t('page.billing.currentPlan') }}
                </span>
                <Tag
                  v-if="usage.expired"
                  color="error"
                  class="!m-0"
                >
                  已过期
                </Tag>
                <Tag
                  v-else-if="isFreePlan"
                  color="default"
                  class="!m-0"
                >
                  {{ $t('page.billing.permanent') }}
                </Tag>
                <Tag
                  v-else
                  color="success"
                  class="!m-0"
                >
                  生效中
                </Tag>
              </div>
              <div class="mt-0.5 flex items-baseline gap-3">
                <span class="text-xl font-semibold text-foreground">
                  {{ usage.plan?.name ?? currentPlanCode }}
                </span>
                <span class="font-mono text-sm text-muted-foreground">
                  {{ centsToYuanMonthly(currentPlanPrice) }}
                </span>
              </div>
            </div>
          </div>

          <Popconfirm
            v-if="!isFreePlan && !usage.expired"
            :title="`确定为当前套餐「${usage.plan?.name ?? currentPlanCode}」${$t('page.billing.renew')}？`"
            @confirm="handleRenew"
          >
            <Button type="primary" ghost :loading="isRenewing" :disabled="busy">
              <template #icon>
                <IconifyIcon class="size-4" icon="lucide:calendar-plus" />
              </template>
              {{ $t('page.billing.renew') }}
            </Button>
          </Popconfirm>
        </div>

        <!-- 三栏用量指标 -->
        <div class="grid gap-4 p-6 sm:grid-cols-2 lg:grid-cols-3">
          <!-- 用户数 -->
          <div class="rounded-lg border border-border bg-background/60 p-4">
            <div class="mb-3 flex items-center justify-between">
              <span class="flex items-center gap-2 text-sm text-muted-foreground">
                <IconifyIcon class="size-4 text-blue-500" icon="lucide:users" />
                {{ $t('page.billing.userUsage') }}
              </span>
              <span class="font-mono text-xs text-muted-foreground">
                {{ maxUsers && maxUsers > 0 ? `${userPct}%` : '不限量' }}
              </span>
            </div>
            <div class="mb-2 flex items-baseline gap-1.5 font-mono tabular-nums">
              <span class="text-2xl font-semibold text-foreground">
                {{ userCount }}
              </span>
              <span class="text-sm text-muted-foreground">
                / {{ limitLabel(maxUsers) }}
              </span>
            </div>
            <Progress
              :percent="maxUsers && maxUsers > 0 ? userPct : 100"
              :show-info="false"
              :status="progressStatus(userPct)"
              :stroke-color="
                maxUsers && maxUsers > 0
                  ? progressStrokeColor(userPct)
                  : '#10b981'
              "
              size="small"
            />
          </div>

          <!-- 本月单量 -->
          <div class="rounded-lg border border-border bg-background/60 p-4">
            <div class="mb-3 flex items-center justify-between">
              <span class="flex items-center gap-2 text-sm text-muted-foreground">
                <IconifyIcon
                  class="size-4 text-indigo-500"
                  icon="lucide:file-text"
                />
                {{ $t('page.billing.orderUsage') }}
              </span>
              <span class="font-mono text-xs text-muted-foreground">
                {{ maxOrders && maxOrders > 0 ? `${orderPct}%` : '不限量' }}
              </span>
            </div>
            <div class="mb-2 flex items-baseline gap-1.5 font-mono tabular-nums">
              <span class="text-2xl font-semibold text-foreground">
                {{ orderCount }}
              </span>
              <span class="text-sm text-muted-foreground">
                / {{ limitLabel(maxOrders) }}
              </span>
            </div>
            <Progress
              :percent="maxOrders && maxOrders > 0 ? orderPct : 100"
              :show-info="false"
              :status="progressStatus(orderPct)"
              :stroke-color="
                maxOrders && maxOrders > 0
                  ? progressStrokeColor(orderPct)
                  : '#10b981'
              "
              size="small"
            />
          </div>

          <!-- 到期时间 -->
          <div class="rounded-lg border border-border bg-background/60 p-4">
            <div class="mb-3 flex items-center justify-between">
              <span class="flex items-center gap-2 text-sm text-muted-foreground">
                <IconifyIcon
                  class="size-4 text-amber-500"
                  icon="lucide:calendar"
                />
                {{ $t('page.billing.expiry') }}
              </span>
              <Tag
                v-if="expiryDays !== null && !usage.expired && expiryDays <= 7"
                color="warning"
                class="!m-0"
              >
                剩余 {{ Math.max(0, expiryDays) }} 天
              </Tag>
            </div>
            <div class="font-mono text-2xl font-semibold tabular-nums text-foreground">
              {{
                usage.subscription?.periodEnd
                  ? formatDate(usage.subscription.periodEnd)
                  : $t('page.billing.permanent')
              }}
            </div>
            <div class="mt-1.5 text-xs text-muted-foreground">
              <template v-if="!usage.subscription?.periodEnd">
                当前方案无到期限制，可随时升级
              </template>
              <template v-else-if="usage.expired">
                订阅已到期，续费后立即恢复写入权限
              </template>
              <template v-else-if="expiryDays !== null">
                距到期还有 {{ Math.max(0, expiryDays) }} 天
              </template>
            </div>
          </div>
        </div>
      </div>

      <!-- 套餐选择 -->
      <div>
        <div class="mb-4 flex items-center justify-between">
          <div class="flex items-center gap-2 text-base font-semibold text-foreground">
            <IconifyIcon class="size-4 text-primary" icon="lucide:sparkles" />
            <span>{{ $t('page.billing.choosePlan') }}</span>
          </div>
          <span class="text-xs text-muted-foreground">
            共 {{ sortedPlans.length }} 个方案
          </span>
        </div>

        <Empty
          v-if="sortedPlans.length === 0"
          class="rounded-xl border border-border bg-card py-12"
        />

        <div
          v-else
          class="grid gap-4 md:grid-cols-2 lg:grid-cols-3"
        >
          <div
            v-for="p in sortedPlans"
            :key="p.code"
            class="flex flex-col rounded-xl border bg-card p-6 transition-all"
            :class="
              isCurrentPlan(p.code)
                ? 'border-primary ring-1 ring-primary/30 shadow-md'
                : 'border-border hover:border-primary/50 hover:shadow-sm'
            "
          >
            <!-- 标题与状态 -->
            <div class="mb-4 flex items-start justify-between gap-2">
              <div>
                <div class="text-lg font-semibold text-foreground">
                  {{ p.name }}
                </div>
                <div class="mt-0.5 font-mono text-xs text-muted-foreground">
                  {{ p.code }}
                </div>
              </div>
              <Tag v-if="isCurrentPlan(p.code)" color="processing" class="!m-0">
                {{ $t('page.billing.current') }}
              </Tag>
            </div>

            <!-- 价格 -->
            <div class="mb-4 flex items-baseline gap-1">
              <span class="font-mono text-3xl font-bold tabular-nums text-foreground">
                {{ centsToYuanMonthly(p.priceCents).replace('/月', '') }}
              </span>
              <span class="text-sm text-muted-foreground">/月</span>
            </div>

            <!-- 描述 -->
            <p class="mb-5 min-h-[40px] text-sm leading-relaxed text-muted-foreground">
              {{ p.description || '适合企业日常经营与协同管理' }}
            </p>

            <!-- 权益列表 -->
            <ul class="mb-6 space-y-2.5 border-t border-border pt-5 text-sm">
              <li class="flex items-center justify-between">
                <span class="flex items-center gap-2 text-muted-foreground">
                  <IconifyIcon class="size-4 text-emerald-500" icon="lucide:check" />
                  {{ $t('page.billing.maxUsers') }}
                </span>
                <span class="font-mono font-medium tabular-nums text-foreground">
                  {{ limitLabel(p.maxUsers) }}
                </span>
              </li>
              <li class="flex items-center justify-between">
                <span class="flex items-center gap-2 text-muted-foreground">
                  <IconifyIcon class="size-4 text-emerald-500" icon="lucide:check" />
                  {{ $t('page.billing.maxOrders') }}
                </span>
                <span class="font-mono font-medium tabular-nums text-foreground">
                  {{ limitLabel(p.maxOrdersMonthly) }}
                </span>
              </li>
            </ul>

            <!-- 操作按钮 -->
            <div class="mt-auto">
              <Button v-if="noTenantContext" block disabled>
                仅租户可操作
              </Button>
              <Button v-else-if="isCurrentPlan(p.code)" block disabled>
                {{ $t('page.billing.currentPlan') }}
              </Button>
              <Popconfirm
                v-else
                :title="`确定${isUpgrade(p) ? $t('page.billing.upgrade') : $t('page.billing.downgrade')}至「${p.name}」（${centsToYuanMonthly(p.priceCents)}）？`"
                @confirm="handleChangePlan(p.code)"
              >
                <Button
                  block
                  :type="isUpgrade(p) ? 'primary' : 'default'"
                  :loading="actingPlanCode === p.code"
                  :disabled="busy && actingPlanCode !== p.code"
                >
                  {{
                    isUpgrade(p)
                      ? $t('page.billing.upgrade')
                      : $t('page.billing.downgrade')
                  }}
                </Button>
              </Popconfirm>
            </div>
          </div>
        </div>
      </div>
    </div>
  </Page>
</template>
