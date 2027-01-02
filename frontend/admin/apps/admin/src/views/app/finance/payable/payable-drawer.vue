<script lang="ts" setup>
import type { financeservicev1_Payment_Method } from '#/api/generated/admin/service/v1';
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
  fetchListSuppliers,
  PaginationQuery,
  payableStatusToColor,
  payableStatusToName,
  paymentMethodList,
} from '#/api';

const data = ref<Record<string, any>>();
const formRef = ref<FormInstance>();
const acting = ref(false);
const supplierOptions = ref<Array<{ label: string; value: string }>>([]);
const suppliersLoading = ref(false);

const createForm = reactive({
  supplierCode: undefined as string | undefined,
  amountYuan: undefined as number | undefined,
  remark: '',
});

const paymentAmountYuan = ref<number | undefined>();
const paymentMethod = ref<string>('BANK_TRANSFER');

const isCreate = computed(() => Boolean(data.value?.create));
const payableStatus = computed(() => data.value?.row?.status);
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

const canPay = computed(
  () => payableStatus.value === 'PENDING' || payableStatus.value === 'PARTIAL',
);
const canCancel = computed(
  () => payableStatus.value === 'PENDING' && paidAmountCents.value === 0,
);

const createRules = computed<Record<string, Rule[]>>(() => ({
  supplierCode: [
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
    ? $t('ui.modal.create', { moduleName: $t('page.payable.moduleName') })
    : data.value?.row?.payableNumber || $t('page.payable.moduleName'),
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

async function loadSuppliers() {
  suppliersLoading.value = true;
  try {
    const resp = await fetchListSuppliers(
      new PaginationQuery({ paging: { page: 1, pageSize: 500 } }),
    );
    supplierOptions.value = (resp?.items ?? [])
      .filter((s) => s.enable !== false && s.code)
      .map((s) => ({
        label: s.name ? `${s.code} — ${s.name}` : (s.code as string),
        value: s.code as string,
      }));
  } catch {
    supplierOptions.value = [];
  } finally {
    suppliersLoading.value = false;
  }
}

function fillRemaining() {
  paymentAmountYuan.value = Number((remainingCents.value / 100).toFixed(2));
}

function resetForms() {
  createForm.supplierCode = undefined;
  createForm.amountYuan = undefined;
  createForm.remark = '';
  paymentAmountYuan.value = undefined;
  paymentMethod.value = 'BANK_TRANSFER';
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
      loadSuppliers();
    } else if (remainingCents.value > 0) {
      paymentAmountYuan.value = Number((remainingCents.value / 100).toFixed(2));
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
    await apiClient.payableService.Create({
      data: {
        supplierCode: createForm.supplierCode,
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

async function handlePay() {
  const amountCents = Math.round((Number(paymentAmountYuan.value) || 0) * 100);
  if (amountCents <= 0) {
    notification.warning({ message: '请输入大于 0 的付款金额' });
    return;
  }
  acting.value = true;
  try {
    await apiClient.paymentService.Create({
      data: {
        payableId: data.value?.row.id,
        amount: String(amountCents),
        method: paymentMethod.value as financeservicev1_Payment_Method,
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
    await apiClient.payableService.Cancel({ id: data.value?.row.id });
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
          v-if="!isCreate && payableStatus"
          :color="payableStatusToColor(payableStatus)"
          class="!m-0"
        >
          {{ payableStatusToName(payableStatus) }}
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
      <AFormItem :label="$t('page.payable.supplierCode')" name="supplierCode">
        <ASelect
          v-model:value="createForm.supplierCode"
          :loading="suppliersLoading"
          :options="supplierOptions"
          :placeholder="$t('ui.placeholder.select')"
          allow-clear
          option-filter-prop="label"
          show-search
        />
      </AFormItem>

      <AFormItem label="应付总额（元）" name="amountYuan">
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

    <!-- 详情与记录付款 -->
    <div v-else class="flex flex-col gap-5">
      <section
        class="bg-muted/30 border-border rounded-lg border p-4"
      >
        <div class="grid grid-cols-2 gap-x-6 gap-y-3.5">
          <div>
            <div class="text-muted-foreground mb-1 text-xs">
              {{ $t('page.payable.poRef') }}
            </div>
            <div class="font-mono text-sm font-medium">
              {{ data?.row?.poRef || '—' }}
            </div>
          </div>

          <div>
            <div class="text-muted-foreground mb-1 text-xs">
              {{ $t('page.payable.supplierCode') }}
            </div>
            <div class="font-mono text-sm font-medium">
              {{ data?.row?.supplierCode || '—' }}
            </div>
          </div>

          <div>
            <div class="text-muted-foreground mb-1 text-xs">
              {{ $t('page.payable.amount') }}
            </div>
            <div class="font-mono text-base font-semibold tabular-nums">
              <span class="text-muted-foreground mr-0.5 text-xs font-normal">¥</span>
              {{ formatMoney(totalAmountCents) }}
            </div>
          </div>

          <div>
            <div class="text-muted-foreground mb-1 text-xs">
              {{ $t('page.payable.paidAmount') }}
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
            <span class="text-muted-foreground">付款进度</span>
            <span class="font-mono tabular-nums">
              待付
              <strong class="text-amber-500 ml-1">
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

      <!-- 记录付款 -->
      <section v-if="canPay" class="flex flex-col gap-3">
        <div
          class="text-muted-foreground border-border flex items-center justify-between border-b pb-2"
        >
          <span class="text-xs font-semibold tracking-wider uppercase">
            {{ $t('page.payable.recordPayment') }}
          </span>
          <button
            v-if="remainingCents > 0"
            type="button"
            class="text-primary hover:text-primary/80 cursor-pointer text-xs"
            @click="fillRemaining"
          >
            填满待付
          </button>
        </div>

        <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <div>
            <div class="text-muted-foreground mb-1.5 text-xs">
              付款金额（元）
            </div>
            <AInputNumber
              v-model:value="paymentAmountYuan"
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
            <div class="text-muted-foreground mb-1.5 text-xs">付款方式</div>
            <ASelect
              v-model:value="paymentMethod"
              :options="paymentMethodList"
              class="w-full"
            />
          </div>
        </div>

        <div class="flex justify-end">
          <APopconfirm
            :title="`确认记录付款 ¥ ${Number(paymentAmountYuan || 0).toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}？`"
            @confirm="handlePay"
          >
            <AButton :loading="acting" type="primary">
              {{ $t('page.payable.button.pay') }}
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
            title="确认取消该应付单？"
            @confirm="handleCancel"
          >
            <AButton danger :loading="acting">
              {{ $t('page.payable.button.cancel') }}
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
