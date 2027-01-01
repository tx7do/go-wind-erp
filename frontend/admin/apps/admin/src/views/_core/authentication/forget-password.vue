<script lang="ts" setup>
import type { VbenFormSchema } from '@vben/common-ui';
import type { Recordable } from '@vben/types';

import { computed, ref } from 'vue';

import { AuthenticationForgetPassword, z } from '@vben/common-ui';
import { $t } from '@vben/locales';

defineOptions({ name: 'ForgetPassword' });

const loading = ref(false);

const formSchema = computed((): VbenFormSchema[] => {
  return [
    {
      component: 'VbenInput',
      componentProps: {
        placeholder: 'example@example.com',
      },
      fieldName: 'email',
      label: $t('authentication.email'),
      rules: z
        .string()
        .min(1, { message: $t('authentication.emailTip') })
        .email($t('authentication.emailValidErrorTip')),
    },
  ];
});

function handleSubmit(_value: Recordable<any>) {
  // 重置密码提交由 AuthenticationForgetPassword 内部处理，此处仅占位；
  // 不再打印表单值，避免邮箱等凭证信息泄露到控制台。
}
</script>

<template>
  <div
    class="rounded-3xl border border-border bg-card p-8 shadow-[0_8px_30px_rgba(15,23,42,0.06)] dark:border-[#1e2d45] dark:bg-[#0f1726] dark:shadow-[0_24px_64px_rgba(0,0,0,0.6),inset_0_1px_0_rgba(255,255,255,0.05)]"
  >
    <AuthenticationForgetPassword
      :form-schema="formSchema"
      :loading="loading"
      @submit="handleSubmit"
    />
  </div>
</template>
