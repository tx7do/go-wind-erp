<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';
import type { SearchFieldDef } from '#/components/DynamicSearchBar.vue';
import type { ErpGridQueryParams } from '#/components/ErpListGrid.vue';
import type { TableAction } from '#/components/TableActions.vue';

import { h, ref } from 'vue';

import { Page, useVbenDrawer } from '@vben/common-ui';
import { LucideFilePenLine, LucidePlus, LucideTrash2 } from '@vben/icons';

import { Button, notification, Tag, TypographyText } from 'ant-design-vue';
import dayjs from 'dayjs';

import {
  apiClient,
  centsToYuanMonthly,
  limitLabel,
  type billingservicev1_Plan as Plan,
} from '#/api';
import ErpListGrid from '#/components/ErpListGrid.vue';
import TableActions from '#/components/TableActions.vue';
import TableExportButton from '#/components/TableExportButton.vue';
import { $t } from '#/locales';

import PlanDrawer from './plan-drawer.vue';

defineOptions({ name: 'BillingPlanManagement' });

const gridRef = ref<InstanceType<typeof ErpListGrid>>();

const searchFields: SearchFieldDef[] = [
  { key: 'code', label: $t('page.billing.code'), type: 'text', defaultVisible: true },
  { key: 'name', label: $t('page.billing.name'), type: 'text', defaultVisible: true },
  {
    key: 'status',
    label: $t('ui.table.status'),
    type: 'select',
    defaultVisible: true,
    options: [
      { label: '启用', value: 'ON' },
      { label: '停用', value: 'OFF' },
    ],
  },
];

function matchPlan(item: Plan, filters: Record<string, any>): boolean {
  const code = String(filters.code ?? '').trim().toLowerCase();
  if (code && !String(item.code ?? '').toLowerCase().includes(code)) return false;

  const name = String(filters.name ?? '').trim().toLowerCase();
  if (name && !String(item.name ?? '').toLowerCase().includes(name)) return false;

  const status = filters.status;
  if (status && (item.status ?? 'ON') !== status) return false;

  return true;
}

const columns: VxeGridProps<Plan>['columns'] = [
  { type: 'seq', title: $t('ui.table.seq'), width: 60, align: 'center' },
  {
    title: $t('page.billing.code'),
    field: 'code',
    minWidth: 140,
    slots: { default: 'code' },
  },
  {
    title: $t('page.billing.name'),
    field: 'name',
    minWidth: 140,
    slots: { default: 'name' },
  },
  {
    title: $t('page.billing.price'),
    field: 'priceCents',
    width: 120,
    align: 'right',
    slots: { default: 'price' },
  },
  {
    title: $t('page.billing.maxUsers'),
    field: 'maxUsers',
    width: 110,
    align: 'right',
    slots: { default: 'maxUsers' },
  },
  {
    title: $t('page.billing.maxOrders'),
    field: 'maxOrdersMonthly',
    width: 120,
    align: 'right',
    slots: { default: 'maxOrders' },
  },
  {
    title: '描述',
    field: 'description',
    minWidth: 200,
    showOverflow: true,
    slots: { default: 'description' },
  },
  {
    title: $t('ui.table.sortOrder'),
    field: 'sortOrder',
    width: 80,
    align: 'right',
    slots: { default: 'sortOrder' },
  },
  {
    title: $t('ui.table.status'),
    field: 'status',
    width: 90,
    align: 'center',
    slots: { default: 'status' },
  },
  {
    title: $t('ui.table.createdAt'),
    field: 'createdAt',
    width: 168,
    slots: { default: 'createdAt' },
  },
  {
    title: $t('ui.table.action'),
    field: 'action',
    fixed: 'right',
    width: 140,
    slots: { default: 'action' },
  },
];

async function queryFn({ formValues }: ErpGridQueryParams) {
  const resp = await apiClient.planAdminService.List({
    noPaging: true,
  } as any);
  const all = (resp?.items ?? []) as Plan[];
  const items = all
    .filter((p) => matchPlan(p, formValues))
    .sort(
      (a, b) =>
        Number(a.sortOrder ?? 0) - Number(b.sortOrder ?? 0) ||
        Number(a.priceCents ?? 0) - Number(b.priceCents ?? 0),
    );
  return { items, total: items.length };
}

const exportFetcher = async () => {
  const resp = await apiClient.planAdminService.List({
    noPaging: true,
  } as any);
  const items = resp?.items ?? [];
  return { items, total: items.length };
};

const [Drawer, drawerApi] = useVbenDrawer({
  connectedComponent: PlanDrawer,
  onOpenChange(isOpen: boolean) {
    if (!isOpen) {
      gridRef.value?.reload();
    }
  },
});

function handleCreate() {
  drawerApi.setData({ create: true });
  drawerApi.open();
}

function handleEdit(row: Plan) {
  drawerApi.setData({ create: false, row });
  drawerApi.open();
}

async function handleDelete(row: Plan) {
  try {
    await apiClient.planAdminService.Delete({ id: row.id });
    notification.success({ message: $t('ui.notification.delete_success') });
    gridRef.value?.reload();
  } catch {
    notification.error({ message: $t('ui.notification.delete_failed') });
  }
}

function buildRowActions(): TableAction[] {
  return [
    {
      key: 'edit',
      label: $t('common.edit'),
      icon: h(LucideFilePenLine),
      onClick: handleEdit,
    },
    {
      key: 'delete',
      label: $t('common.delete'),
      icon: h(LucideTrash2),
      danger: true,
      confirm: {
        title: $t('ui.text.do_you_want_delete', {
          moduleName: $t('page.billing.planManagement'),
        }),
      },
      onClick: handleDelete,
    },
  ];
}
</script>

<template>
  <Page auto-content-height>
    <ErpListGrid
      ref="gridRef"
      :columns="columns"
      :query-fn="queryFn"
      :search-fields="searchFields"
      storage-key="billing-plan-search"
      :title="$t('page.billing.planManagement')"
    >
      <template #toolbar-tools>
        <TableExportButton
          :fetcher="exportFetcher"
          :columns="columns"
          filename="billing-plans"
        />
        <Button type="primary" class="whitespace-nowrap" @click="handleCreate">
          <template #icon>
            <LucidePlus />
          </template>
          {{ $t('ui.button.add') }}
        </Button>
      </template>

      <template #code="{ row }">
        <TypographyText
          v-if="row.code"
          :copyable="{ text: row.code }"
          class="!mb-0 inline-flex items-center rounded border border-border bg-muted/40 px-1.5 py-0.5 font-mono text-xs"
        >
          {{ row.code }}
        </TypographyText>
        <span v-else class="text-muted-foreground">—</span>
      </template>

      <template #name="{ row }">
        <span class="font-medium">{{ row.name || '—' }}</span>
      </template>

      <template #price="{ row }">
        <span class="font-mono font-medium tabular-nums">
          {{ centsToYuanMonthly(Number(row.priceCents ?? 0)) }}
        </span>
      </template>

      <template #maxUsers="{ row }">
        <span class="font-mono tabular-nums">
          {{ limitLabel(Number(row.maxUsers ?? 0)) }}
        </span>
      </template>

      <template #maxOrders="{ row }">
        <span class="font-mono tabular-nums">
          {{ limitLabel(Number(row.maxOrdersMonthly ?? 0)) }}
        </span>
      </template>

      <template #description="{ row }">
        <span v-if="row.description">{{ row.description }}</span>
        <span v-else class="text-muted-foreground">—</span>
      </template>

      <template #sortOrder="{ row }">
        <span class="font-mono text-xs tabular-nums">
          {{ row.sortOrder ?? 0 }}
        </span>
      </template>

      <template #status="{ row }">
        <Tag :color="row.status === 'OFF' ? 'default' : 'success'" class="!m-0">
          {{ row.status === 'OFF' ? '停用' : '启用' }}
        </Tag>
      </template>

      <template #createdAt="{ row }">
        <span v-if="row.createdAt" class="font-mono text-xs tabular-nums">
          {{ dayjs(row.createdAt).format('YYYY-MM-DD HH:mm:ss') }}
        </span>
        <span v-else class="text-muted-foreground">—</span>
      </template>

      <template #action="{ row }">
        <TableActions :row="row" :actions="buildRowActions()" />
      </template>
    </ErpListGrid>
    <Drawer @success="gridRef?.reload()" />
  </Page>
</template>
