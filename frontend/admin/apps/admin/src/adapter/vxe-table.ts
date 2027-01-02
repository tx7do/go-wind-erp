import type { VxeGridProps } from '@vben/plugins/vxe-table';
import type { SearchFieldDef } from '#/components/DynamicSearchBar.vue';

import { computed, defineComponent, h, ref, unref } from 'vue';

import {
  setupVbenVxeTable,
  useVbenVxeGrid as rawUseVbenVxeGrid,
} from '@vben/plugins/vxe-table';

import { Button, Image } from 'ant-design-vue';

import DynamicSearchBar from '#/components/DynamicSearchBar.vue';
import { getCommonDateRangePresets } from '#/utils/date-presets';

import { useVbenForm } from './form';

setupVbenVxeTable({
  configVxeTable: (vxeUI) => {
    vxeUI.setConfig({
      grid: {
        align: 'center',
        border: false,
        columnConfig: {
          resizable: true,
        },
        minHeight: 180,
        formConfig: {
          // 全局禁用vxe-table的表单配置，使用formOptions
          enabled: false,
        },
        proxyConfig: {
          autoLoad: true,
          response: {
            result: 'items',
            total: 'total',
            list: 'items',
          },
          showActiveMsg: true,
          showResponseMsg: false,
        },
        round: true,
        showOverflow: true,
        size: 'small',
      },
    });

    // 表格工具栏内建全屏钮（zoom 工具）图标：vxe 字体字形与三端统一的 lucide
    // 四角括号对（顶栏 VbenFullScreen 的 Maximize/Minimize）不同族，setIcon 指向
    // style.css 里的 mask 自绘类；退出全屏=括角内收（Minimize）
    vxeUI.setIcon({
      TOOLBAR_TOOLS_FULLSCREEN: 'vben-icon-toolbar-fullscreen',
      TOOLBAR_TOOLS_MINIMIZE: 'vben-icon-toolbar-fullscreen-exit',
    });

    // 表格配置项可以用 cellRender: { name: 'CellImage' },
    if (!vxeUI.renderer.get('CellImage')) {
      vxeUI.renderer.add('CellImage', {
        renderTableDefault(_renderOpts, params) {
          const { column, row } = params;
          return h(Image, { src: row[column.field] });
        },
      });
    }

    // 表格配置项可以用 cellRender: { name: 'CellLink' },
    if (!vxeUI.renderer.get('CellLink')) {
      vxeUI.renderer.add('CellLink', {
        renderTableDefault(renderOpts) {
          const { props } = renderOpts;
          return h(
            Button,
            { size: 'small', type: 'link' },
            { default: () => props?.text },
          );
        },
      });
    }
  },
  useVbenForm,
});

const SUPPORTED_COMPONENTS = new Set([
  'Input',
  'InputNumber',
  'InputSearch',
  'RangePicker',
  'Select',
]);

function canConvertSchema(schema: any[] | undefined): boolean {
  if (!Array.isArray(schema) || schema.length === 0) return false;
  return schema.every(
    (item) =>
      item &&
      typeof item.fieldName === 'string' &&
      SUPPORTED_COMPONENTS.has(item.component),
  );
}

function buildSearchFields(schema: any[]): SearchFieldDef[] {
  return schema.map((item, idx) => {
    const rawProps =
      typeof item.componentProps === 'function'
        ? item.componentProps({}, {})
        : (item.componentProps ?? {});
    const label =
      typeof item.label === 'string' ? item.label : item.fieldName;
    const base: SearchFieldDef = {
      key: item.fieldName,
      label,
      type: 'text',
      placeholder:
        typeof rawProps?.placeholder === 'string'
          ? rawProps.placeholder
          : undefined,
      defaultVisible: idx < 4,
    };

    if (item.component === 'Select') {
      base.type = 'select';
      const opts = unref(rawProps?.options);
      base.options = Array.isArray(opts) ? opts : [];
    } else if (item.component === 'RangePicker') {
      base.type = 'dateRange';
      base.presets = getCommonDateRangePresets();
    }
    return base;
  });
}

type ExtendedGridOptions = Parameters<typeof rawUseVbenVxeGrid>[0] & {
  /** 设为 false 可退回原版 VbenForm 固定搜索栏 */
  dynamicSearch?: boolean;
};

/**
 * 统一增强版 useVbenVxeGrid：
 * - 常规 formOptions（Input / Select / RangePicker / InputNumber）自动升级为 DynamicSearchBar（可增减 + 记忆偏好）
 * - 传入自定义 #form 插槽（如 ErpListGrid / DynamicListGrid）或含 ApiSelect 等复杂控件时自动回退
 * - 传入 dynamicSearch: false 可显式保留原版固定搜索栏
 */
function useVbenVxeGrid(options: ExtendedGridOptions) {
  const schema = (options as any)?.formOptions?.schema as any[] | undefined;
  const shouldUpgrade =
    options?.dynamicSearch !== false && canConvertSchema(schema);

  if (!shouldUpgrade || !schema) {
    return rawUseVbenVxeGrid(options);
  }

  const dynamicValues = ref<Record<string, any>>({});
  const tableLoading = ref(false);
  const fields = computed(() => buildSearchFields(schema));
  const storageKey = `dyn-grid:${schema.map((s) => s.fieldName).join(',')}`;

  // 透传并合并 DynamicSearchBar 的筛选值进 proxyConfig.ajax.query
  const gridOptions = options.gridOptions as VxeGridProps | undefined;
  const origQuery = gridOptions?.proxyConfig?.ajax?.query;
  const patchedOptions: ExtendedGridOptions = origQuery
    ? {
        ...options,
        gridOptions: {
          ...gridOptions,
          proxyConfig: {
            ...gridOptions.proxyConfig,
            ajax: {
              ...gridOptions.proxyConfig?.ajax,
              query: async (params: any, formValues: any) => {
                tableLoading.value = true;
                try {
                  return await origQuery(params, {
                    ...(formValues ?? {}),
                    ...dynamicValues.value,
                  });
                } finally {
                  tableLoading.value = false;
                }
              },
            },
          },
        },
      }
    : options;

  const [RawGrid, gridApi] = rawUseVbenVxeGrid(patchedOptions);

  const Grid = defineComponent({
    name: 'DynamicVbenVxeGrid',
    inheritAttrs: false,
    setup(_, { attrs, slots }) {
      const handleSearch = (vals: Record<string, any>) => {
        dynamicValues.value = { ...vals };
        gridApi.query();
      };
      const handleReset = () => {
        dynamicValues.value = {};
        gridApi.query();
      };
      return () =>
        h(
          RawGrid as any,
          attrs,
          slots.form
            ? slots
            : {
                ...slots,
                form: () =>
                  h(DynamicSearchBar, {
                    embedded: true,
                    fields: fields.value,
                    loading: tableLoading.value,
                    storageKey,
                    onSearch: handleSearch,
                    onReset: handleReset,
                  }),
              },
        );
    },
  }) as typeof RawGrid;

  return [Grid, gridApi] as const;
}

export { useVbenVxeGrid };

export type * from '@vben/plugins/vxe-table';
