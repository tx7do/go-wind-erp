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
  Textarea as ATextarea,
  notification,
} from 'ant-design-vue';

import { useCreateStockPicking } from '#/api';

interface PickingFormState {
  plannedQuantity: number | undefined;
  productCode: string;
  remark: string;
}

const formRef = ref<FormInstance>();
const formState = reactive<PickingFormState>({
  productCode: '',
  plannedQuantity: undefined,
  remark: '',
});

const rules = computed<Record<string, Rule[]>>(() => ({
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

const getTitle = computed(() =>
  $t('ui.modal.create', {
    moduleName: $t('page.stockPicking.moduleName'),
  }),
);

function resetFormState() {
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

    setLoading(true);
    try {
      await createMutation.mutateAsync({
        pickingType: 'INTERNAL',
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
      setLoading(false);
    }
  },
});

function setLoading(loading: boolean) {
  drawerApi.setState({ confirmLoading: loading });
}
</script>

<template>
  <Drawer :title="getTitle" class="w-[520px] max-w-[95vw]">
    <AForm
      ref="formRef"
      :model="formState"
      :rules="rules"
      class="px-1 pt-1"
      layout="vertical"
    >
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

      <AFormItem :label="$t('ui.table.remark')" name="remark">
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
