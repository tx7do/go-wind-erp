<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';
import type { SearchFieldDef } from '#/components/DynamicSearchBar.vue';
import type { ErpGridQueryParams } from '#/components/ErpListGrid.vue';

import { computed, h, ref } from 'vue';

import { Page, useVbenDrawer } from '@vben/common-ui';
import { LucideFilePenLine, LucidePlus, LucideTrash2 } from '@vben/icons';

import { Button as AButton, Tag as ATag, notification } from 'ant-design-vue';

import {
  apiClient,
  approvalBizTypeList,
  approvalBizTypeToColor,
  approvalBizTypeToName,
  type approvalservicev1_ApprovalRequest as ApprovalRequest,
  approvalStatusList,
  approvalStatusToColor,
  approvalStatusToName,
  fetchListApprovalRequests,
  PaginationQuery,
} from '#/api';
import ErpListGrid from '#/components/ErpListGrid.vue';
import TableActions, { type TableAction } from '#/components/TableActions.vue';
import { $t } from '#/locales';
import { getCommonDateRangePresets } from '#/utils/date-presets';

import ApprovalDrawer from './approval-drawer.vue';

const gridRef = ref<InstanceType<typeof ErpListGrid>>();

const searchFields = computed<SearchFieldDef[]>(() => [
  {
    key: 'title',
    label: $t('page.approval.title'),
    type: 'text',
    defaultVisible: true,
    placeholder: $t('ui.placeholder.input'),
    widthClass: 'w-44',
  },
  {
    key: 'bizType',
    label: $t('page.approval.bizType'),
    type: 'select',
    defaultVisible: true,
    options: approvalBizTypeList.value,
    placeholder: $t('ui.placeholder.select'),
    widthClass: 'w-32',
  },
  {
    key: 'status',
    label: $t('page.approval.status'),
    type: 'select',
    defaultVisible: true,
    options: approvalStatusList.value,
    placeholder: $t('ui.placeholder.select'),
    widthClass: 'w-28',
  },
  {
    key: 'bizRef',
    label: $t('page.approval.bizRef'),
    type: 'text',
    defaultVisible: false,
    placeholder: $t('ui.placeholder.input'),
    widthClass: 'w-40',
  },
  {
    key: 'createdAt',
    label: $t('ui.table.createdAt'),
    type: 'dateRange',
    defaultVisible: false,
    rangeKeys: ['created_at__gte', 'created_at__lte'],
    presets: getCommonDateRangePresets(),
  },
]);

const columns: VxeGridProps<ApprovalRequest>['columns'] = [
  { title: $t('ui.table.seq'), type: 'seq', width: 60, align: 'center' },
  {
    title: $t('page.approval.title'),
    field: 'title',
    minWidth: 220,
    showOverflow: 'tooltip',
    slots: { default: 'title' },
  },
  {
    title: $t('page.approval.bizType'),
    field: 'bizType',
    width: 120,
    align: 'center',
    slots: { default: 'bizType' },
  },
  {
    title: $t('page.approval.bizRef'),
    field: 'bizRef',
    minWidth: 155,
    showOverflow: 'tooltip',
    className: 'font-mono text-xs',
    formatter: ({ cellValue }) => cellValue || '—',
  },
  {
    title: $t('page.approval.status'),
    field: 'status',
    width: 105,
    align: 'center',
    slots: { default: 'status' },
  },
  {
    title: $t('page.approval.progress'),
    field: 'currentStep',
    slots: { default: 'progress' },
    width: 110,
    align: 'center',
  },
  {
    title: $t('page.approval.comment'),
    field: 'comment',
    minWidth: 160,
    showOverflow: 'tooltip',
    formatter: ({ cellValue }) => cellValue || '—',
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
    width: 150,
    align: 'center',
  },
];

function queryFn({ page, pageSize, formValues }: ErpGridQueryParams) {
  return fetchListApprovalRequests(
    new PaginationQuery({
      paging: { page, pageSize },
      formValues,
    }),
  );
}

function buildActions(): TableAction[] {
  return [
    {
      key: 'edit',
      label: $t('common.edit'),
      icon: h(LucideFilePenLine),
      onClick: (r) => handleReview(r),
    },
    {
      key: 'delete',
      label: $t('common.delete'),
      icon: h(LucideTrash2),
      danger: true,
      confirm: {
        title: $t('ui.text.do_you_want_delete', {
          moduleName: $t('page.approval.moduleName'),
        }),
      },
      onClick: (r) => handleDelete(r),
    },
  ];
}

const [Drawer, drawerApi] = useVbenDrawer({
  connectedComponent: ApprovalDrawer,
  onOpenChange(isOpen: boolean) {
    if (!isOpen) gridRef.value?.reload();
  },
});

function handleCreate() {
  drawerApi.setData({ mode: 'create' });
  drawerApi.open();
}

function handleReview(row: ApprovalRequest) {
  drawerApi.setData({ mode: 'review', row });
  drawerApi.open();
}

async function handleDelete(row: ApprovalRequest) {
  if (!row.id) return;
  try {
    await apiClient.approvalRequestService.Delete({ id: row.id });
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
      :title="$t('menu.approval.request')"
      storage-key="erp-approval-search-fields"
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
          {{ $t('page.approval.button.create') }}
        </AButton>
      </template>

      <template #title="{ row }">
        <button
          type="button"
          class="hover:text-primary max-w-full cursor-pointer truncate text-left font-medium transition-colors"
          @click="handleReview(row)"
        >
          {{ row.title || '—' }}
        </button>
      </template>

      <template #bizType="{ row }">
        <ATag :color="approvalBizTypeToColor(row.bizType)" class="!m-0 text-xs">
          {{ approvalBizTypeToName(row.bizType) }}
        </ATag>
      </template>

      <template #progress="{ row }">
        <span
          v-if="(row.totalSteps ?? 1) > 1"
          class="text-muted-foreground font-mono text-xs tabular-nums"
        >
          {{
            $t('page.approval.stepOf', {
              current: row.currentStep ?? 1,
              total: row.totalSteps,
            })
          }}
        </span>
        <span v-else class="text-muted-foreground">—</span>
      </template>

      <template #status="{ row }">
        <ATag :color="approvalStatusToColor(row.status)" class="!m-0">
          {{ approvalStatusToName(row.status) }}
        </ATag>
      </template>

      <template #action="{ row }">
        <TableActions :actions="buildActions()" :row="row" />
      </template>
    </ErpListGrid>

    <Drawer />
  </Page>
</template>
