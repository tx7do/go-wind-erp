<script lang="ts" setup>
import type { FormInstance, Rule } from 'ant-design-vue/es/form';

import { computed, reactive, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { $t } from '@vben/locales';

import {
  Form as AForm,
  FormItem as AFormItem,
  Input as AInput,
  InputNumber as AInputNumber,
  Select as ASelect,
  Textarea as ATextarea,
  notification,
} from 'ant-design-vue';

import {
  fetchListWarehouses,
  PaginationQuery,
  useCreateStockPicking,
} from '#/api';

interface TransferFormState {
  fromWarehouseCode: string | undefined;
  plannedQuantity: number | undefined;
  productCode: string;
  remark: string;
  toWarehouseCode: string | undefined;
}

const formRef = ref<FormInstance>();
const warehouseOptions = ref<Array<{ label: string; value: string }>>([]);
const warehousesLoading = ref(false);

const formState = reactive<TransferFormState>({
  fromWarehouseCode: undefined,
  toWarehouseCode: undefined,
  productCode: '',
  plannedQuantity: undefined,
  remark: '',
});

const rules = computed<Record<string, Rule[]>>(() => ({
  fromWarehouseCode: [
    {
      required: true,
      message: $t('ui.placeholder.select'),
      trigger: 'change',
    },
  ],
  toWarehouseCode: [
    {
      required: true,
      message: $t('ui.placeholder.select'),
      trigger: 'change',
    },
  ],
  productCode: [
    {
      required: true,
      whitespace: true,
      message: $t('ui.placeholder.input'),
      trigger: 'blur',
    },
  ],
  plannedQuantity: [
    {
      required: true,
      type: 'number',
      min: 1,
      message: $t('ui.placeholder.input'),
      trigger: 'change',
    },
  ],
}));

const getTitle = computed(() => $t('page.stockPicking.transfer.title'));

async function loadWarehouses() {
  warehousesLoading.value = true;
  try {
    const result = await fetchListWarehouses(
      new PaginationQuery({ paging: { page: 1, pageSize: 500 } }),
    );
    warehouseOptions.value = (result?.items ?? [])
      .filter((w) => w.enable && w.code)
      .map((w) => ({
        label: w.name ? `${w.code} — ${w.name}` : (w.code as string),
        value: w.code as string,
      }));
  } catch {
    warehouseOptions.value = [];
  } finally {
    warehousesLoading.value = false;
  }
}

function resetFormState() {
  formState.fromWarehouseCode = undefined;
  formState.toWarehouseCode = undefined;
  formState.productCode = '';
  formState.plannedQuantity = undefined;
  formState.remark = '';
  formRef.value?.clearValidate();
}

const createMutation = useCreateStockPicking();

const [Drawer, drawerApi] = useVbenDrawer({
  onCancel() {
    drawerApi.close();
  },

  async onConfirm() {
    try {
      await formRef.value?.validate();
    } catch {
      return;
    }

    if (
      formState.fromWarehouseCode &&
      formState.toWarehouseCode &&
      formState.fromWarehouseCode === formState.toWarehouseCode
    ) {
      notification.error({
        message: $t('page.stockPicking.transfer.sameWarehouse'),
      });
      return;
    }

    setLoading(true);
    try {
      await createMutation.mutateAsync({
        pickingType: 'INTERNAL',
        fromWarehouseCode: formState.fromWarehouseCode,
        toWarehouseCode: formState.toWarehouseCode,
        moves: [
          {
            productCode: formState.productCode.trim(),
            plannedQuantity: formState.plannedQuantity,
          },
        ],
        remark: formState.remark.trim(),
      });

      notification.success({
        message: $t('ui.notification.create_success'),
      });
      drawerApi.close();
    } catch {
      notification.error({
        message: $t('ui.notification.create_failed'),
      });
    } finally {
      setLoading(false);
    }
  },

  onOpenChange(isOpen: boolean) {
    if (isOpen) {
      resetFormState();
      loadWarehouses();
      setLoading(false);
    }
  },
});

function setLoading(loading: boolean) {
  drawerApi.setState({ confirmLoading: loading });
}
</script>

<template>
  <Drawer :title="getTitle" class="w-[540px] max-w-[95vw]">
    <AForm
      ref="formRef"
      :model="formState"
      :rules="rules"
      class="px-1 pt-1"
      layout="vertical"
    >
      <div class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
        <AFormItem
          :label="$t('page.stockPicking.transfer.fromWarehouse')"
          name="fromWarehouseCode"
        >
          <ASelect
            v-model:value="formState.fromWarehouseCode"
            :loading="warehousesLoading"
            :options="warehouseOptions"
            :placeholder="$t('ui.placeholder.select')"
            allow-clear
            option-filter-prop="label"
            show-search
          />
        </AFormItem>

        <AFormItem
          :label="$t('page.stockPicking.transfer.toWarehouse')"
          name="toWarehouseCode"
        >
          <ASelect
            v-model:value="formState.toWarehouseCode"
            :loading="warehousesLoading"
            :options="warehouseOptions"
            :placeholder="$t('ui.placeholder.select')"
            allow-clear
            option-filter-prop="label"
            show-search
          />
        </AFormItem>
      </div>

      <div class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
        <AFormItem
          :label="$t('page.stockPicking.productCode')"
          name="productCode"
        >
          <AInput
            v-model:value="formState.productCode"
            :placeholder="$t('ui.placeholder.input')"
            allow-clear
            class="font-mono"
          />
        </AFormItem>

        <AFormItem
          :label="$t('page.stockPicking.plannedQuantity')"
          name="plannedQuantity"
        >
          <AInputNumber
            v-model:value="formState.plannedQuantity"
            :min="1"
            :placeholder="$t('ui.placeholder.input')"
            :precision="0"
            class="w-full tabular-nums"
          />
        </AFormItem>
      </div>

      <AFormItem :label="$t('page.stockPicking.transfer.remark')" name="remark">
        <ATextarea
          v-model:value="formState.remark"
          :maxlength="500"
          :placeholder="$t('ui.placeholder.input')"
          :rows="4"
          allow-clear
          show-count
        />
      </AFormItem>
    </AForm>
  </Drawer>
</template>
