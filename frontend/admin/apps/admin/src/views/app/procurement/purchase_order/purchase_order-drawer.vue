<script lang="ts" setup>
import type { procurementservicev1_PurchaseOrderItem } from '#/api/generated/admin/service/v1';

import { computed, reactive, ref } from 'vue';

import { useVbenDrawer, useVbenModal } from '@vben/common-ui';
import { LucidePlus, LucidePrinter, LucideTrash2 } from '@vben/icons';
import { $t } from '@vben/locales';
import { VxeColumn, VxeTable } from '@vben/plugins/vxe-table';

import {
  Button as AButton,
  Input as AInput,
  InputNumber as AInputNumber,
  Popconfirm as APopconfirm,
  Tag as ATag,
  notification,
} from 'ant-design-vue';

import { useVbenForm } from '#/adapter/form';
import {
  apiClient,
  fetchListSuppliers,
  fetchListWarehouses,
  purchaseOrderStatusToColor,
  purchaseOrderStatusToName,
} from '#/api';
import { PaginationQuery } from '#/transport/rest';
import { printPurchaseOrder } from '#/utils/order-print';

import PurchaseReturnModalComponent from './purchase-return-modal.vue';
import ReceiveModalComponent from './receive-modal.vue';

const data = ref<Record<string, any>>();
const actionLoading = ref(false);
const printing = ref(false);

const supplierNameMap = ref<Record<string, string>>({});
const warehouseNameMap = ref<Record<string, string>>({});

interface ItemRow {
  skuCode: string;
  quantity: number | undefined;
  unitPrice: number | undefined;
}

const items = reactive<ItemRow[]>([]);
const newItem = reactive<ItemRow>({
  skuCode: '',
  quantity: undefined,
  unitPrice: undefined,
});

const isCreate = computed(() => Boolean(data.value?.create));
const isDraft = computed(() => data.value?.row?.status === 'DRAFT');
const isEditable = computed(() => isCreate.value || isDraft.value);
const isApproved = computed(() => data.value?.row?.status === 'APPROVED');
const isReturnable = computed(
  () =>
    data.value?.row?.status === 'APPROVED' ||
    data.value?.row?.status === 'COMPLETED',
);
const showReadonlyActionsColumn = computed(
  () => isApproved.value || isReturnable.value,
);

const readonlyItems = computed<any[]>(() => data.value?.row?.items ?? []);

const displayLines = computed(() =>
  isEditable.value ? items : readonlyItems.value,
);

const totalQuantity = computed(() =>
  displayLines.value.reduce((sum, row) => sum + (Number(row.quantity) || 0), 0),
);

const totalAmountCents = computed(() => {
  if (isEditable.value) {
    return items.reduce(
      (sum, row) =>
        sum + (Number(row.quantity) || 0) * (Number(row.unitPrice) || 0),
      0,
    );
  }
  if (data.value?.row?.totalAmount != null) {
    return Number(data.value.row.totalAmount) || 0;
  }
  return readonlyItems.value.reduce(
    (sum, row) => sum + (Number(row.amount) || 0),
    0,
  );
});

const supplierDisplay = computed(() => {
  const code = data.value?.row?.supplierCode;
  if (!code) return '—';
  const name = supplierNameMap.value[code];
  return name ? `${code} — ${name}` : code;
});

const warehouseDisplay = computed(() => {
  const code = data.value?.row?.warehouseCode;
  if (!code) return '—';
  const name = warehouseNameMap.value[code];
  return name ? `${code} — ${name}` : code;
});

function formatMoney(cents?: number | string | null): string {
  const num = Number(cents ?? 0);
  if (Number.isNaN(num)) return '0.00';
  return (num / 100).toLocaleString('zh-CN', {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  });
}

function formatDateTime(val?: string): string {
  if (!val) return '—';
  return String(val).replace('T', ' ').slice(0, 19);
}

// 收货弹窗
const [ReceiveModal, receiveModalApi] = useVbenModal({
  connectedComponent: ReceiveModalComponent,
  onOpenChange(isOpen: boolean) {
    if (!isOpen) {
      drawerApi.close();
    }
  },
});

function handleReceive(record: any) {
  receiveModalApi.setData({
    poId: data.value?.row?.id,
    skuCode: record.skuCode,
    remaining: (record.quantity ?? 0) - (record.receivedQuantity ?? 0),
    warehouseCode: data.value?.row?.warehouseCode,
  });
  receiveModalApi.open();
}

// 退货弹窗
const [PurchaseReturnModal, purchaseReturnModalApi] = useVbenModal({
  connectedComponent: PurchaseReturnModalComponent,
  onOpenChange(isOpen: boolean) {
    if (!isOpen) {
      drawerApi.close();
    }
  },
});

function handleReturn(record: any) {
  purchaseReturnModalApi.setData({
    poId: data.value?.row?.id,
    poItemId: record.id,
    returnable: record.receivedQuantity ?? 0,
  });
  purchaseReturnModalApi.open();
}

const getTitle = computed(() =>
  isCreate.value
    ? $t('ui.modal.create', {
        moduleName: $t('page.purchaseOrder.moduleName'),
      })
    : data.value?.row?.poNumber || $t('page.purchaseOrder.moduleName'),
);

async function loadPartnerMaps() {
  try {
    const [supRes, whRes] = await Promise.all([
      fetchListSuppliers(
        new PaginationQuery({ paging: { page: 1, pageSize: 500 } }),
      ),
      fetchListWarehouses(
        new PaginationQuery({ paging: { page: 1, pageSize: 500 } }),
      ),
    ]);
    const nextSup: Record<string, string> = {};
    for (const s of supRes?.items ?? []) {
      if (s.code && s.name) nextSup[s.code] = s.name;
    }
    supplierNameMap.value = nextSup;

    const nextWh: Record<string, string> = {};
    for (const w of whRes?.items ?? []) {
      if (w.code && w.name) nextWh[w.code] = w.name;
    }
    warehouseNameMap.value = nextWh;
  } catch {
    // ignore metadata lookup failures
  }
}

const [BaseForm, baseFormApi] = useVbenForm({
  showDefaultActions: false,
  layout: 'vertical',
  wrapperClass: 'grid-cols-1 sm:grid-cols-2 gap-x-4',
  commonConfig: {
    componentProps: {
      class: 'w-full',
    },
  },
  schema: [
    {
      component: 'ApiSelect',
      fieldName: 'supplierCode',
      label: $t('page.purchaseOrder.supplierCode'),
      rules: 'required',
      componentProps: {
        allowClear: true,
        showSearch: true,
        placeholder: $t('ui.placeholder.select'),
        api: async () => {
          const result = await fetchListSuppliers(
            new PaginationQuery({ paging: { page: 1, pageSize: 500 } }),
          );
          return result?.items ?? [];
        },
        afterFetch: (
          suppliers: Array<{
            code?: string;
            enable?: boolean;
            name?: string;
          }>,
        ) =>
          suppliers
            .filter((s) => s.enable)
            .map((s) => ({ label: `${s.code} — ${s.name}`, value: s.code })),
      },
    },
    {
      component: 'ApiSelect',
      fieldName: 'warehouseCode',
      label: $t('page.purchaseOrder.warehouseCode'),
      rules: 'required',
      componentProps: {
        allowClear: true,
        showSearch: true,
        placeholder: $t('ui.placeholder.select'),
        api: async () => {
          const result = await fetchListWarehouses(
            new PaginationQuery({ paging: { page: 1, pageSize: 500 } }),
          );
          return result?.items ?? [];
        },
        afterFetch: (
          warehouses: Array<{
            code?: string;
            enable?: boolean;
            name?: string;
          }>,
        ) =>
          warehouses
            .filter((w) => w.enable)
            .map((w) => ({ label: `${w.code} — ${w.name}`, value: w.code })),
      },
    },
    {
      component: 'Textarea',
      fieldName: 'remark',
      label: $t('ui.table.remark'),
      formItemClass: 'sm:col-span-2',
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
        rows: 3,
      },
    },
  ],
});

const [Drawer, drawerApi] = useVbenDrawer({
  class: 'w-[780px] max-w-[95vw]',
  onCancel() {
    drawerApi.close();
  },
  async onOpenChange(isOpen: boolean) {
    if (!isOpen) return;

    data.value = drawerApi.getData<Record<string, any>>();
    items.splice(0, items.length);
    newItem.skuCode = '';
    newItem.quantity = undefined;
    newItem.unitPrice = undefined;
    await baseFormApi.resetForm();

    if (!data.value?.create && data.value?.row?.id) {
      await Promise.all([
        loadPartnerMaps(),
        (async () => {
          try {
            const full = await apiClient.purchaseOrderService.Get({
              id: data.value?.row.id,
            });
            if (full?.id) {
              data.value = { ...data.value, row: full };
            }
          } catch {
            // fallback to list row
          }
        })(),
      ]);

      if (data.value?.row?.status === 'DRAFT') {
        for (const item of data.value.row.items ?? []) {
          items.push({
            skuCode: item.skuCode ?? '',
            quantity:
              item.quantity != null ? Number(item.quantity) : undefined,
            unitPrice: item.unitPrice != null ? Number(item.unitPrice) : 0,
          });
        }
      }
    }

    if (data.value?.row && !data.value?.create) {
      baseFormApi.setValues({
        supplierCode: data.value.row.supplierCode,
        warehouseCode: data.value.row.warehouseCode,
        remark: data.value.row.remark,
      });
    }

    setLoading(false);
  },
});

async function handleSave() {
  if (!isEditable.value) {
    drawerApi.close();
    return;
  }

  const validate = await baseFormApi.validate();
  if (!validate.valid) return;

  const values = await baseFormApi.getValues();
  const payloadItems = items
    .filter((i) => i.skuCode.trim() && i.quantity && i.quantity > 0)
    .map(
      (i): procurementservicev1_PurchaseOrderItem => ({
        skuCode: i.skuCode.trim(),
        quantity: String(i.quantity),
        unitPrice: String(i.unitPrice ?? 0),
      }),
    );

  if (payloadItems.length === 0) {
    notification.warning({
      message: $t('page.purchaseOrder.itemsRequired'),
    });
    return;
  }

  setLoading(true);
  try {
    await (isCreate.value
      ? apiClient.purchaseOrderService.Create({
          data: {
            supplierCode: values.supplierCode,
            warehouseCode: values.warehouseCode,
            remark: values.remark,
            items: payloadItems,
          },
        })
      : apiClient.purchaseOrderService.Update({
          id: data.value?.row.id,
          data: {
            supplierCode: values.supplierCode,
            warehouseCode: values.warehouseCode,
            remark: values.remark,
            items: payloadItems,
          },
          updateMask: 'supplierCode,warehouseCode,remark,items',
        }));

    notification.success({
      message: isCreate.value
        ? $t('ui.notification.create_success')
        : $t('ui.notification.update_success'),
    });
    drawerApi.close();
  } catch {
    notification.error({
      message: isCreate.value
        ? $t('ui.notification.create_failed')
        : $t('ui.notification.update_failed'),
    });
  } finally {
    setLoading(false);
  }
}

async function handlePrint() {
  if (!data.value?.row?.id) return;
  printing.value = true;
  try {
    await printPurchaseOrder(data.value.row);
  } catch {
    notification.error({
      message: $t('ui.notification.operation_failed'),
    });
  } finally {
    printing.value = false;
  }
}

async function handleAction(
  action: 'approve' | 'cancel' | 'complete' | 'reject' | 'submit',
) {
  const id = data.value?.row?.id;
  if (!id) return;

  actionLoading.value = true;
  setLoading(true);
  try {
    if (action === 'submit') {
      await apiClient.purchaseOrderService.Submit({ id });
    } else if (action === 'approve') {
      await apiClient.purchaseOrderService.Approve({ id });
    } else if (action === 'reject') {
      await apiClient.purchaseOrderService.Reject({ id });
    } else if (action === 'cancel') {
      await apiClient.purchaseOrderService.Cancel({ id });
    } else {
      await apiClient.purchaseOrderService.Complete({ id });
    }

    notification.success({
      message: $t('ui.notification.operation_success'),
    });
    drawerApi.close();
  } catch {
    notification.error({
      message: $t('ui.notification.operation_failed'),
    });
  } finally {
    actionLoading.value = false;
    setLoading(false);
  }
}

function addItem() {
  if (!newItem.skuCode.trim() || !newItem.quantity || newItem.quantity <= 0) {
    notification.warning({ message: $t('page.purchaseOrder.itemInvalid') });
    return;
  }
  items.push({
    skuCode: newItem.skuCode.trim(),
    quantity: newItem.quantity,
    unitPrice: newItem.unitPrice ?? 0,
  });
  newItem.skuCode = '';
  newItem.quantity = undefined;
  newItem.unitPrice = undefined;
}

function removeItem(index: number) {
  items.splice(index, 1);
}

function setLoading(loading: boolean) {
  actionLoading.value = loading;
  drawerApi.setState({ confirmLoading: loading });
}
</script>

<template>
  <Drawer :title="getTitle">
    <template #title>
      <div class="flex items-center gap-2.5">
        <span class="font-semibold">{{ getTitle }}</span>
        <ATag
          v-if="!isCreate && data?.row?.status"
          :color="purchaseOrderStatusToColor(data.row.status)"
          class="!m-0"
        >
          {{ purchaseOrderStatusToName(data.row.status) }}
        </ATag>
      </div>
    </template>

    <div class="flex flex-col gap-5">
      <!-- 基本信息：新建/草稿态为表单；只读态为摘要卡片 -->
      <section>
        <div
          class="text-muted-foreground border-border mb-3 border-b pb-2 text-xs font-semibold tracking-wider uppercase"
        >
          {{ $t('page.purchaseOrder.sectionOrderInfo') }}
        </div>

        <BaseForm v-if="isEditable" />

        <div
          v-else
          class="bg-muted/30 border-border grid grid-cols-1 gap-x-6 gap-y-3.5 rounded-lg border p-4 sm:grid-cols-2"
        >
          <div>
            <div class="text-muted-foreground mb-1 text-xs">
              {{ $t('page.purchaseOrder.supplierCode') }}
            </div>
            <div class="text-foreground text-sm font-medium">
              {{ supplierDisplay }}
            </div>
          </div>

          <div>
            <div class="text-muted-foreground mb-1 text-xs">
              {{ $t('page.purchaseOrder.warehouseCode') }}
            </div>
            <div class="text-foreground text-sm font-medium">
              {{ warehouseDisplay }}
            </div>
          </div>

          <div>
            <div class="text-muted-foreground mb-1 text-xs">
              {{ $t('page.purchaseOrder.totalAmountLabel') }}
            </div>
            <div class="text-primary font-mono text-base font-semibold tabular-nums">
              ¥ {{ formatMoney(totalAmountCents) }}
            </div>
          </div>

          <div>
            <div class="text-muted-foreground mb-1 text-xs">
              {{ $t('ui.table.createdAt') }}
            </div>
            <div class="text-foreground font-mono text-sm tabular-nums">
              {{ formatDateTime(data?.row?.createdAt) }}
            </div>
          </div>

          <div class="sm:col-span-2">
            <div class="text-muted-foreground mb-1 text-xs">
              {{ $t('ui.table.remark') }}
            </div>
            <div class="text-foreground/90 text-sm whitespace-pre-wrap">
              {{ data?.row?.remark || '—' }}
            </div>
          </div>
        </div>
      </section>

      <!-- 采购明细 -->
      <section>
        <div
          class="text-muted-foreground border-border mb-3 flex items-center justify-between border-b pb-2"
        >
          <span class="text-xs font-semibold tracking-wider uppercase">
            {{ $t('page.purchaseOrder.items') }}
          </span>
          <span class="text-xs font-normal tabular-nums">
            {{ $t('page.purchaseOrder.summaryItems') }}: {{ displayLines.length }}
          </span>
        </div>

        <!-- 可编辑明细 -->
        <template v-if="isEditable">
          <div
            class="bg-muted/30 border-border mb-3 grid grid-cols-1 gap-2 rounded-lg border p-3 sm:grid-cols-[1.6fr_0.9fr_1fr_auto]"
          >
            <AInput
              v-model:value="newItem.skuCode"
              :placeholder="$t('page.purchaseOrder.skuCode')"
              allow-clear
              class="font-mono"
              @press-enter="addItem"
            />
            <AInputNumber
              v-model:value="newItem.quantity"
              :min="1"
              :placeholder="$t('page.purchaseOrder.quantity')"
              class="w-full tabular-nums"
              @press-enter="addItem"
            />
            <AInputNumber
              v-model:value="newItem.unitPrice"
              :min="0"
              :placeholder="$t('page.purchaseOrder.unitPriceCents')"
              class="w-full tabular-nums"
              @press-enter="addItem"
            />
            <AButton
              type="primary"
              class="inline-flex items-center justify-center gap-1"
              @click="addItem"
            >
              <template #icon>
                <LucidePlus class="size-3.5" />
              </template>
              {{ $t('page.purchaseOrder.addItem') }}
            </AButton>
          </div>

          <div class="border-border overflow-hidden rounded-lg border">
            <VxeTable
              v-if="items.length > 0"
              :border="false"
              :data="items"
              size="small"
            >
              <VxeColumn
                field="skuCode"
                :title="$t('page.purchaseOrder.skuCode')"
                min-width="130"
              >
                <template #default="{ row }">
                  <span class="font-mono text-xs">{{ row.skuCode }}</span>
                </template>
              </VxeColumn>
              <VxeColumn
                align="right"
                field="quantity"
                :title="$t('page.purchaseOrder.quantity')"
                width="90"
              />
              <VxeColumn
                align="right"
                field="unitPrice"
                :title="$t('page.purchaseOrder.unitPrice')"
                width="115"
              >
                <template #default="{ row }">
                  <span class="font-mono tabular-nums">
                    {{ formatMoney(row.unitPrice) }}
                  </span>
                </template>
              </VxeColumn>
              <VxeColumn
                align="right"
                field="amount"
                :title="$t('page.purchaseOrder.amount')"
                width="120"
              >
                <template #default="{ row }">
                  <span class="font-mono font-medium tabular-nums">
                    {{ formatMoney((row.quantity || 0) * (row.unitPrice || 0)) }}
                  </span>
                </template>
              </VxeColumn>
              <VxeColumn
                align="center"
                :title="$t('ui.table.action')"
                width="76"
              >
                <template #default="{ rowIndex }">
                  <AButton
                    danger
                    size="small"
                    type="link"
                    @click="removeItem(rowIndex)"
                  >
                    <template #icon>
                      <LucideTrash2 class="size-3.5" />
                    </template>
                  </AButton>
                </template>
              </VxeColumn>
            </VxeTable>

            <div
              v-else
              class="text-muted-foreground px-4 py-8 text-center text-xs"
            >
              {{ $t('page.purchaseOrder.emptyItems') }}
            </div>
          </div>
        </template>

        <!-- 只读明细 -->
        <template v-else>
          <div class="border-border overflow-hidden rounded-lg border">
            <VxeTable
              :border="false"
              :data="readonlyItems"
              show-header-overflow
              size="small"
            >
              <VxeColumn
                field="skuCode"
                :title="$t('page.purchaseOrder.skuCode')"
                min-width="140"
              >
                <template #default="{ row }">
                  <span class="font-mono text-xs">{{ row.skuCode }}</span>
                </template>
              </VxeColumn>
              <VxeColumn
                align="right"
                field="quantity"
                :title="$t('page.purchaseOrder.quantity')"
                width="90"
              />
              <VxeColumn
                align="right"
                field="receivedQuantity"
                :title="$t('page.purchaseOrder.receivedQuantity')"
                width="100"
              />
              <VxeColumn
                align="right"
                field="unitPrice"
                :title="$t('page.purchaseOrder.unitPrice')"
                width="115"
              >
                <template #default="{ row }">
                  <span class="font-mono tabular-nums">
                    {{ formatMoney(row.unitPrice) }}
                  </span>
                </template>
              </VxeColumn>
              <VxeColumn
                align="right"
                field="amount"
                :title="$t('page.purchaseOrder.amount')"
                width="120"
              >
                <template #default="{ row }">
                  <span class="font-mono font-medium tabular-nums">
                    {{ formatMoney(row.amount) }}
                  </span>
                </template>
              </VxeColumn>
              <VxeColumn
                v-if="showReadonlyActionsColumn"
                align="center"
                :title="$t('ui.table.action')"
                width="145"
              >
                <template #default="{ row }">
                  <div class="flex items-center justify-center gap-1">
                    <AButton
                      v-if="
                        isApproved &&
                        (row.quantity ?? 0) - (row.receivedQuantity ?? 0) > 0
                      "
                      class="!px-1"
                      size="small"
                      type="link"
                      @click="handleReceive(row)"
                    >
                      {{ $t('page.purchaseOrder.button.receive') }}
                    </AButton>
                    <AButton
                      v-if="isReturnable && (row.receivedQuantity ?? 0) > 0"
                      class="!px-1"
                      size="small"
                      type="link"
                      @click="handleReturn(row)"
                    >
                      {{ $t('page.stockPicking.return.purchaseTitle') }}
                    </AButton>
                    <ATag
                      v-else-if="isApproved"
                      class="!m-0 self-center"
                      color="green"
                    >
                      {{ row.receivedQuantity ?? 0 }}/{{ row.quantity ?? 0 }}
                    </ATag>
                  </div>
                </template>
              </VxeColumn>
            </VxeTable>
          </div>
        </template>

        <!-- 合计条 -->
        <div
          v-if="displayLines.length > 0"
          class="bg-muted/20 border-border mt-2.5 flex flex-wrap items-center justify-end gap-x-6 gap-y-1 rounded-lg border px-4 py-2.5 text-sm"
        >
          <span class="text-muted-foreground">
            {{ $t('page.purchaseOrder.summaryQuantity') }}:
            <strong class="text-foreground ml-1 font-mono tabular-nums">
              {{ totalQuantity }}
            </strong>
          </span>
          <span class="text-muted-foreground">
            {{ $t('page.purchaseOrder.summaryAmount') }}:
            <strong class="text-primary ml-1 font-mono text-base tabular-nums">
              ¥ {{ formatMoney(totalAmountCents) }}
            </strong>
          </span>
        </div>
      </section>
    </div>

    <!-- 统一底部操作栏：消除重复「取消」与多余「确认」按钮 -->
    <template #footer>
      <div class="flex w-full items-center justify-between gap-2">
        <div>
          <AButton
            v-if="!isCreate"
            :loading="printing"
            class="inline-flex items-center gap-1"
            @click="handlePrint"
          >
            <template #icon>
              <LucidePrinter class="size-3.5" />
            </template>
            {{ $t('page.purchaseOrder.button.print') }}
          </AButton>
        </div>

        <div class="flex items-center gap-2">
          <!-- 新建 / 草稿 -->
          <template v-if="isCreate">
            <AButton @click="drawerApi.close()">
              {{ $t('ui.button.cancel') }}
            </AButton>
            <AButton
              :loading="actionLoading"
              type="primary"
              @click="handleSave"
            >
              {{ $t('ui.button.save') }}
            </AButton>
          </template>

          <template v-else-if="isDraft">
            <APopconfirm
              :title="$t('page.purchaseOrder.confirmCancel')"
              @confirm="handleAction('cancel')"
            >
              <AButton danger :loading="actionLoading">
                {{ $t('page.purchaseOrder.button.cancel') }}
              </AButton>
            </APopconfirm>
            <AButton :loading="actionLoading" @click="handleSave">
              {{ $t('ui.button.save') }}
            </AButton>
            <AButton
              :loading="actionLoading"
              type="primary"
              @click="handleAction('submit')"
            >
              {{ $t('page.purchaseOrder.button.submit') }}
            </AButton>
          </template>

          <!-- 待审批 -->
          <template v-else-if="data?.row?.status === 'SUBMITTED'">
            <APopconfirm
              :title="$t('page.purchaseOrder.confirmCancel')"
              @confirm="handleAction('cancel')"
            >
              <AButton :loading="actionLoading">
                {{ $t('page.purchaseOrder.button.cancel') }}
              </AButton>
            </APopconfirm>
            <APopconfirm
              :title="$t('page.purchaseOrder.confirmReject')"
              @confirm="handleAction('reject')"
            >
              <AButton danger :loading="actionLoading">
                {{ $t('page.purchaseOrder.button.reject') }}
              </AButton>
            </APopconfirm>
            <AButton
              :loading="actionLoading"
              type="primary"
              @click="handleAction('approve')"
            >
              {{ $t('page.purchaseOrder.button.approve') }}
            </AButton>
          </template>

          <!-- 已通过 -->
          <template v-else-if="data?.row?.status === 'APPROVED'">
            <APopconfirm
              :title="$t('page.purchaseOrder.confirmCancel')"
              @confirm="handleAction('cancel')"
            >
              <AButton :loading="actionLoading">
                {{ $t('page.purchaseOrder.button.cancel') }}
              </AButton>
            </APopconfirm>
            <AButton
              :loading="actionLoading"
              type="primary"
              @click="handleAction('complete')"
            >
              {{ $t('page.purchaseOrder.button.complete') }}
            </AButton>
          </template>

          <!-- 终态：只展示关闭按钮 -->
          <template v-else>
            <AButton @click="drawerApi.close()">
              {{ $t('ui.button.close') }}
            </AButton>
          </template>
        </div>
      </div>
    </template>

    <ReceiveModal />
    <PurchaseReturnModal />
  </Drawer>
</template>
