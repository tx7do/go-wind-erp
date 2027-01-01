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
  notification,
  RadioGroup as ARadioGroup,
  Textarea as ATextarea,
} from 'ant-design-vue';

import { apiClient, enableBoolList, makeUpdateMask } from '#/api';

interface CustomerFormState {
  code: string;
  contact: string;
  creditLimitYuan: number | undefined;
  enable: boolean;
  name: string;
  phone: string;
  remark: string;
}

const formRef = ref<FormInstance>();
const drawerData = ref<Record<string, any>>();

const formState = reactive<CustomerFormState>({
  code: '',
  name: '',
  contact: '',
  phone: '',
  creditLimitYuan: undefined,
  enable: true,
  remark: '',
});

const rules = computed<Record<string, Rule[]>>(() => ({
  code: [
    {
      required: true,
      whitespace: true,
      message: $t('ui.placeholder.input'),
      trigger: 'blur',
    },
  ],
  name: [
    {
      required: true,
      whitespace: true,
      message: $t('ui.placeholder.input'),
      trigger: 'blur',
    },
  ],
  enable: [
    {
      required: true,
      type: 'boolean',
      message: $t('ui.placeholder.select'),
      trigger: 'change',
    },
  ],
}));

const getTitle = computed(() =>
  drawerData.value?.create
    ? $t('ui.modal.create', { moduleName: $t('page.customer.moduleName') })
    : $t('ui.modal.update', { moduleName: $t('page.customer.moduleName') }),
);

function resetFormState() {
  formState.code = '';
  formState.name = '';
  formState.contact = '';
  formState.phone = '';
  formState.creditLimitYuan = undefined;
  formState.enable = true;
  formState.remark = '';
  formRef.value?.clearValidate();
}

function formatCurrencyInput(value: number | string | undefined) {
  if (value === undefined || value === null || value === '') return '';
  return `${value}`.replaceAll(/\B(?=(\d{3})+(?!\d))/g, ',');
}

function parseCurrencyInput(value: string) {
  return value.replaceAll(/¥\s?|(,*)/g, '');
}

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

    // 信用额度：界面元 → 存储分；空或 0 = 不限（0）
    const payload = {
      code: formState.code.trim(),
      name: formState.name.trim(),
      contact: formState.contact.trim(),
      phone: formState.phone.trim(),
      enable: formState.enable,
      remark: formState.remark.trim(),
      creditLimit: String(
        Math.round((Number(formState.creditLimitYuan) || 0) * 100),
      ),
    };

    try {
      await (drawerData.value?.create
        ? apiClient.customerService.Create({ data: { ...payload } })
        : apiClient.customerService.Update({
            id: drawerData.value?.row.id,
            data: { ...payload },
            updateMask: makeUpdateMask(Object.keys(payload)),
          }));

      notification.success({
        message: drawerData.value?.create
          ? $t('ui.notification.create_success')
          : $t('ui.notification.update_success'),
      });
      drawerApi.close();
    } catch {
      notification.error({
        message: drawerData.value?.create
          ? $t('ui.notification.create_failed')
          : $t('ui.notification.update_failed'),
      });
    } finally {
      setLoading(false);
    }
  },

  onOpenChange(isOpen: boolean) {
    if (isOpen) {
      drawerData.value = drawerApi.getData<Record<string, any>>();
      resetFormState();

      const row = drawerData.value?.row;
      if (row && !drawerData.value?.create) {
        formState.code = row.code ?? '';
        formState.name = row.name ?? '';
        formState.contact = row.contact ?? '';
        formState.phone = row.phone ?? '';
        formState.enable = row.enable !== false;
        formState.remark = row.remark ?? '';
        const limitNum = Number(row.creditLimit ?? 0);
        formState.creditLimitYuan =
          row.creditLimit != null && !Number.isNaN(limitNum)
            ? limitNum / 100
            : undefined;
      }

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
    <a-form
      ref="formRef"
      :model="formState"
      :rules="rules"
      layout="vertical"
      class="px-1 pt-1"
    >
      <!-- 基本信息 -->
      <section class="mb-5">
        <div
          class="text-muted-foreground border-border mb-3.5 border-b pb-2 text-xs font-semibold tracking-wider uppercase"
        >
          {{ $t('page.customer.sectionBasic') }}
        </div>

        <div class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
          <a-form-item :label="$t('page.customer.code')" name="code">
            <a-input
              v-model:value="formState.code"
              :placeholder="$t('page.customer.codePlaceholder')"
              allow-clear
              class="font-mono"
            />
          </a-form-item>

          <a-form-item :label="$t('page.customer.enable')" name="enable">
            <a-radio-group
              v-model:value="formState.enable"
              button-style="solid"
              option-type="button"
              :options="enableBoolList"
            />
          </a-form-item>
        </div>

        <a-form-item :label="$t('page.customer.name')" name="name">
          <a-input
            v-model:value="formState.name"
            :placeholder="$t('ui.placeholder.input')"
            allow-clear
          />
        </a-form-item>
      </section>

      <!-- 联系信息 -->
      <section class="mb-5">
        <div
          class="text-muted-foreground border-border mb-3.5 border-b pb-2 text-xs font-semibold tracking-wider uppercase"
        >
          {{ $t('page.customer.sectionContact') }}
        </div>

        <div class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
          <a-form-item :label="$t('page.customer.contact')" name="contact">
            <a-input
              v-model:value="formState.contact"
              :placeholder="$t('ui.placeholder.input')"
              allow-clear
            />
          </a-form-item>

          <a-form-item :label="$t('page.customer.phone')" name="phone">
            <a-input
              v-model:value="formState.phone"
              :placeholder="$t('ui.placeholder.input')"
              allow-clear
              class="tabular-nums"
            />
          </a-form-item>
        </div>
      </section>

      <!-- 信用与备注 -->
      <section>
        <div
          class="text-muted-foreground border-border mb-3.5 border-b pb-2 text-xs font-semibold tracking-wider uppercase"
        >
          {{ $t('page.customer.sectionCredit') }}
        </div>

        <a-form-item
          :label="$t('page.customer.creditLimitLabel')"
          :extra="$t('page.customer.creditLimitHint')"
          name="creditLimitYuan"
        >
          <a-input-number
            v-model:value="formState.creditLimitYuan"
            :formatter="formatCurrencyInput"
            :min="0"
            :parser="parseCurrencyInput"
            :placeholder="$t('page.customer.creditLimitHint')"
            :precision="2"
            prefix="¥"
            class="w-full tabular-nums"
          />
        </a-form-item>

        <a-form-item :label="$t('ui.table.remark')" name="remark">
          <a-textarea
            v-model:value="formState.remark"
            :maxlength="500"
            :placeholder="$t('page.customer.remarkPlaceholder')"
            :rows="4"
            allow-clear
            show-count
          />
        </a-form-item>
      </section>
    </a-form>
  </Drawer>
</template>
