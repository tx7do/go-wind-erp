<script lang="ts" setup>
import type { FormInstance } from 'ant-design-vue';
import type { Rule } from 'ant-design-vue/es/form';

import { computed, reactive, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';

import {
  Form,
  FormItem,
  Input,
  InputNumber,
  notification,
  Segmented,
  Textarea,
} from 'ant-design-vue';

import { apiClient, type billingservicev1_Plan as Plan } from '#/api';
import { $t } from '#/locales';

interface FormState {
  code: string;
  description: string;
  maxOrdersMonthly: number;
  maxUsers: number;
  name: string;
  priceYuan: number;
  remark: string;
  sortOrder: number;
  status: 'OFF' | 'ON';
}

const emit = defineEmits<{
  (e: 'success'): void;
}>();

const data = ref<{ create?: boolean; row?: Plan }>();
const formRef = ref<FormInstance>();

const defaultState = (): FormState => ({
  code: '',
  name: '',
  priceYuan: 0,
  maxUsers: 0,
  maxOrdersMonthly: 0,
  sortOrder: 0,
  status: 'ON',
  description: '',
  remark: '',
});

const formState = reactive<FormState>(defaultState());

const rules = computed<Record<string, Rule[]>>(() => ({
  code: [{ required: true, message: $t('ui.formRules.required') }],
  name: [{ required: true, message: $t('ui.formRules.required') }],
}));

const statusOptions = [
  { label: '启用', value: 'ON' },
  { label: '停用', value: 'OFF' },
];

const getTitle = computed(() =>
  data.value?.create ? '创建套餐' : '编辑套餐',
);

const [Drawer, drawerApi] = useVbenDrawer({
  class: 'w-[560px]',
  onCancel() {
    drawerApi.close();
  },
  async onConfirm() {
    try {
      await formRef.value?.validate();
    } catch {
      return;
    }

    drawerApi.setState({ confirmLoading: true });
    const payload: Plan = {
      id: data.value?.row?.id,
      code: formState.code.trim(),
      name: formState.name.trim(),
      priceCents: String(Math.round((formState.priceYuan || 0) * 100)),
      maxUsers: String(Math.max(0, Math.round(formState.maxUsers || 0))),
      maxOrdersMonthly: String(
        Math.max(0, Math.round(formState.maxOrdersMonthly || 0)),
      ),
      sortOrder: Math.round(formState.sortOrder || 0),
      status: formState.status,
      description: formState.description.trim() || undefined,
      remark: formState.remark.trim() || undefined,
    };

    try {
      if (data.value?.create) {
        await apiClient.planAdminService.Create({ data: payload });
        notification.success({ message: $t('ui.notification.create_success') });
      } else {
        await apiClient.planAdminService.Update({
          data: payload,
          updateMask:
            'name,price_cents,max_users,max_orders_monthly,sort_order,status,description,remark',
        });
        notification.success({ message: $t('ui.notification.update_success') });
      }
      emit('success');
      drawerApi.close();
    } catch {
      notification.error({
        message: data.value?.create
          ? $t('ui.notification.create_failed')
          : $t('ui.notification.update_failed'),
      });
    } finally {
      drawerApi.setState({ confirmLoading: false });
    }
  },
  onOpenChange(isOpen: boolean) {
    if (!isOpen) return;
    data.value = drawerApi.getData<{ create?: boolean; row?: Plan }>();
    formRef.value?.clearValidate();

    const row = data.value?.row;
    if (!data.value?.create && row) {
      Object.assign(formState, defaultState(), {
        code: row.code ?? '',
        name: row.name ?? '',
        priceYuan: Number(row.priceCents ?? 0) / 100,
        maxUsers: Number(row.maxUsers ?? 0),
        maxOrdersMonthly: Number(row.maxOrdersMonthly ?? 0),
        sortOrder: Number(row.sortOrder ?? 0),
        status: row.status === 'OFF' ? 'OFF' : 'ON',
        description: row.description ?? '',
        remark: row.remark ?? '',
      });
    } else {
      Object.assign(formState, defaultState());
    }
    drawerApi.setState({ confirmLoading: false });
  },
});
</script>

<template>
  <Drawer class="w-[560px]" :title="getTitle">
    <Form ref="formRef" :model="formState" :rules="rules" layout="vertical">
      <div class="space-y-4">
        <div
          class="rounded-lg border border-border bg-muted/20 p-4"
        >
          <div class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
            <FormItem name="code" :label="$t('page.billing.code')">
              <Input
                v-model:value="formState.code"
                :disabled="!data?.create"
                allow-clear
                class="font-mono"
                placeholder="如 STANDARD"
              />
            </FormItem>

            <FormItem name="name" :label="$t('page.billing.name')">
              <Input
                v-model:value="formState.name"
                allow-clear
                placeholder="如 标准版"
              />
            </FormItem>

            <FormItem name="priceYuan" label="月价（元）">
              <InputNumber
                v-model:value="formState.priceYuan"
                :min="0"
                :precision="2"
                class="w-full font-mono"
              />
            </FormItem>

            <FormItem name="sortOrder" :label="$t('ui.table.sortOrder')">
              <InputNumber
                v-model:value="formState.sortOrder"
                :min="0"
                :precision="0"
                class="w-full font-mono"
              />
            </FormItem>

            <FormItem name="maxUsers" label="用户上限（0 为不限量）">
              <InputNumber
                v-model:value="formState.maxUsers"
                :min="0"
                :precision="0"
                class="w-full font-mono"
              />
            </FormItem>

            <FormItem name="maxOrdersMonthly" label="月单量上限（0 为不限量）">
              <InputNumber
                v-model:value="formState.maxOrdersMonthly"
                :min="0"
                :precision="0"
                class="w-full font-mono"
              />
            </FormItem>

            <FormItem
              name="status"
              :label="$t('ui.table.status')"
              class="sm:col-span-2 !mb-0"
            >
              <Segmented
                v-model:value="formState.status"
                block
                :options="statusOptions"
              />
            </FormItem>
          </div>
        </div>

        <div class="rounded-lg border border-border bg-muted/20 p-4">
          <FormItem name="description" label="套餐描述">
            <Textarea
              v-model:value="formState.description"
              :rows="3"
              allow-clear
              placeholder="简要说明套餐适用场景与核心权益"
            />
          </FormItem>

          <FormItem name="remark" :label="$t('ui.table.remark')" class="!mb-0">
            <Textarea
              v-model:value="formState.remark"
              :rows="2"
              allow-clear
              :placeholder="$t('ui.placeholder.input')"
            />
          </FormItem>
        </div>
      </div>
    </Form>
  </Drawer>
</template>
