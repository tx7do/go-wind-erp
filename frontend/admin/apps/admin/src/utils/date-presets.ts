import type { Dayjs } from 'dayjs';

import dayjs from 'dayjs';

import { $t } from '#/locales';

export interface DateRangePreset {
  label: string;
  value: [Dayjs, Dayjs];
}

export function getCommonDateRangePresets(): DateRangePreset[] {
  return [
    {
      label: $t('ui.dateRange.today'),
      value: [dayjs().startOf('day'), dayjs().endOf('day')],
    },
    {
      label: $t('ui.dateRange.yesterday'),
      value: [
        dayjs().subtract(1, 'day').startOf('day'),
        dayjs().subtract(1, 'day').endOf('day'),
      ],
    },
    {
      label: $t('ui.dateRange.thisWeek'),
      value: [dayjs().startOf('week'), dayjs().endOf('week')],
    },
    {
      label: $t('ui.dateRange.thisMonth'),
      value: [dayjs().startOf('month'), dayjs().endOf('month')],
    },
    {
      label: $t('ui.dateRange.lastMonth'),
      value: [
        dayjs().subtract(1, 'month').startOf('month'),
        dayjs().subtract(1, 'month').endOf('month'),
      ],
    },
  ];
}
