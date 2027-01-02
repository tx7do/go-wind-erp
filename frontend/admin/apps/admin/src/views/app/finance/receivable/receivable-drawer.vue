<script lang="ts" setup>
import type { financeservicev1_Receipt_Method } from '#/api/generated/admin/service/v1';
import type { FormInstance, Rule } from 'ant-design-vue/es/form';

import { computed, reactive, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { $t } from '@vben/locales';

import {
  Button as AButton,
  Form as AForm,
  FormItem as AFormItem,
  InputNumber as AInputNumber,
  Popconfirm as APopconfirm,
  Progress as AProgress,
  Select as ASelect,
  Tag as ATag,
  Textarea as ATextarea,
  notification,
} from 'ant-design-vue';

import {
  apiClient,
  fetchListCustomers,
  PaginationQuery,
  receivableStatusToColor,
  receivableStatusToName,
  receiptMethodList,
} from '#/api';

const data = ref<Record<string, any>>();
const formRef = ref<FormInstance>();
const acting = ref(false);
const customerOptions = ref<Array<{ label: string; value: string }>>([]);
const customersLoading = ref(false);

const createForm = reactive({
  customerCode: undefined as string | undefined,
  amountYuan: undefined as number | undefined,
  remark: '',
});

const receiptAmountYuan = ref<number | undefined>();
const receiptMethod = ref<string>('BANK_TRANSFER');

const isCreate = computed(() => Boolean(data.value?.create));
const receivableStatus = computed(() => data.value?.row?.status);
const totalAmountCents = computed(() => Number(data.value?.row?.amount ?? 0));
const paidAmountCents = computed(() => Number(data.value?.row?.paidAmount ?? 0));
const remainingCents = computed(() =>
  Math.max(0, totalAmountCents.value - paidAmountCents.value),
);
const paidPercent = computed(() => {
  if (totalAmountCents.value <= 0) return 0;
  return Math.min(
    100,
    Number(((paidAmountCents.value / totalAmountCents.value) * 100).toFixed(1)),
  );
});

const canReceive = computed(
  () =>
    receivableStatus.value === 'PENDING' || receivableStatus.value === 'PARTIAL',
);
const canCancel = computed(
  () => receivableStatus.value === 'PENDING' && paidAmountCents.value === 0,
);

const createRules = computed<Record<string, Rule[]>>(() => ({
  customerCode: [
    {
      required: true,
      message: $t('ui.placeholder.select'),
      trigger: 'change',
    },
  ],
  amountYuan: [
    {
      required: true,
      type: 'number',
      min: 0.01,
      message: $t('ui.placeholder.input'),
      trigger: 'change',
    },
  ],
}));

const getTitle = computed(() =>
  isCreate.value
    ? $t('ui.modal.create', { moduleName: $t('page.receivable.moduleName') })
    : data.value?.row?.receivableNumber || $t('page.receivable.moduleName'),
);

function formatMoney(cents?: null | number | string): string {
  const num = Number(cents ?? 0);
  if (Number.isNaN(num)) return '0.00';
  return (num / 100).toLocaleString('zh-CN', {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  });
}

function formatCurrencyInput(value: number | string | undefined) {
  if (value === undefined || value === null || value === '') return '';
  return `${value}`.replaceAll(/\B(?=(\d{3})+(?!\d))/g, ',');
}

function parseCurrencyInput(value: string) {
  return value.replaceAll(/¥\s?|(,*)/g, '');
}

async function loadCustomers() {
  customersLoading.value = true;
  try {
    const resp = await fetchListCustomers(
      new PaginationQuery({ paging: { page: 1, pageSize: 500 } }),
    );
    customerOptions.value = (resp?.items ?? [])
      .filter((c) => c.enable !== false && c.code)
      .map((c) => ({
        label: c.name ? `${c.code} — ${c.name}` : (c.code as string),
        value: c.code as string,
      }));
  } catch {
    customerOptions.value = [];
  } finally {
    customersLoading.value = false;
  }
}

function fillRemaining() {
  receiptAmountYuan.value = Number((remainingCents.value / 100).toFixed(2));
}

function resetForms() {
  createForm.customerCode = undefined;
  createForm.amountYuan = undefined;
  createForm.remark = '';
  receiptAmountYuan.value = undefined;
  receiptMethod.value = 'BANK_TRANSFER';
  formRef.value?.clearValidate();
}

const [Drawer, drawerApi] = useVbenDrawer({
  onCancel() {
    drawerApi.close();
  },
  onOpenChange(isOpen: boolean) {
    if (!isOpen) return;
    data.value = drawerApi.getData<Record<string, any>>();
    resetForms();
    if (isCreate.value) {
      loadCustomers();
    } else if (remainingCents.value > 0) {
      receiptAmountYuan.value = Number((remainingCents.value / 100).toFixed(2));
    }
    setLoading(false);
  },
});

async function handleCreate() {
  try {
    await formRef.value?.validate();
  } catch {
    return;
  }

  setLoading(true);
  try {
    await apiClient.receivableService.Create({
      data: {
        customerCode: createForm.customerCode,
        amount: String(Math.round((Number(createForm.amountYuan) || 0) * 100)),
        remark: createForm.remark.trim(),
      },
    });
    notification.success({ message: $t('ui.notification.create_success') });
    drawerApi.close();
  } catch {
    notification.error({ message: $t('ui.notification.create_failed') });
  } finally {
    setLoading(false);
  }
}

async function handleReceipt() {
  const amountCents = Math.round((Number(receiptAmountYuan.value) || 0) * 100);
  if (amountCents <= 0) {
    notification.warning({ message: '请输入大于 0 的收款金额' });
    return;
  }
  acting.value = true;
  try {
    await apiClient.receiptService.Create({
      data: {
        receivableId: data.value?.row.id,
        amount: String(amountCents),
        method: receiptMethod.value as financeservicev1_Receipt_Method,
      },
    });
    notification.success({ message: $t('ui.notification.operation_success') });
    drawerApi.close();
  } catch {
    notification.error({ message: $t('ui.notification.operation_failed') });
  } finally {
    acting.value = false;
  }
}

async function handleCancel() {
  acting.value = true;
  try {
    await apiClient.receivableService.Cancel({ id: data.value?.row.id });
    notification.success({ message: $t('ui.notification.operation_success') });
    drawerApi.close();
  } catch {
    notification.error({ message: $t('ui.notification.operation_failed') });
  } finally {
    acting.value = false;
  }
}

function setLoading(loading: boolean) {
  acting.value = loading;
  drawerApi.setState({ confirmLoading: loading });
}
</script>

<template>
  <Drawer :title="getTitle" class="w-[560px] max-w-[95vw]">
    <template #title>
      <div class="flex items-center gap-2.5">
        <span class="font-semibold">{{ getTitle }}</span>
        <ATag
          v-if="!isCreate && receivableStatus"
          :color="receivableStatusToColor(receivableStatus)"
          class="!m-0"
        >
          {{ receivableStatusToName(receivableStatus) }}
        </ATag>
      </div>
    </template>

    <!-- 手工建账 -->
    <AForm
      v-if="isCreate"
      ref="formRef"
      :model="createForm"
      :rules="createRules"
      class="px-1 pt-1"
      layout="vertical"
    >
      <AFormItem :label="$t('page.receivable.customerCode')" name="customerCode">
        <ASelect
          v-model:value="createForm.customerCode"
          :loading="customersLoading"
          :options="customerOptions"
          :placeholder="$t('ui.placeholder.select')"
          allow-clear
          option-filter-prop="label"
          show-search
        />
      </AFormItem>

      <AFormItem label="应收总额（元）" name="amountYuan">
        <AInputNumber
          v-model:value="createForm.amountYuan"
          :formatter="formatCurrencyInput"
          :min="0.01"
          :parser="parseCurrencyInput"
          :precision="2"
          class="w-full tabular-nums"
          placeholder="请输入金额（元）"
          prefix="¥"
        />
      </AFormItem>

      <AFormItem :label="$t('ui.table.remark')" name="remark">
        <ATextarea
          v-model:value="createForm.remark"
          :maxlength="500"
          :placeholder="$t('ui.placeholder.input')"
          :rows="4"
          allow-clear
          show-count
        />
      </AFormItem>
    </AForm>

    <!-- 详情与记录收款 -->
    <div v-else class="flex flex-col gap-5">
      <section class="bg-muted/30 border-border rounded-lg border p-4">
        <div class="grid grid-cols-2 gap-x-6 gap-y-3.5">
          <div>
            <div class="text-muted-foreground mb-1 text-xs">
              {{ $t('page.receivable.soRef') }}
            </div>
            <div class="font-mono text-sm font-medium">
              {{ data?.row?.soRef || '—' }}
            </div>
          </div>

          <div>
            <div class="text-muted-foreground mb-1 text-xs">
              {{ $t('page.receivable.customerCode') }}
            </div>
            <div class="font-mono text-sm font-medium">
              {{ data?.row?.customerCode || '—' }}
            </div>
          </div>

          <div>
            <div class="text-muted-foreground mb-1 text-xs">
              {{ $t('page.receivable.amount') }}
            </div>
            <div class="font-mono text-base font-semibold tabular-nums">
              <span class="text-muted-foreground mr-0.5 text-xs font-normal">¥</span>
              {{ formatMoney(totalAmountCents) }}
            </div>
          </div>

          <div>
            <div class="text-muted-foreground mb-1 text-xs">
              {{ $t('page.receivable.paidAmount') }}
            </div>
            <div
              class="font-mono text-base font-semibold text-emerald-500 tabular-nums"
            >
              <span class="mr-0.5 text-xs font-normal opacity-80">¥</span>
              {{ formatMoney(paidAmountCents) }}
            </div>
          </div>
        </div>

        <div class="border-border/70 mt-3.5 border-t pt-3">
          <div class="mb-1.5 flex items-center justify-between text-xs">
            <span class="text-muted-foreground">收款进度</span>
            <span class="font-mono tabular-nums">
              待收
              <strong class="ml-1 text-amber-500">
                ¥ {{ formatMoney(remainingCents) }}
              </strong>
            </span>
          </div>
          <AProgress
            :percent="paidPercent"
            :stroke-color="paidPercent >= 100 ? '#10b981' : '#3b82f6'"
            size="small"
          />
        </div>
      </section>

      <!-- 记录收款 -->
      <section v-if="canReceive" class="flex flex-col gap-3">
        <div
          class="text-muted-foreground border-border flex items-center justify-between border-b pb-2"
        >
          <span class="text-xs font-semibold tracking-wider uppercase">
            {{ $t('page.receivable.recordReceipt') }}
          </span>
          <button
            v-if="remainingCents > 0"
            type="button"
            class="text-primary hover:text-primary/80 cursor-pointer text-xs"
            @click="fillRemaining"
          >
            填满待收
          </button>
        </div>

        <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <div>
            <div class="text-muted-foreground mb-1.5 text-xs">
              收款金额（元）
            </div>
            <AInputNumber
              v-model:value="receiptAmountYuan"
              :formatter="formatCurrencyInput"
              :min="0.01"
              :parser="parseCurrencyInput"
              :precision="2"
              class="w-full tabular-nums"
              placeholder="请输入金额（元）"
              prefix="¥"
            />
          </div>
          <div>
            <div class="text-muted-foreground mb-1.5 text-xs">收款方式</div>
            <ASelect
              v-model:value="receiptMethod"
              :options="receiptMethodList"
              class="w-full"
            />
          </div>
        </div>

        <div class="flex justify-end">
          <APopconfirm
            :title="`确认记录收款 ¥ ${Number(receiptAmountYuan || 0).toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}？`"
            @confirm="handleReceipt"
          >
            <AButton :loading="acting" type="primary">
              {{ $t('page.receivable.button.receipt') }}
            </AButton>
          </APopconfirm>
        </div>
      </section>
    </div>

    <!-- 统一底部操作栏 -->
    <template #footer>
      <div class="flex w-full items-center justify-between">
        <div>
          <APopconfirm
            v-if="!isCreate && canCancel"
            title="确认取消该应收单？"
            @confirm="handleCancel"
          >
            <AButton danger :loading="acting">
              {{ $t('page.receivable.button.cancel') }}
            </AButton>
          </APopconfirm>
        </div>

        <div class="flex items-center gap-2">
          <template v-if="isCreate">
            <AButton @click="drawerApi.close()">
              {{ $t('ui.button.cancel') }}
            </AButton>
            <AButton :loading="acting" type="primary" @click="handleCreate">
              {{ $t('ui.button.save') }}
            </AButton>
          </template>
          <AButton v-else @click="drawerApi.close()">
            {{ $t('ui.button.close') }}
          </AButton>
        </div>
      </div>
    </template>
  </Drawer>
</template>
