import { createApp, watchEffect } from 'vue';

import { registerAccessDirective } from '@vben/access';
import { preferences } from '@vben/preferences';
import { initStores, useAccessStore } from '@vben/stores';
import '@vben/styles';
import '@vben/styles/antd';

import { useTitle } from '@vueuse/core';

import { $t, setupI18n } from '#/locales';
import { setupVueQuery } from '#/plugins/vue-query';
import { RequestClient } from '#/transport/rest';

import { initComponentAdapter } from './adapter/component';
import App from './app.vue';
import { registerGlobComp } from './registerGlobComp';
import { router } from './router';
import { setupTokenSerializer } from './stores/token-serializer';
import { useAuthStore } from './stores';

async function bootstrap(namespace: string) {
  // 初始化组件适配器
  await initComponentAdapter();

  const app = createApp(App);

  // 注册全局组件
  registerGlobComp(app);

  // 初始化 Vue Query
  setupVueQuery(app);

  // 国际化 i18n 配置
  await setupI18n(app);

  // 配置 pinia-store
  await initStores(app, { namespace });

  // AUD9-M5: 注入 token 持久化加解密序列化器。
  // 必须在 useAccessStore() 首次实例化（下方）之前，否则首次 hydration 用明文默认序列化器。
  setupTokenSerializer();

  // 注入 RequestClient 回调（业务层 → 基础设施层）
  // 必须在 initStores 之后，因为 getToken 依赖 accessStore
  const accessStore = useAccessStore();
  const authStore = useAuthStore();
  RequestClient.init(import.meta.env.VITE_GLOB_API_URL, {
    getToken: () => accessStore.accessToken,
    refreshToken: () => authStore.refreshToken(),
    onReAuthenticate: () => authStore.reauthenticate(),
    onError: (msg) => console.error('[RequestClient]', msg),
    getErrorMsg,
  });

  // 安装权限指令
  registerAccessDirective(app);

  // 配置路由及路由守卫
  app.use(router);

  // 动态更新标题
  watchEffect(() => {
    if (preferences.app.dynamicTitle) {
      const routeTitle = router.currentRoute.value.meta?.title;
      const pageTitle =
        (routeTitle ? `${$t(routeTitle)} - ` : '') + preferences.app.name;
      useTitle(pageTitle);
    }
  });

  app.mount('#app');
}

/**
 * issue #31：业务拒绝详情回显。后端把业务细节（typeCode is required /
 * tenant already exists）写在 message 里，通用 reason 的 i18n 文案（请求参数
 * 错误/请求冲突）不携带这些语义，用户看不到"错在哪、怎么办"。规则：
 * - 仅 4xx：5xx 的 message 可能携带底层错误串（DB/内部异常文本），不外泄；
 * - 凭据/验证码/令牌族豁免：i18n 文案已是完整语义，拼接英文 message 只会
 *   双语重复；
 * - detail 与主文案相同则不重复拼接。
 */
const DETAIL_SUPPRESSED_REASONS = new Set([
  'INVALID_PASSWORD',
  'USER_NOT_FOUND',
  'INVALID_TENANT',
  'USER_FREEZE',
  'CAPTCHA_INVALID',
  'CAPTCHA_REQUIRED',
  'INVALID_GRANT_TYPE',
  'UNAUTHORIZED',
  'INVALID_TOKEN',
  'TOKEN_EXPIRED',
  'TOKEN_NOT_EXIST',
  'INCORRECT_ACCESS_TOKEN',
  'INCORRECT_REFRESH_TOKEN',
  'ACCESS_TOKEN_NOT_FOUND',
  'REFRESH_TOKEN_NOT_FOUND',
  'SESSION_EXPIRED',
  'MFA_REQUIRED',
  'MFA_INVALID_CODE',
  'MFA_CHALLENGE_EXPIRED',
]);

function businessDetail(resData: any, reason: string | undefined): string {
  const code = typeof resData?.code === 'number' ? resData.code : 0;
  if (code < 400 || code >= 500) return '';
  if (reason && DETAIL_SUPPRESSED_REASONS.has(reason)) return '';
  return typeof resData?.message === 'string' ? resData.message.trim() : '';
}

function withBusinessDetail(
  base: string,
  resData: any,
  reason: string | undefined,
): string {
  const detail = businessDetail(resData, reason);
  if (!detail || detail === base) return base;
  return `${base}: ${detail}`;
}

function getErrorMsg(error: unknown): string {
  const i18nPrefix = 'ui.request.';

  const errStr = String(error ?? '');
  if (errStr.includes('Network Error')) {
    return $t(i18nPrefix + 'error.networkError');
  }

  if (
    error &&
    typeof error === 'object' &&
    'message' in error &&
    String(error.message).includes('timeout')
  ) {
    return $t(i18nPrefix + 'error.timeout');
  }

  const resData =
    error &&
    typeof error === 'object' &&
    'response' in error &&
    error.response &&
    typeof error.response === 'object' &&
    'data' in error.response
      ? (error.response.data as any)
      : undefined;

  if (resData?.reason) {
    const key = i18nPrefix + `reason.${resData.reason}`;
    const text = $t(key);
    // vue-i18n 缺键时原样返回 key，据此判断是否命中翻译表
    if (text !== key) {
      return withBusinessDetail(text, resData, resData.reason);
    }
    const detail = businessDetail(resData, resData.reason);
    if (detail) return detail;
  }

  if (typeof resData?.message === 'string' && resData.message.trim()) {
    const code = typeof resData?.code === 'number' ? resData.code : 0;
    if (code >= 400 && code < 500) {
      return resData.message.trim();
    }
  }

  return $t(i18nPrefix + 'error.unknownError');
}

export { bootstrap };
