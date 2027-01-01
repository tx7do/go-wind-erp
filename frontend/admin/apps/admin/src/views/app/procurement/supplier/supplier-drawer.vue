<script lang="ts" setup>
import type { FormInstance, Rule } from 'ant-design-vue/es/form';

import { computed, reactive, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { $t } from '@vben/locales';

import {
  Form as AForm,
  FormItem as AFormItem,
  Input as AInput,
  RadioGroup as ARadioGroup,
  Textarea as ATextarea,
  notification,
} from 'ant-design-vue';

import { apiClient, enableBoolList, makeUpdateMask } from '#/api';

interface SupplierFormState {
  code: string;
  contact: string;
  enable: boolean;
  name: string;
  phone: string;
  remark: string;
}

const formRef = ref<FormInstance>();
const drawerData = ref<Record<string, any>>();

const formState = reactive<SupplierFormState>({
  code: '',
  name: '',
  contact: '',
  phone: '',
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
    ? $t('ui.modal.create', { moduleName: $t('page.supplier.moduleName') })
    : $t('ui.modal.update', { moduleName: $t('page.supplier.moduleName') }),
);

function resetFormState() {
  formState.code = '';
  formState.name = '';
  formState.contact = '';
  formState.phone = '';
  formState.enable = true;
  formState.remark = '';
  formRef.value?.clearValidate();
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

    const payload = {
      code: formState.code.trim(),
      name: formState.name.trim(),
      contact: formState.contact.trim(),
      phone: formState.phone.trim(),
      enable: formState.enable,
      remark: formState.remark.trim(),
    };

    try {
      await (drawerData.value?.create
        ? apiClient.supplierService.Create({ data: { ...payload } })
        : apiClient.supplierService.Update({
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
    <AForm
      ref="formRef"
      :model="formState"
      :rules="rules"
      class="px-1 pt-1"
      layout="vertical"
    >
      <!-- 基本信息 -->
      <section class="mb-5">
        <div
          class="text-muted-foreground border-border mb-3.5 border-b pb-2 text-xs font-semibold tracking-wider uppercase"
        >
          {{ $t('page.supplier.sectionBasic') }}
        </div>

        <div class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
          <AFormItem :label="$t('page.supplier.code')" name="code">
            <AInput
              v-model:value="formState.code"
              :placeholder="$t('page.supplier.codePlaceholder')"
              allow-clear
              class="font-mono"
            />
          </AFormItem>

          <AFormItem :label="$t('page.supplier.enable')" name="enable">
            <ARadioGroup
              v-model:value="formState.enable"
              :options="enableBoolList"
              button-style="solid"
              option-type="button"
            />
          </AFormItem>
        </div>

        <AFormItem :label="$t('page.supplier.name')" name="name">
          <AInput
            v-model:value="formState.name"
            :placeholder="$t('ui.placeholder.input')"
            allow-clear
          />
        </AFormItem>
      </section>

      <!-- 联系信息 -->
      <section class="mb-5">
        <div
          class="text-muted-foreground border-border mb-3.5 border-b pb-2 text-xs font-semibold tracking-wider uppercase"
        >
          {{ $t('page.supplier.sectionContact') }}
        </div>

        <div class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
          <AFormItem :label="$t('page.supplier.contact')" name="contact">
            <AInput
              v-model:value="formState.contact"
              :placeholder="$t('ui.placeholder.input')"
              allow-clear
            />
          </AFormItem>

          <AFormItem :label="$t('page.supplier.phone')" name="phone">
            <AInput
              v-model:value="formState.phone"
              :placeholder="$t('ui.placeholder.input')"
              allow-clear
              class="tabular-nums"
            />
          </AFormItem>
        </div>
      </section>

      <!-- 备注信息 -->
      <section>
        <div
          class="text-muted-foreground border-border mb-3.5 border-b pb-2 text-xs font-semibold tracking-wider uppercase"
        >
          {{ $t('page.supplier.sectionRemark') }}
        </div>

        <AFormItem :label="$t('ui.table.remark')" name="remark">
          <ATextarea
            v-model:value="formState.remark"
            :maxlength="500"
            :placeholder="$t('page.supplier.remarkPlaceholder')"
            :rows="4"
            allow-clear
            show-count
          />
        </AFormItem>
      </section>
    </AForm>
  </Drawer>
</template>
