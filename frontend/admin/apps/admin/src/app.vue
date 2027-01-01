<script lang="ts" setup>
import { computed } from 'vue';

import { useAntdDesignTokens } from '@vben/hooks';
import { preferences, usePreferences } from '@vben/preferences';

import { App, ConfigProvider, theme } from 'ant-design-vue';

import { antdLocale } from '#/locales';
import { TanstackQueryDevtools } from '#/plugins/vue-query';

defineOptions({ name: 'App' });

const isDev = import.meta.env.DEV;

const { isDark } = usePreferences();
const { tokens } = useAntdDesignTokens();

const tokenTheme = computed(() => {
  const algorithm = isDark.value
    ? [theme.darkAlgorithm]
    : [theme.defaultAlgorithm];

  // antd 紧凑模式算法
  if (preferences.app.compact) {
    algorithm.push(theme.compactAlgorithm);
  }

  return {
    algorithm,
    token: tokens,
  };
});
</script>

<template>
  <ConfigProvider :locale="antdLocale" :theme="tokenTheme">
    <App>
      <RouterView />
    </App>
    <!-- Vue Query Devtools（仅开发环境） -->
    <TanstackQueryDevtools v-if="isDev" />
  </ConfigProvider>
</template>

<style>
/* 暗黑模式 Popover 表面对齐冷海蓝 #161F30 */
html.dark .ant-popover .ant-popover-inner {
  background-color: #161f30 !important;
  border: 1px solid #263349 !important;
}
html.dark .ant-popover .ant-popover-arrow::before {
  background-color: #161f30 !important;
}
html.dark .ant-popover .ant-popover-title {
  border-bottom-color: #1e2a3f !important;
}

/* 暗黑模式 Notification / Message：静态调用脱离 ConfigProvider 时默认文字为黑，
   此处统一冷海蓝表面 + 细边框 + 高对比浅色文字 */
html.dark .ant-notification .ant-notification-notice {
  background-color: #161f30 !important;
  border: 1px solid #263349 !important;
  box-shadow: 0 12px 32px rgba(0, 0, 0, 0.5) !important;
}
html.dark .ant-notification .ant-notification-notice-message {
  color: #f8fafc !important;
}
html.dark .ant-notification .ant-notification-notice-description {
  color: #cbd5e1 !important;
}
html.dark .ant-notification .ant-notification-notice-close {
  color: #94a3b8 !important;
}
html.dark .ant-notification .ant-notification-notice-close:hover {
  color: #f8fafc !important;
  background-color: rgba(148, 163, 184, 0.14) !important;
}
html.dark .ant-message .ant-message-notice-content {
  background-color: #161f30 !important;
  border: 1px solid #263349 !important;
  color: #f8fafc !important;
  box-shadow: 0 12px 32px rgba(0, 0, 0, 0.5) !important;
}

@media (prefers-reduced-motion: reduce) {
  *,
  *::before,
  *::after {
    animation-duration: 0.01ms !important;
    animation-iteration-count: 1 !important;
    transition-duration: 0.01ms !important;
    scroll-behavior: auto !important;
  }
}
</style>
