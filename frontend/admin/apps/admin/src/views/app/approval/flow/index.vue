<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';
import type { approvalservicev1_ApprovalFlow as ApprovalFlow } from '#/api';
import type { SearchFieldDef } from '#/components/DynamicSearchBar.vue';

import type { RoleOption } from './flow-drawer.vue';

import { computed, h, onMounted, ref } from 'vue';

import { Page, useVbenDrawer } from '@vben/common-ui';
import {
  LucideArrowRight,
  LucideFilePenLine,
  LucidePlus,
  LucideTrash2,
} from '@vben/icons';
import { $t } from '@vben/locales';

import {
  Button as AButton,
  Tag as ATag,
  Tooltip as ATooltip,
  notification,
} from 'ant-design-vue';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import {
  apiClient,
  approvalBizTypeList,
  approvalBizTypeToColor,
  approvalBizTypeToName,
  fetchListApprovalFlows,
  fetchListRoles,
  PaginationQuery,
} from '#/api';
import DynamicSearchBar from '#/components/DynamicSearchBar.vue';
import TableActions, { type TableAction } from '#/components/TableActions.vue';

import FlowDrawer from './flow-drawer.vue';

defineOptions({ name: 'ApprovalFlowManagement' });

const flows = ref<ApprovalFlow[]>([]);
const roleOptions = ref<RoleOption[]>([]);
const tableLoading = ref(false);

const activeFilters = ref<{ bizType?: string; name?: string }>({});

const searchFields = computed<SearchFieldDef[]>(() => [
  {
    key: 'name',
    label: $t('page.approvalFlow.name'),
    type: 'text',
    defaultVisible: true,
    placeholder: $t('page.approvalFlow.searchPlaceholder'),
    widthClass: 'w-52',
  },
  {
    key: 'bizType',
    label: $t('page.approvalFlow.bizTypeLabel'),
    type: 'select',
    defaultVisible: true,
    options: approvalBizTypeList.value,
    placeholder: $t('ui.placeholder.select'),
    widthClass: 'w-36',
  },
]);

const roleNameMap = computed(() => {
  const map = new Map<string, string>();
  for (const item of roleOptions.value) {
    map.set(item.value, item.name || item.value);
  }
  return map;
});

const filteredFlows = computed(() => {
  const kw = (activeFilters.value.name ?? '').trim().toLowerCase();
  const bizType = activeFilters.value.bizType;
  return flows.value.filter((f) => {
    if (bizType && f.bizType !== bizType) {
      return false;
    }
    if (kw) {
      const name = (f.name ?? '').toLowerCase();
      const bizLabel = approvalBizTypeToName(f.bizType).toLowerCase();
      return name.includes(kw) || bizLabel.includes(kw);
    }
    return true;
  });
});

async function loadRoles() {
  try {
    const resp = await fetchListRoles(
      new PaginationQuery({ paging: { page: 1, pageSize: 200 } }),
    );
    roleOptions.value = (resp?.items ?? [])
      .filter((r: any) => r.code)
      .map((r: any) => ({
        label: r.name ? `${r.code} — ${r.name}` : r.code,
        name: r.name || r.code,
        value: r.code,
      }));
  } catch {
    roleOptions.value = [];
  }
}

onMounted(loadRoles);

function resolveRoleName(roleCode?: string): string {
  if (!roleCode) return '';
  return roleNameMap.value.get(roleCode) || roleCode;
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
          moduleName: $t('page.approvalFlow.moduleName'),
        }),
      },
      onClick: (r) => handleDelete(r),
    },
  ];
}

const gridOptions: VxeGridProps<ApprovalFlow> = {
  toolbarConfig: { custom: true, refresh: true, zoom: true },
  height: 'auto',
  pagerConfig: { enabled: false },
  rowConfig: { isHover: true },
  columnConfig: { resizable: true },
  proxyConfig: {
    ajax: {
      query: async () => {
        tableLoading.value = true;
        try {
          const resp = await fetchListApprovalFlows(
            new PaginationQuery({ paging: { page: 1, pageSize: 100 } }),
          );
          const items = (resp?.items ?? []) as ApprovalFlow[];
          flows.value = items;
          return {
            items: filteredFlows.value,
            total: filteredFlows.value.length,
          };
        } catch {
          notification.error({ message: $t('ui.notification.load_failed') });
          return { items: [], total: 0 };
        } finally {
          tableLoading.value = false;
        }
      },
    },
  },
  columns: [
    { title: $t('ui.table.seq'), type: 'seq', width: 60, align: 'center' },
    {
      title: $t('page.approvalFlow.bizTypeLabel'),
      field: 'bizType',
      width: 120,
      align: 'center',
      slots: { default: 'bizType' },
    },
    {
      title: $t('page.approvalFlow.name'),
      field: 'name',
      minWidth: 200,
      showOverflow: 'tooltip',
      align: 'left',
      slots: { default: 'name' },
    },
    {
      title: $t('page.approvalFlow.stepsCount'),
      field: 'stepsCount',
      width: 90,
      align: 'center',
      slots: { default: 'stepsCount' },
    },
    {
      title: $t('page.approvalFlow.stepsOverview'),
      field: 'steps',
      minWidth: 380,
      align: 'left',
      showOverflow: false,
      slots: { default: 'steps' },
    },
    {
      title: $t('ui.table.action'),
      field: 'action',
      fixed: 'right',
      slots: { default: 'action' },
      width: 150,
      align: 'center',
    },
  ],
};

const [Grid, gridApi] = useVbenVxeGrid({
  formOptions: {
    schema: [],
    showDefaultActions: false,
  },
  gridOptions,
});

const [Drawer, drawerApi] = useVbenDrawer({
  connectedComponent: FlowDrawer,
  async onOpenChange(isOpen: boolean) {
    if (isOpen) return;
    const data = drawerApi.getData<{ saved?: boolean }>();
    if (data?.saved) {
      await gridApi.query();
    }
  },
});

function handleSearch(values: Record<string, any>) {
  activeFilters.value = {
    bizType: values.bizType || undefined,
    name: values.name || '',
  };
  gridApi.grid?.loadData(filteredFlows.value);
}

function handleReset() {
  activeFilters.value = {};
  gridApi.grid?.loadData(filteredFlows.value);
}

function handleCreate() {
  drawerApi.setData({
    mode: 'create',
    roleOptions: roleOptions.value,
  });
  drawerApi.open();
}

function handleEdit(record: ApprovalFlow) {
  drawerApi.setData({
    mode: 'edit',
    roleOptions: roleOptions.value,
    row: record,
  });
  drawerApi.open();
}

async function handleDelete(record: any) {
  try {
    await apiClient.approvalFlowService.Delete({ id: record.id });
    notification.success({ message: $t('ui.notification.delete_success') });
    await gridApi.query();
  } catch {
    notification.error({ message: $t('ui.notification.delete_failed') });
  }
}
</script>

<template>
  <Page auto-content-height>
    <Grid :table-title="$t('page.approvalFlow.moduleName')">
      <template #form>
        <DynamicSearchBar
          embedded
          :fields="searchFields"
          :loading="tableLoading"
          storage-key="erp-approval-flow-search-fields"
          @reset="handleReset"
          @search="handleSearch"
        />
      </template>

      <template #toolbar-tools>
        <AButton
          class="mr-2 inline-flex items-center gap-1"
          type="primary"
          @click="handleCreate"
        >
          <template #icon>
            <LucidePlus class="size-4" />
          </template>
          {{ $t('page.approvalFlow.button.create') }}
        </AButton>
      </template>

      <template #bizType="{ row }">
        <ATag
          :color="approvalBizTypeToColor(row.bizType)"
          class="!m-0 cursor-pointer text-xs"
          @click="handleEdit(row)"
        >
          {{ approvalBizTypeToName(row.bizType) }}
        </ATag>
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

      <template #stepsCount="{ row }">
        <ATag class="!m-0 rounded-full font-mono text-xs tabular-nums">
          {{
            $t('page.approvalFlow.stepsBadge', {
              count: (row.steps ?? []).length,
            })
          }}
        </ATag>
      </template>

      <template #steps="{ row }">
        <div class="flex flex-wrap items-center gap-x-1.5 gap-y-2 py-2">
          <template v-for="(st, i) in row.steps ?? []" :key="i">
            <LucideArrowRight
              v-if="i > 0"
              class="text-muted-foreground size-3.5 shrink-0"
            />
            <ATooltip :title="st.roleCode || undefined">
              <span
                class="bg-muted/50 border-border inline-flex items-center gap-1.5 rounded-md border px-2 py-1 text-xs leading-tight"
              >
                <span
                  class="bg-primary/15 text-primary flex size-4 shrink-0 items-center justify-center rounded-full font-mono text-[10px] font-semibold"
                >
                  {{ i + 1 }}
                </span>
                <span class="text-foreground font-medium">
                  {{ st.name || $t('page.approvalFlow.defaultStepName') }}
                </span>
                <span
                  v-if="st.roleCode"
                  class="text-muted-foreground text-[11px]"
                >
                  · {{ resolveRoleName(st.roleCode) }}
                </span>
              </span>
            </ATooltip>
          </template>
          <span
            v-if="(row.steps ?? []).length === 0"
            class="text-muted-foreground text-xs"
          >
            —
          </span>
        </div>
      </template>

      <template #action="{ row }">
        <TableActions :actions="buildActions()" :row="row" />
      </template>
    </Grid>

    <Drawer />
  </Page>
</template>
