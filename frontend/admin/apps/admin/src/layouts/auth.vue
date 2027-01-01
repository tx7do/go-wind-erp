<script lang="ts" setup>
// 对齐 go-wind-admin：登录等认证页左上角不放品牌信息，仅保留右上角工具栏与左侧品牌展示区。
import { computed } from 'vue';

import { AuthPageLayout } from '@vben/layouts';

import { $t } from '#/locales';

const brandFeatures = computed(() => [
  { icon: 'lucide:shopping-cart', label: $t('page.auth.brandFeatureScm') },
  { icon: 'lucide:warehouse', label: $t('page.auth.brandFeatureWms') },
  { icon: 'lucide:wallet', label: $t('page.auth.brandFeatureFinance') },
  { icon: 'lucide:shield-check', label: $t('page.auth.brandFeatureApproval') },
]);
</script>

<template>
  <AuthPageLayout
    :features="brandFeatures"
    :page-description="$t('authentication.pageDesc')"
    :page-title="$t('authentication.pageTitle')"
  >
    <!-- 自定义工具栏 -->
    <!-- <template #toolbar></template> -->
  </AuthPageLayout>
</template>
