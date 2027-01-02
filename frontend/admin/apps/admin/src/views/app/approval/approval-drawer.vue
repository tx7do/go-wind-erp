<script lang="ts" setup>
import type { FormInstance, Rule } from 'ant-design-vue/es/form';

import { computed, reactive, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { $t } from '@vben/locales';

import {
  Button as AButton,
  Form as AForm,
  FormItem as AFormItem,
  Input as AInput,
  Popconfirm as APopconfirm,
  Select as ASelect,
  Tag as ATag,
  Textarea as ATextarea,
  notification,
} from 'ant-design-vue';

import {
  apiClient,
  approvalBizTypeList,
  approvalBizTypeToColor,
  approvalBizTypeToName,
  approvalStatusToColor,
  approvalStatusToName,
} from '#/api';

const data = ref<Record<string, any>>();
const formRef = ref<FormInstance>();
const comment = ref('');
const acting = ref(false);

const createForm = reactive({
  title: '',
  bizType: undefined as string | undefined,
  bizRef: '',
  summary: '',
  remark: '',
});

const rules = computed<Record<string, Rule[]>>(() => ({
  title: [
    {
      required: true,
      whitespace: true,
      message: $t('ui.placeholder.input'),
      trigger: 'blur',
    },
  ],
  bizType: [
    {
      required: true,
      message: $t('ui.placeholder.select'),
      trigger: 'change',
    },
  ],
}));

const isCreate = computed(() => data.value?.mode === 'create');
const status = computed(() => data.value?.row?.status);
const isPending = computed(() => status.value === 'PENDING');

const getTitle = computed(() =>
  isCreate.value
    ? $t('ui.modal.create', { moduleName: $t('page.approval.moduleName') })
    : $t('page.approval.moduleName'),
);

function resetForms() {
  createForm.title = '';
  createForm.bizType = undefined;
  createForm.bizRef = '';
  createForm.summary = '';
  createForm.remark = '';
  comment.value = '';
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
    if (!isCreate.value) {
      comment.value = data.value?.row?.comment ?? '';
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
    await apiClient.approvalRequestService.Create({
      data: {
        title: createForm.title.trim(),
        bizType: createForm.bizType,
        bizRef: createForm.bizRef.trim(),
        summary: createForm.summary.trim(),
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

async function handleAction(action: 'approve' | 'cancel' | 'reject') {
  const id = data.value?.row?.id;
  if (!id) return;

  acting.value = true;
  try {
    if (action === 'approve') {
      await apiClient.approvalRequestService.Approve({
        id,
        comment: comment.value.trim() || undefined,
      });
    } else if (action === 'reject') {
      await apiClient.approvalRequestService.Reject({
        id,
        comment: comment.value.trim() || undefined,
      });
    } else {
      await apiClient.approvalRequestService.Cancel({ id });
    }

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
          v-if="!isCreate && status"
          :color="approvalStatusToColor(status)"
          class="!m-0"
        >
          {{ approvalStatusToName(status) }}
        </ATag>
      </div>
    </template>

    <!-- 发起审批 -->
    <AForm
      v-if="isCreate"
      ref="formRef"
      :model="createForm"
      :rules="rules"
      class="px-1 pt-1"
      layout="vertical"
    >
      <AFormItem :label="$t('page.approval.title')" name="title">
        <AInput
          v-model:value="createForm.title"
          :placeholder="$t('ui.placeholder.input')"
          allow-clear
        />
      </AFormItem>

      <div class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
        <AFormItem :label="$t('page.approval.bizType')" name="bizType">
          <ASelect
            v-model:value="createForm.bizType"
            :options="approvalBizTypeList"
            :placeholder="$t('ui.placeholder.select')"
            allow-clear
            option-filter-prop="label"
            show-search
          />
        </AFormItem>

        <AFormItem :label="$t('page.approval.bizRef')" name="bizRef">
          <AInput
            v-model:value="createForm.bizRef"
            :placeholder="$t('ui.placeholder.input')"
            allow-clear
            class="font-mono"
          />
        </AFormItem>
      </div>

      <AFormItem :label="$t('page.approval.summary')" name="summary">
        <ATextarea
          v-model:value="createForm.summary"
          :maxlength="500"
          :placeholder="$t('ui.placeholder.input')"
          :rows="3"
          allow-clear
          show-count
        />
      </AFormItem>

      <AFormItem :label="$t('ui.table.remark')" name="remark">
        <ATextarea
          v-model:value="createForm.remark"
          :maxlength="500"
          :placeholder="$t('ui.placeholder.input')"
          :rows="3"
          allow-clear
          show-count
        />
      </AFormItem>
    </AForm>

    <!-- 审批详情与操作 -->
    <div v-else class="flex flex-col gap-5">
      <section class="bg-muted/30 border-border rounded-lg border p-4">
        <div class="grid grid-cols-1 gap-x-6 gap-y-3.5 sm:grid-cols-2">
          <div class="sm:col-span-2">
            <div class="text-muted-foreground mb-1 text-xs">
              {{ $t('page.approval.title') }}
            </div>
            <div class="text-foreground text-sm font-semibold">
              {{ data?.row?.title || '—' }}
            </div>
          </div>

          <div>
            <div class="text-muted-foreground mb-1 text-xs">
              {{ $t('page.approval.bizType') }}
            </div>
            <ATag
              :color="approvalBizTypeToColor(data?.row?.bizType)"
              class="!m-0 text-xs"
            >
              {{ approvalBizTypeToName(data?.row?.bizType) }}
            </ATag>
          </div>

          <div>
            <div class="text-muted-foreground mb-1 text-xs">
              {{ $t('page.approval.bizRef') }}
            </div>
            <div class="font-mono text-xs break-all">
              {{ data?.row?.bizRef || '—' }}
            </div>
          </div>

          <div v-if="(data?.row?.totalSteps ?? 1) > 1" class="sm:col-span-2">
            <div class="text-muted-foreground mb-1 text-xs">
              {{ $t('page.approval.progress') }}
            </div>
            <div class="font-mono text-xs tabular-nums">
              {{
                $t('page.approval.stepOf', {
                  current: data?.row?.currentStep ?? 1,
                  total: data?.row?.totalSteps,
                })
              }}
            </div>
          </div>

          <div class="sm:col-span-2">
            <div class="text-muted-foreground mb-1 text-xs">
              {{ $t('page.approval.summary') }}
            </div>
            <div class="text-foreground/90 text-sm whitespace-pre-wrap">
              {{ data?.row?.summary || '—' }}
            </div>
          </div>
        </div>
      </section>

      <section>
        <div class="text-muted-foreground mb-2 text-xs font-medium">
          {{ $t('page.approval.comment') }}
        </div>
        <ATextarea
          v-model:value="comment"
          :disabled="!isPending"
          :maxlength="500"
          :placeholder="$t('page.approval.commentHint')"
          :rows="4"
          show-count
        />
      </section>
    </div>

    <!-- 统一底部操作栏 -->
    <template #footer>
      <div class="flex w-full items-center justify-between gap-2">
        <div>
          <APopconfirm
            v-if="!isCreate && isPending"
            title="确认撤销该审批申请？"
            @confirm="handleAction('cancel')"
          >
            <AButton :loading="acting">
              {{ $t('page.approval.button.cancelRequest') }}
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

          <template v-else-if="isPending">
            <APopconfirm
              title="确认驳回该审批申请？"
              @confirm="handleAction('reject')"
            >
              <AButton danger :loading="acting">
                {{ $t('page.approval.button.reject') }}
              </AButton>
            </APopconfirm>
            <AButton
              :loading="acting"
              type="primary"
              @click="handleAction('approve')"
            >
              {{ $t('page.approval.button.approve') }}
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
