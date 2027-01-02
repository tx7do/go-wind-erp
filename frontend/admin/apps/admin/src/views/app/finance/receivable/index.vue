<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';
import type { SearchFieldDef } from '#/components/DynamicSearchBar.vue';
import type { ErpGridQueryParams } from '#/components/ErpListGrid.vue';

import { computed, h, ref } from 'vue';

import { Page, useVbenDrawer } from '@vben/common-ui';
import {
  IconifyIcon,
  LucideFilePenLine,
  LucidePlus,
  LucideTrash2,
} from '@vben/icons';

import {
  Button as AButton,
  Tag as ATag,
  message,
  notification,
} from 'ant-design-vue';

import {
  apiClient,
  fetchListReceivables,
  PaginationQuery,
  type financeservicev1_Receivable as Receivable,
  receivableStatusList,
  receivableStatusToColor,
  receivableStatusToName,
} from '#/api';
import ErpListGrid from '#/components/ErpListGrid.vue';
import TableActions, { type TableAction } from '#/components/TableActions.vue';
import { $t } from '#/locales';
import { getCommonDateRangePresets } from '#/utils/date-presets';

import ReceivableDrawer from './receivable-drawer.vue';

const gridRef = ref<InstanceType<typeof ErpListGrid>>();

const searchFields = computed<SearchFieldDef[]>(() => [
  {
    key: 'receivableNumber',
    label: $t('page.receivable.receivableNumber'),
    type: 'text',
    defaultVisible: true,
    placeholder: $t('ui.placeholder.input'),
    widthClass: 'w-40',
  },
  {
    key: 'customerCode',
    label: $t('page.receivable.customerCode'),
    type: 'text',
    defaultVisible: true,
    placeholder: $t('ui.placeholder.input'),
    widthClass: 'w-36',
  },
  {
    key: 'status',
    label: $t('page.receivable.status'),
    type: 'select',
    defaultVisible: true,
    options: receivableStatusList.value,
    placeholder: $t('ui.placeholder.select'),
    widthClass: 'w-32',
  },
  {
    key: 'createdAt',
    label: $t('ui.table.createdAt'),
    type: 'dateRange',
    defaultVisible: false,
    rangeKeys: ['created_at__gte', 'created_at__lte'],
    presets: getCommonDateRangePresets(),
  },
  {
    key: 'soRef',
    label: $t('page.receivable.soRef'),
    type: 'text',
    defaultVisible: false,
    placeholder: $t('ui.placeholder.input'),
    widthClass: 'w-40',
  },
  {
    key: 'amountRange',
    label: $t('page.receivable.amount'),
    type: 'numberRange',
    defaultVisible: false,
    rangeKeys: ['amount__gte', 'amount__lte'],
    toCents: true,
  },
  {
    key: 'remark',
    label: $t('ui.table.remark'),
    type: 'text',
    defaultVisible: false,
    placeholder: $t('ui.placeholder.input'),
    widthClass: 'w-44',
  },
]);

const columns: VxeGridProps<Receivable>['columns'] = [
  { title: $t('ui.table.seq'), type: 'seq', width: 60, align: 'center' },
  {
    title: $t('page.receivable.receivableNumber'),
    field: 'receivableNumber',
    minWidth: 165,
    slots: { default: 'receivableNumber' },
  },
  {
    title: $t('page.receivable.soRef'),
    field: 'soRef',
    minWidth: 145,
    className: 'font-mono text-xs',
    formatter: ({ cellValue }) => cellValue || '—',
  },
  {
    title: $t('page.receivable.customerCode'),
    field: 'customerCode',
    width: 120,
    className: 'font-mono text-xs',
  },
  {
    title: $t('page.receivable.amount'),
    field: 'amount',
    width: 150,
    align: 'right',
    slots: { default: 'amount' },
  },
  {
    title: $t('page.receivable.paidAmount'),
    field: 'paidAmount',
    width: 140,
    align: 'right',
    slots: { default: 'paidAmount' },
  },
  {
    title: $t('page.receivable.status'),
    field: 'status',
    width: 110,
    align: 'center',
    slots: { default: 'status' },
  },
  {
    title: $t('ui.table.createdAt'),
    field: 'createdAt',
    formatter: 'formatDateTime',
    width: 175,
    className: 'tabular-nums',
  },
  {
    title: $t('ui.table.action'),
    field: 'action',
    fixed: 'right',
    slots: { default: 'action' },
    width: 155,
    align: 'center',
  },
];

function queryFn({ page, pageSize, formValues }: ErpGridQueryParams) {
  return fetchListReceivables(
    new PaginationQuery({
      paging: { page, pageSize },
      formValues,
    }),
  );
}

function formatMoney(cents?: null | number | string): string {
  const num = Number(cents ?? 0);
  if (Number.isNaN(num)) return '0.00';
  return (num / 100).toLocaleString('zh-CN', {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  });
}

function buildActions(): TableAction[] {
  return [
    {
      key: 'edit',
      label: $t('common.edit'),
      icon: h(LucideFilePenLine),
      onClick: (r) => handleDetail(r),
    },
    {
      key: 'delete',
      label: $t('common.delete'),
      icon: h(LucideTrash2),
      danger: true,
      confirm: {
        title: $t('ui.text.do_you_want_delete', {
          moduleName: $t('page.receivable.moduleName'),
        }),
      },
      onClick: (r) => handleDelete(r),
    },
  ];
}

const [Drawer, drawerApi] = useVbenDrawer({
  connectedComponent: ReceivableDrawer,
  onOpenChange(isOpen: boolean) {
    if (!isOpen) gridRef.value?.reload();
  },
});

function handleCreate() {
  drawerApi.setData({ create: true });
  drawerApi.open();
}

function handleDetail(row: Receivable) {
  drawerApi.setData({ create: false, row });
  drawerApi.open();
}

async function handleCopy(val?: string) {
  if (!val) return;
  try {
    await navigator.clipboard.writeText(val);
    message.success(val);
  } catch {
    // ignore clipboard errors
  }
}

async function handleDelete(row: Receivable) {
  if (!row.id) return;
  try {
    await apiClient.receivableService.Delete({ id: row.id });
    notification.success({ message: $t('ui.notification.delete_success') });
    await gridRef.value?.reload();
  } catch {
    notification.error({ message: $t('ui.notification.delete_failed') });
  }
}
</script>

<template>
  <Page auto-content-height>
    <ErpListGrid
      ref="gridRef"
      :columns="columns"
      :query-fn="queryFn"
      :search-fields="searchFields"
      :title="$t('menu.finance.receivable')"
      storage-key="erp-receivable-search-fields"
    >
      <template #toolbar-tools>
        <AButton
          class="mr-2 inline-flex items-center gap-1"
          type="primary"
          @click="handleCreate"
        >
          <template #icon>
            <LucidePlus class="size-4" />
          </template>
          {{ $t('page.receivable.button.create') }}
        </AButton>
      </template>

      <template #receivableNumber="{ row }">
        <div class="group/code inline-flex items-center gap-1.5">
          <button
            type="button"
            class="hover:text-primary cursor-pointer font-mono text-xs font-medium tracking-wide transition-colors"
            @click="handleDetail(row)"
          >
            {{ row.receivableNumber || '—' }}
          </button>
          <button
            v-if="row.receivableNumber"
            type="button"
            class="text-muted-foreground/0 hover:text-primary group-hover/code:text-muted-foreground cursor-pointer transition-colors"
            :title="$t('page.receivable.receivableNumber')"
            @click.stop="handleCopy(row.receivableNumber)"
          >
            <IconifyIcon class="size-3.5" icon="lucide:copy" />
          </button>
        </div>
      </template>

      <template #amount="{ row }">
        <span class="font-mono font-medium tabular-nums">
          <span class="text-muted-foreground mr-0.5 text-xs font-normal">¥</span>
          {{ formatMoney(row.amount) }}
        </span>
      </template>

      <template #paidAmount="{ row }">
        <span
          :class="
            Number(row.paidAmount ?? 0) === 0
              ? 'text-muted-foreground/60'
              : 'text-emerald-500 font-medium'
          "
          class="font-mono tabular-nums"
        >
          {{ formatMoney(row.paidAmount) }}
        </span>
      </template>

      <template #status="{ row }">
        <ATag :color="receivableStatusToColor(row.status)" class="!m-0">
          {{ receivableStatusToName(row.status) }}
        </ATag>
      </template>

      <template #action="{ row }">
        <TableActions :actions="buildActions()" :row="row" />
      </template>
    </ErpListGrid>

    <Drawer />
  </Page>
</template>
