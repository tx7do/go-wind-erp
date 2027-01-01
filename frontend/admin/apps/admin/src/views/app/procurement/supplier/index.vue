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
  Switch as ASwitch,
  message,
  notification,
} from 'ant-design-vue';

import {
  apiClient,
  type procurementservicev1_Supplier as Supplier,
  enableList,
  fetchListSuppliers,
  makeUpdateMask,
  PaginationQuery,
} from '#/api';
import ErpListGrid from '#/components/ErpListGrid.vue';
import TableActions, { type TableAction } from '#/components/TableActions.vue';
import { $t } from '#/locales';
import { getCommonDateRangePresets } from '#/utils/date-presets';

import SupplierDrawer from './supplier-drawer.vue';

const gridRef = ref<InstanceType<typeof ErpListGrid>>();

const searchFields = computed<SearchFieldDef[]>(() => [
  {
    key: 'code',
    label: $t('page.supplier.code'),
    type: 'text',
    defaultVisible: true,
    placeholder: $t('page.supplier.codePlaceholder'),
    widthClass: 'w-36',
  },
  {
    key: 'name',
    label: $t('page.supplier.name'),
    type: 'text',
    defaultVisible: true,
    placeholder: $t('ui.placeholder.input'),
    widthClass: 'w-44',
  },
  {
    key: 'enable',
    label: $t('ui.table.status'),
    type: 'select',
    defaultVisible: true,
    options: enableList.value,
    placeholder: $t('ui.placeholder.select'),
    widthClass: 'w-28',
  },
  {
    key: 'contact',
    label: $t('page.supplier.contact'),
    type: 'text',
    defaultVisible: false,
    placeholder: $t('ui.placeholder.input'),
    widthClass: 'w-36',
  },
  {
    key: 'phone',
    label: $t('page.supplier.phone'),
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
  {
    key: 'remark',
    label: $t('ui.table.remark'),
    type: 'text',
    defaultVisible: false,
    placeholder: $t('ui.placeholder.input'),
    widthClass: 'w-44',
  },
]);

const columns: VxeGridProps<Supplier>['columns'] = [
  { title: $t('ui.table.seq'), type: 'seq', width: 60, align: 'center' },
  {
    title: $t('page.supplier.code'),
    field: 'code',
    width: 145,
    slots: { default: 'code' },
  },
  {
    title: $t('page.supplier.name'),
    field: 'name',
    minWidth: 240,
    showOverflow: 'tooltip',
    slots: { default: 'name' },
  },
  {
    title: $t('page.supplier.contact'),
    field: 'contact',
    width: 120,
    formatter: ({ cellValue }) => cellValue || '—',
  },
  {
    title: $t('page.supplier.phone'),
    field: 'phone',
    width: 155,
    slots: { default: 'phone' },
  },
  {
    title: $t('page.supplier.enable'),
    field: 'enable',
    slots: { default: 'enable' },
    width: 100,
    align: 'center',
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
  return fetchListSuppliers(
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
      onClick: (r) => handleEdit(r),
    },
    {
      key: 'delete',
      label: $t('common.delete'),
      icon: h(LucideTrash2),
      danger: true,
      confirm: {
        title: $t('ui.text.do_you_want_delete', {
          moduleName: $t('page.supplier.moduleName'),
        }),
      },
      onClick: (r) => handleDelete(r),
    },
  ];
}

const [Drawer, drawerApi] = useVbenDrawer({
  connectedComponent: SupplierDrawer,
  onOpenChange(isOpen: boolean) {
    if (!isOpen) gridRef.value?.reload();
  },
});

function handleCreate() {
  drawerApi.setData({ create: true });
  drawerApi.open();
}

function handleEdit(row: Supplier) {
  drawerApi.setData({ create: false, row });
  drawerApi.open();
}

async function handleCopyCode(code?: string) {
  if (!code) return;
  try {
    await navigator.clipboard.writeText(code);
    message.success($t('page.supplier.copied'));
  } catch {
    // ignore clipboard errors
  }
}

async function handleDelete(row: Supplier) {
  if (!row.id) return;
  try {
    await apiClient.supplierService.Delete({ id: row.id });
    notification.success({ message: $t('ui.notification.delete_success') });
    await gridRef.value?.reload();
  } catch {
    notification.error({ message: $t('ui.notification.delete_failed') });
  }
}

async function handleEnableChanged(row: any, checked: boolean) {
  const prev = row.enable;
  row.pending = true;
  row.enable = checked;
  try {
    await apiClient.supplierService.Update({
      id: row.id,
      data: { enable: row.enable },
      updateMask: makeUpdateMask(['enable']),
    });
    notification.success({
      message: $t('ui.notification.update_status_success'),
    });
  } catch {
    row.enable = prev;
    notification.error({
      message: $t('ui.notification.update_status_failed'),
    });
  } finally {
    row.pending = false;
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
      :title="$t('menu.procurement.supplier')"
      storage-key="erp-supplier-search-fields"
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
          {{ $t('page.supplier.button.create') }}
        </AButton>
      </template>

      <template #code="{ row }">
        <div class="group/code inline-flex items-center gap-1.5">
          <span class="font-mono text-xs tracking-wide">
            {{ row.code || '—' }}
          </span>
          <button
            v-if="row.code"
            type="button"
            class="text-muted-foreground/0 hover:text-primary group-hover/code:text-muted-foreground cursor-pointer transition-colors"
            :title="$t('page.supplier.code')"
            @click.stop="handleCopyCode(row.code)"
          >
            <IconifyIcon class="size-3.5" icon="lucide:copy" />
          </button>
        </div>
      </template>

      <template #name="{ row }">
        <button
          type="button"
          class="hover:text-primary max-w-full cursor-pointer truncate text-left font-medium transition-colors"
          @click="handleEdit(row)"
        >
          {{ row.name || '—' }}
        </button>
      </template>

      <template #phone="{ row }">
        <span class="tabular-nums">{{ row.phone || '—' }}</span>
      </template>

      <template #enable="{ row }">
        <ASwitch
          :checked="row.enable === true"
          :checked-children="$t('ui.switch.active')"
          :loading="row.pending"
          :un-checked-children="$t('ui.switch.inactive')"
          @change="
            (checked: any) => handleEnableChanged(row, checked as boolean)
          "
        />
      </template>

      <template #action="{ row }">
        <TableActions :actions="buildActions()" :row="row" />
      </template>
    </ErpListGrid>

    <Drawer />
  </Page>
</template>
