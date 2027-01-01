<script lang="ts" setup>
import { Page } from '@vben/common-ui';
import { $t } from '@vben/locales';

import AccountBindPage from './account-bind-page.vue';
import BaseSettingPage from './base-setting-page.vue';
import EditPasswordPage from './edit-password-page.vue';
import MsgNotifyPage from './msg-notify-page.vue';
import SecureSettingPage from './secure-setting-page.vue';

const settingList = [
  {
    key: '1',
    name: $t('page.user.profile.tab.basicSettings'),
    component: BaseSettingPage,
  },
  {
    key: '2',
    name: $t('page.user.profile.tab.editPassword'),
    component: EditPasswordPage,
  },
  {
    key: '3',
    name: $t('page.user.profile.tab.securitySettings'),
    component: SecureSettingPage,
  },
  {
    key: '4',
    name: $t('page.user.profile.tab.accountBind'),
    component: AccountBindPage,
  },
  {
    key: '5',
    name: $t('page.user.profile.tab.notification'),
    component: MsgNotifyPage,
  },
];
</script>

<template>
  <Page auto-content-height>
    <div class="bg-card border-border rounded-xl border p-4 sm:p-5">
      <a-tabs
        tab-position="left"
        :tab-bar-style="{ width: '200px' }"
        class="profile-tabs"
      >
        <a-tab-pane v-for="item in settingList" :key="item.key" :tab="item.name">
          <div class="pl-4 sm:pl-6">
            <component :is="item.component" />
          </div>
        </a-tab-pane>
      </a-tabs>
    </div>
  </Page>
</template>

<style scoped>
.profile-tabs :deep(.ant-tabs-content-holder) {
  border-inline-start: 1px solid hsl(var(--border));
}
.profile-tabs :deep(.ant-tabs-tabpane) {
  padding: 0;
}
</style>
