<script lang="ts" setup>
import type { VNode } from 'vue';
import { computed } from 'vue';
import { LucideChevronDown } from '@vben/icons';
import { Modal, Tooltip } from 'ant-design-vue';
import { $t } from '#/locales';

/**
 * 列表操作列统一组件（设计语言 §4「列表操作列」定式的代码化）：
 * 行内 link 弱化钮「图标+文本」，判活后 >3 个只留前 3 个，其余收进「更多」下拉。
 * 「更多」里放不下 Popconfirm，带 confirm 的项自动降级 Modal.confirm（danger 项确认键同款 danger）。
 */
export interface TableActionConfirm {
  title: string;
  description?: string;
  okLoading?: boolean;
}

export interface TableAction {
  key: string;
  label: string;
  icon?: VNode;
  onClick: (row: any) => void;
  danger?: boolean;
  success?: boolean;
  loading?: boolean;
  disabled?: boolean;
  confirm?: TableActionConfirm;
  tooltip?: string;
  hidden?: boolean;
}

const props = withDefaults(
  defineProps<{
    row: any;
    actions: TableAction[];
    maxInline?: number;
  }>(),
  { maxInline: 3 },
);

const visible = computed(() =>
  (props.actions ?? []).filter((item) => !item.hidden),
);
const inline = computed(() => visible.value.slice(0, props.maxInline));
const overflow = computed(() => visible.value.slice(props.maxInline));

function run(item: TableAction) {
  item.onClick(props.row);
}

function confirmInMenu(item: TableAction) {
  Modal.confirm({
    title: item.confirm?.title,
    content: item.confirm?.description,
    okText: $t('ui.button.ok'),
    cancelText: $t('ui.button.cancel'),
    okType: item.danger ? 'danger' : 'primary',
    okButtonProps: item.confirm?.okLoading
      ? { loading: item.confirm.okLoading }
      : undefined,
    onOk: () => run(item),
  });
}

function menuItems() {
  return overflow.value.map((item) => ({
    key: item.key,
    icon: item.icon,
    label: item.label,
    danger: item.danger,
    disabled: item.disabled,
    onClick: () => (item.confirm ? confirmInMenu(item) : run(item)),
  }));
}
</script>

<template>
  <template v-for="item in inline" :key="item.key">
    <a-popconfirm
      v-if="item.confirm"
      :title="item.confirm.title"
      :description="item.confirm.description"
      :ok-text="$t('ui.button.ok')"
      :cancel-text="$t('ui.button.cancel')"
      :ok-button-props="
        item.confirm.okLoading ? { loading: item.confirm.okLoading } : undefined
      "
      @confirm="run(item)"
    >
      <Tooltip v-if="item.tooltip" :title="item.tooltip">
        <a-button
          type="link"
          size="small"
          :danger="item.danger"
          :loading="item.loading"
          :disabled="item.disabled"
          :class="{ 'success-link': item.success }"
          :icon="item.icon"
          @click.stop
        >
          {{ item.label }}
        </a-button>
      </Tooltip>
      <a-button
        v-else
        type="link"
        size="small"
        :danger="item.danger"
        :loading="item.loading"
        :disabled="item.disabled"
        :class="{ 'success-link': item.success }"
        :icon="item.icon"
        @click.stop
      >
        {{ item.label }}
      </a-button>
    </a-popconfirm>
    <template v-else>
      <Tooltip v-if="item.tooltip" :title="item.tooltip">
        <a-button
          type="link"
          size="small"
          :danger="item.danger"
          :loading="item.loading"
          :disabled="item.disabled"
          :class="{ 'success-link': item.success }"
          :icon="item.icon"
          @click.stop="run(item)"
        >
          {{ item.label }}
        </a-button>
      </Tooltip>
      <a-button
        v-else
        type="link"
        size="small"
        :danger="item.danger"
        :loading="item.loading"
        :disabled="item.disabled"
        :class="{ 'success-link': item.success }"
        :icon="item.icon"
        @click.stop="run(item)"
      >
        {{ item.label }}
      </a-button>
    </template>
  </template>
  <a-dropdown v-if="overflow.length > 0">
    <Tooltip :title="$t('ui.button.more')">
      <a-button
        type="link"
        size="small"
        :aria-label="$t('ui.button.more')"
        @click.prevent
      >
        <LucideChevronDown class="size-4" />
      </a-button>
    </Tooltip>
    <template #overlay>
      <a-menu :items="menuItems()" />
    </template>
  </a-dropdown>
</template>

<style scoped>
:deep(.ant-btn.success-link.success-link) {
  color: var(--gowind-success-text) !important;
}

:deep(.ant-btn.success-link.success-link:hover) {
  color: color-mix(in srgb, var(--gowind-success-text) 85%, black) !important;
}

:global(html.dark) :deep(.ant-btn.success-link.success-link:hover) {
  color: color-mix(in srgb, var(--gowind-success-text) 85%, white) !important;
}
</style>
