<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';

import { h, ref } from 'vue';

import { Page, type VbenFormProps } from '@vben/common-ui';
import { LucideCheck, LucideEye, LucideTrash2 } from '@vben/icons';
import { useUserStore } from '@vben/stores';

import { Button, Drawer, notification, Tag } from 'ant-design-vue';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import TableActions, { type TableAction } from '#/components/TableActions.vue';
import {
  fetchListUserInbox,
  internalMessageRecipientStatusColor,
  internalMessageRecipientStatusLabel,
  internalMessageRecipientStatusList,
  PaginationQuery,
  type internal_messageservicev1_InternalMessageRecipient as InternalMessageRecipient,
  useDeleteNotificationFromInbox,
  useMarkNotificationAsRead,
} from '#/api';
import { $t } from '#/locales';

defineOptions({ name: 'InboxPage' });

const userStore = useUserStore();
const { mutateAsync: markNotificationAsRead } = useMarkNotificationAsRead();
const { mutateAsync: deleteNotificationFromInbox } =
  useDeleteNotificationFromInbox();

const detailOpen = ref(false);
const currentRow = ref<InternalMessageRecipient | null>(null);

const formOptions: VbenFormProps = {
  collapsed: false,
  showCollapseButton: false,
  submitOnEnter: true,
  schema: [
    {
      component: 'Input',
      fieldName: 'title',
      label: $t('page.internalMessage.title'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'Select',
      fieldName: 'status',
      label: $t('page.internalMessage.status'),
      componentProps: {
        placeholder: $t('ui.placeholder.select'),
        options: internalMessageRecipientStatusList,
        allowClear: true,
        showSearch: true,
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
      },
    },
  ],
};

function formatTime(val?: string) {
  if (!val) return '-';
  const d = new Date(val);
  if (Number.isNaN(d.getTime())) return val;
  return d.toLocaleString();
}

const gridOptions: VxeGridProps<InternalMessageRecipient> = {
  toolbarConfig: {
    custom: true,
    export: false,
    refresh: true,
    zoom: true,
  },
  height: 'auto',
  pagerConfig: {},
  rowConfig: {
    isHover: true,
  },
  columns: [
    { title: $t('ui.table.seq'), type: 'seq', width: 56 },
    {
      title: $t('page.internalMessage.title'),
      field: 'title',
      slots: { default: 'title' },
    },
    {
      title: $t('page.internalMessage.status'),
      field: 'status',
      slots: { default: 'status' },
      width: 120,
      align: 'center',
    },
    {
      title: $t('page.internalMessage.createdAt'),
      field: 'receivedAt',
      slots: { default: 'receivedAt' },
      width: 180,
    },
    {
      title: $t('ui.table.action'),
      field: 'action',
      fixed: 'right',
      slots: { default: 'action' },
      width: 240,
    },
  ],
  proxyConfig: {
    ajax: {
      query: async ({ page }, formValues) => {
        return await fetchListUserInbox(
          new PaginationQuery({
            paging: {
              page: page.currentPage,
              pageSize: page.pageSize,
            },
            formValues: {
              title: formValues.title || undefined,
              status: formValues.status || undefined,
            },
          }),
        );
      },
    },
  },
};

const [Grid, gridApi] = useVbenVxeGrid({ gridOptions, formOptions });

async function handleMarkRead(row: InternalMessageRecipient) {
  const userId = userStore.userInfo?.userId;
  if (!userId || !row.id) return;
  try {
    await markNotificationAsRead({
      userId: Number(userId),
      recipientIds: [Number(row.id)],
    } as any);
    notification.success({ message: $t('ui.notification.operation_success') });
    await gridApi.reload();
  } catch {
    notification.error({ message: $t('ui.notification.operation_failed') });
  }
}

async function handleMarkAllRead() {
  const userId = userStore.userInfo?.userId;
  const tableData = gridApi.grid?.getTableData().fullData ?? [];
  const unreadIds = tableData
    .filter((r: InternalMessageRecipient) => r.status !== 'READ' && r.id)
    .map((r: InternalMessageRecipient) => Number(r.id));
  if (!userId || unreadIds.length === 0) return;
  try {
    await markNotificationAsRead({
      userId: Number(userId),
      recipientIds: unreadIds,
    } as any);
    notification.success({ message: $t('ui.widgets.markAllReadSuccess') });
    await gridApi.reload();
  } catch {
    notification.error({ message: $t('ui.widgets.markAllReadFailed') });
  }
}

async function handleDelete(row: InternalMessageRecipient) {
  const userId = userStore.userInfo?.userId;
  if (!userId || !row.id) return;
  try {
    await deleteNotificationFromInbox({
      userId: Number(userId),
      recipientIds: [Number(row.id)],
    } as any);
    notification.success({ message: $t('ui.notification.delete_success') });
    await gridApi.reload();
  } catch {
    notification.error({ message: $t('ui.notification.delete_failed') });
  }
}

async function openDetail(row: InternalMessageRecipient) {
  currentRow.value = row;
  detailOpen.value = true;
  if (row.status !== 'READ') {
    await handleMarkRead(row);
  }
}

function buildActions(row: InternalMessageRecipient): TableAction[] {
  return [
    {
      key: 'view',
      label: $t('ui.button.view', { moduleName: '' }).trim(),
      icon: h(LucideEye),
      onClick: (r) => openDetail(r),
    },
    {
      key: 'read',
      label: $t('ui.widgets.markAllAsRead'),
      icon: h(LucideCheck),
      success: true,
      hidden: row.status === 'READ',
      onClick: (r) => handleMarkRead(r),
    },
    {
      key: 'delete',
      label: $t('common.delete'),
      icon: h(LucideTrash2),
      danger: true,
      confirm: { title: `${$t('common.confirm')}?` },
      onClick: (r) => handleDelete(r),
    },
  ];
}
</script>

<template>
  <Page auto-content-height>
    <Grid :table-title="$t('ui.widgets.inboxTitle')">
      <template #toolbar-tools>
        <Button class="mr-2" :icon="h(LucideCheck)" @click="handleMarkAllRead">
          {{ $t('ui.widgets.markAllAsRead') }}
        </Button>
      </template>

      <template #title="{ row }">
        <button
          type="button"
          class="hover:text-[hsl(var(--primary))] flex cursor-pointer items-center gap-2 border-0 bg-transparent p-0 text-left"
          @click="openDetail(row)"
        >
          <span
            v-if="row.status !== 'READ'"
            class="h-2 w-2 shrink-0 rounded-full bg-[hsl(var(--primary))]"
          ></span>
          <span
            :class="
              row.status === 'READ'
                ? 'text-muted-foreground'
                : 'text-foreground font-medium'
            "
          >
            {{ row.title || `#${row.id}` }}
          </span>
        </button>
      </template>
      <template #status="{ row }">
        <Tag :color="internalMessageRecipientStatusColor(row.status)" class="!m-0">
          {{ internalMessageRecipientStatusLabel(row.status) }}
        </Tag>
      </template>
      <template #receivedAt="{ row }">
        <span class="text-muted-foreground text-xs tabular-nums">
          {{ formatTime(row.receivedAt || row.createdAt) }}
        </span>
      </template>
      <template #action="{ row }">
        <TableActions :row="row" :actions="buildActions(row)" />
      </template>
    </Grid>

    <Drawer
      v-model:open="detailOpen"
      :title="currentRow?.title || $t('ui.widgets.inboxTitle')"
      :width="520"
    >
      <div v-if="currentRow" class="space-y-4">
        <div class="text-muted-foreground flex items-center gap-3 text-xs">
          <Tag
            :color="internalMessageRecipientStatusColor(currentRow.status)"
            class="!m-0"
          >
            {{ internalMessageRecipientStatusLabel(currentRow.status) }}
          </Tag>
          <span>{{
            formatTime(currentRow.receivedAt || currentRow.createdAt)
          }}</span>
        </div>
        <div
          class="text-foreground border-border whitespace-pre-wrap rounded-lg border p-4 text-sm leading-relaxed"
        >
          {{ currentRow.content || '-' }}
        </div>
      </div>
    </Drawer>
  </Page>
</template>
