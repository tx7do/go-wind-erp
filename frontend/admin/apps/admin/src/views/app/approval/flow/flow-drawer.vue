<script lang="ts" setup>
import type { FormInstance, Rule } from 'ant-design-vue/es/form';

import { computed, reactive, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import {
  LucideArrowRight,
  LucideChevronDown,
  LucidePlus,
  LucideTrash2,
} from '@vben/icons';
import { $t } from '@vben/locales';

import {
  Button as AButton,
  Form as AForm,
  FormItem as AFormItem,
  Input as AInput,
  Select as ASelect,
  Tooltip as ATooltip,
  notification,
} from 'ant-design-vue';

import { apiClient, approvalBizTypeList } from '#/api';

export interface RoleOption {
  label: string;
  name?: string;
  value: string;
}

interface StepDraft {
  id: number;
  name: string;
  roleCode: string | undefined;
}

let stepUid = 1;

function createEmptyStep(name = '', roleCode?: string): StepDraft {
  return {
    id: stepUid++,
    name,
    roleCode: roleCode || undefined,
  };
}

const formRef = ref<FormInstance>();
const saving = ref(false);
const submitted = ref(false);

const editingId = ref<null | number>(null);
const roleOptions = ref<RoleOption[]>([]);

const form = reactive({
  bizType: 'PURCHASE_ORDER',
  name: '',
});

const stepRows = ref<StepDraft[]>([createEmptyStep()]);

const isEdit = computed(() => editingId.value !== null);

const getTitle = computed(() =>
  isEdit.value
    ? $t('ui.modal.update', { moduleName: $t('page.approvalFlow.moduleName') })
    : $t('ui.modal.create', { moduleName: $t('page.approvalFlow.moduleName') }),
);

const roleNameMap = computed(() => {
  const map = new Map<string, string>();
  for (const item of roleOptions.value) {
    map.set(item.value, item.name || item.value);
  }
  return map;
});

const hasPreviewContent = computed(() =>
  stepRows.value.some((r) => r.name.trim() || r.roleCode),
);

const rules = computed<Record<string, Rule[]>>(() => ({
  bizType: [
    {
      required: true,
      message: $t('ui.placeholder.select'),
      trigger: 'change',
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
}));

function setLoading(loading: boolean) {
  saving.value = loading;
  drawerApi.setState({ confirmLoading: loading });
}

function resetState() {
  submitted.value = false;
  formRef.value?.clearValidate();
  setLoading(false);
}

const [Drawer, drawerApi] = useVbenDrawer({
  onCancel() {
    drawerApi.close();
  },
  onOpenChange(isOpen: boolean) {
    if (!isOpen) return;
    resetState();
    const payload = drawerApi.getData<{
      mode?: 'create' | 'edit';
      roleOptions?: RoleOption[];
      row?: any;
    }>();

    roleOptions.value = payload?.roleOptions ?? [];

    if (payload?.mode === 'edit' && payload.row) {
      editingId.value = payload.row.id ? Number(payload.row.id) : null;
      form.bizType = payload.row.bizType ?? '';
      form.name = payload.row.name ?? '';
      const rawSteps = payload.row.steps ?? [];
      stepRows.value =
        rawSteps.length > 0
          ? rawSteps.map((st: any) => createEmptyStep(st.name ?? '', st.roleCode))
          : [createEmptyStep()];
    } else {
      editingId.value = null;
      form.bizType = 'PURCHASE_ORDER';
      form.name = '';
      stepRows.value = [createEmptyStep()];
    }
  },
});

function addStep() {
  stepRows.value.push(createEmptyStep());
}

function removeStep(index: number) {
  if (stepRows.value.length <= 1) return;
  stepRows.value.splice(index, 1);
}

function moveStep(index: number, delta: -1 | 1) {
  const target = index + delta;
  if (target < 0 || target >= stepRows.value.length) return;
  const list = [...stepRows.value];
  const [moved] = list.splice(index, 1);
  if (!moved) return;
  list.splice(target, 0, moved);
  stepRows.value = list;
}

function roleDisplayName(roleCode?: string): string {
  if (!roleCode) return '';
  return roleNameMap.value.get(roleCode) || roleCode;
}

async function handleSave() {
  submitted.value = true;

  try {
    await formRef.value?.validate();
  } catch {
    return;
  }

  if (stepRows.value.length === 0) {
    notification.warning({ message: $t('page.approvalFlow.stepsRequired') });
    return;
  }
  if (stepRows.value.some((r) => !r.roleCode)) {
    notification.warning({ message: $t('page.approvalFlow.stepRoleRequired') });
    return;
  }

  setLoading(true);
  try {
    const payload = {
      bizType: form.bizType,
      name: form.name.trim(),
      steps: stepRows.value.map((r) => ({
        name: r.name.trim(),
        roleCode: r.roleCode as string,
      })),
    };
    if (editingId.value) {
      await apiClient.approvalFlowService.Update({
        data: { id: editingId.value, ...payload },
      } as any);
    } else {
      await apiClient.approvalFlowService.Create({ data: payload } as any);
    }
    notification.success({ message: $t('ui.notification.operation_success') });
    drawerApi.setData({ saved: true });
    drawerApi.close();
  } catch (e: any) {
    notification.error({
      message: e?.message || $t('ui.notification.operation_failed'),
    });
  } finally {
    setLoading(false);
  }
}
</script>

<template>
  <Drawer :title="getTitle" class="w-[600px] max-w-[95vw]">
    <div class="flex flex-col gap-6 px-1 pt-1">
      <!-- 基本信息：无外框，保持清爽 -->
      <AForm
        ref="formRef"
        :model="form"
        :rules="rules"
        layout="vertical"
        class="grid grid-cols-1 gap-x-4 sm:grid-cols-2"
      >
        <AFormItem
          :label="$t('page.approvalFlow.bizTypeLabel')"
          name="bizType"
          class="!mb-0"
        >
          <ASelect
            v-model:value="form.bizType"
            :disabled="isEdit"
            :options="approvalBizTypeList"
            :placeholder="$t('ui.placeholder.select')"
            option-filter-prop="label"
            show-search
          />
          <div v-if="isEdit" class="text-muted-foreground mt-1 text-xs">
            {{ $t('page.approvalFlow.bizTypeLocked') }}
          </div>
        </AFormItem>

        <AFormItem
          :label="$t('page.approvalFlow.name')"
          name="name"
          class="!mb-0"
        >
          <AInput
            v-model:value="form.name"
            :placeholder="$t('ui.placeholder.input')"
            allow-clear
          />
        </AFormItem>
      </AForm>

      <!-- 分隔线 + 审批级 -->
      <section class="border-border/60 border-t pt-5">
        <div class="mb-4 flex items-center justify-between">
          <div class="flex items-baseline gap-2">
            <h3 class="text-foreground text-sm font-medium">
              {{ $t('page.approvalFlow.steps') }}
            </h3>
            <span class="text-muted-foreground text-xs tabular-nums">
              {{
                $t('page.approvalFlow.stepsBadge', { count: stepRows.length })
              }}
            </span>
          </div>
          <AButton
            class="inline-flex items-center gap-1"
            size="small"
            type="link"
            @click="addStep"
          >
            <template #icon>
              <LucidePlus class="size-3.5" />
            </template>
            {{ $t('page.approvalFlow.addStep') }}
          </AButton>
        </div>

        <div class="flex flex-col">
          <div
            v-for="(row, index) in stepRows"
            :key="row.id"
            class="relative flex gap-3 pb-3.5 last:pb-0"
          >
            <!-- 左侧时间线节点 -->
            <div class="flex w-6 shrink-0 flex-col items-center pt-1">
              <span
                class="bg-primary/15 text-primary z-10 flex size-6 shrink-0 items-center justify-center rounded-full font-mono text-xs font-semibold"
              >
                {{ index + 1 }}
              </span>
              <span
                v-if="index < stepRows.length - 1"
                class="bg-border/70 mt-1.5 w-px flex-1"
              />
            </div>

            <!-- 右侧步骤内容（轻边框、明确标签） -->
            <div
              class="bg-muted/20 border-border/70 flex-1 rounded-lg border px-3.5 py-3 transition-colors"
              :class="{
                'border-red-500/60': submitted && !row.roleCode,
              }"
            >
              <div class="grid grid-cols-1 gap-3 sm:grid-cols-12">
                <div class="sm:col-span-5">
                  <div class="text-muted-foreground mb-1 text-xs">
                    {{ $t('page.approvalFlow.stepNameLabel') }}
                  </div>
                  <AInput
                    v-model:value="row.name"
                    :placeholder="$t('page.approvalFlow.stepName')"
                    allow-clear
                  />
                </div>

                <div class="sm:col-span-7">
                  <div class="mb-1 flex items-center justify-between gap-2">
                    <span class="text-muted-foreground text-xs">
                      <span class="mr-0.5 text-red-500">*</span>
                      {{ $t('page.approvalFlow.stepRoleLabel') }}
                    </span>
                    <div
                      v-if="stepRows.length > 1"
                      class="flex items-center gap-0.5"
                    >
                      <ATooltip :title="$t('page.approvalFlow.moveUp')">
                        <AButton
                          :disabled="index === 0"
                          size="small"
                          type="text"
                          class="!h-5 !px-1"
                          @click="moveStep(index, -1)"
                        >
                          <template #icon>
                            <LucideChevronDown class="size-3.5 rotate-180" />
                          </template>
                        </AButton>
                      </ATooltip>
                      <ATooltip :title="$t('page.approvalFlow.moveDown')">
                        <AButton
                          :disabled="index === stepRows.length - 1"
                          size="small"
                          type="text"
                          class="!h-5 !px-1"
                          @click="moveStep(index, 1)"
                        >
                          <template #icon>
                            <LucideChevronDown class="size-3.5" />
                          </template>
                        </AButton>
                      </ATooltip>
                      <ATooltip :title="$t('common.delete')">
                        <AButton
                          danger
                          size="small"
                          type="text"
                          class="!h-5 !px-1"
                          @click="removeStep(index)"
                        >
                          <template #icon>
                            <LucideTrash2 class="size-3.5" />
                          </template>
                        </AButton>
                      </ATooltip>
                    </div>
                  </div>

                  <ASelect
                    v-model:value="row.roleCode"
                    :options="roleOptions"
                    :placeholder="$t('page.approvalFlow.stepRole')"
                    :status="submitted && !row.roleCode ? 'error' : undefined"
                    class="w-full"
                    option-filter-prop="label"
                    show-search
                  />
                  <div
                    v-if="submitted && !row.roleCode"
                    class="mt-1 text-xs text-red-500"
                  >
                    {{ $t('page.approvalFlow.stepRoleRequired') }}
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </section>

      <!-- 轻量流程预览（仅在有填写内容或超过 1 级时显示） -->
      <div
        v-if="hasPreviewContent || stepRows.length > 1"
        class="bg-muted/25 flex flex-wrap items-center gap-1.5 rounded-md px-3 py-2 text-xs"
      >
        <span class="text-muted-foreground mr-1">
          {{ $t('page.approvalFlow.preview') }}:
        </span>
        <span class="text-muted-foreground">
          {{ $t('page.approvalFlow.previewStart') }}
        </span>
        <template v-for="(row, index) in stepRows" :key="row.id">
          <LucideArrowRight class="text-muted-foreground/70 size-3 shrink-0" />
          <span class="text-foreground font-medium">
            {{ index + 1 }}.
            {{ row.name.trim() || $t('page.approvalFlow.defaultStepName') }}
            <span
              v-if="row.roleCode"
              class="text-muted-foreground font-normal"
            >
              ({{ roleDisplayName(row.roleCode) }})
            </span>
          </span>
        </template>
        <LucideArrowRight class="text-muted-foreground/70 size-3 shrink-0" />
        <span class="text-emerald-500 font-medium">
          {{ $t('page.approvalFlow.previewEnd') }}
        </span>
      </div>
    </div>

    <template #footer>
      <div class="flex w-full items-center justify-end gap-2">
        <AButton @click="drawerApi.close()">
          {{ $t('ui.button.cancel') }}
        </AButton>
        <AButton :loading="saving" type="primary" @click="handleSave">
          {{ $t('ui.button.save') }}
        </AButton>
      </div>
    </template>
  </Drawer>
</template>
