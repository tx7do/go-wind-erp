<script lang="ts" setup>
import { computed } from 'vue';

import { Page } from '@vben/common-ui';
import { $t } from '@vben/locales';

import { List, Switch } from 'ant-design-vue';

const ListItem = List.Item;
const ListItemMeta = List.Item.Meta;

const msgNotifyList = computed(() => [
  {
    key: '1',
    title: $t('page.user.profile.notify.accountPasswordTitle'),
    description: $t('page.user.profile.notify.accountPasswordDesc'),
  },
  {
    key: '2',
    title: $t('page.user.profile.notify.systemMsgTitle'),
    description: $t('page.user.profile.notify.systemMsgDesc'),
  },
  {
    key: '3',
    title: $t('page.user.profile.notify.todoTaskTitle'),
    description: $t('page.user.profile.notify.todoTaskDesc'),
  },
]);
</script>

<template>
  <Page :title="$t('page.user.profile.tab.notification')">
    <List>
      <template v-for="item in msgNotifyList" :key="item.key">
        <ListItem>
          <ListItemMeta>
            <template #title>
              {{ item.title }}
              <Switch
                class="extra"
                :checked-children="$t('ui.switch.on')"
                :un-checked-children="$t('ui.switch.off')"
                default-checked
              />
            </template>
            <template #description>
              <div>{{ item.description }}</div>
            </template>
          </ListItemMeta>
        </ListItem>
      </template>
    </List>
  </Page>
</template>

<style lang="less" scoped>
.extra {
  float: right;
  margin-top: 10px;
  margin-right: 30px;
}
</style>
