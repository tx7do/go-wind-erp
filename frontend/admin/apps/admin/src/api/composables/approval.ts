import type {
  approvalservicev1_ApprovalRequest,
  approvalservicev1_ApprovalRequest_Status,
  approvalservicev1_DeleteApprovalRequestRequest,
  approvalservicev1_GetApprovalRequestRequest,
  approvalservicev1_ListApprovalRequestResponse,
} from '#/api/generated/admin/service/v1';

import { computed } from 'vue';

import { i18n } from '@vben/locales';

import {
  useMutation,
  type UseMutationOptions,
  useQuery,
  type UseQueryOptions,
} from '@tanstack/vue-query';

import { apiClient } from '#/api/client';
import { queryClient } from '#/plugins/vue-query';
import { type PaginationQuery } from '#/transport/rest';

const t = i18n.global.t;

// ==============================
// 审批请求管理
// ==============================

export function useListApprovalRequests(
  query: PaginationQuery,
  options?: UseQueryOptions<
    approvalservicev1_ListApprovalRequestResponse,
    Error
  >,
) {
  return useQuery({
    queryKey: ['listApprovalRequests', query],
    queryFn: () => apiClient.approvalRequestService.List(query.toRawParams()),
    ...options,
  });
}

export async function fetchListApprovalRequests(params: PaginationQuery) {
  return queryClient.fetchQuery({
    queryKey: ['listApprovalRequests', params],
    queryFn: () => apiClient.approvalRequestService.List(params.toRawParams()),
    staleTime: 0,
    retry: 0,
  });
}

export function useGetApprovalRequest(
  req: approvalservicev1_GetApprovalRequestRequest,
  options?: UseQueryOptions<approvalservicev1_ApprovalRequest, Error>,
) {
  return useQuery({
    queryKey: ['getApprovalRequest', req],
    queryFn: () => apiClient.approvalRequestService.Get(req),
    ...options,
  });
}

export function useCreateApprovalRequest(
  options?: UseMutationOptions<object, Error, Record<string, any>>,
) {
  return useMutation({
    mutationFn: (values) =>
      apiClient.approvalRequestService.Create({
        data: { ...values } as approvalservicev1_ApprovalRequest,
      }),
    ...options,
  });
}

export function useDeleteApprovalRequest(
  options?: UseMutationOptions<
    object,
    Error,
    approvalservicev1_DeleteApprovalRequestRequest
  >,
) {
  return useMutation({
    mutationFn: (req) => apiClient.approvalRequestService.Delete(req),
    ...options,
  });
}

// ==============================
// 审批动作
// ==============================

export function useApproveApprovalRequest(
  options?: UseMutationOptions<
    object,
    Error,
    { id: number; comment?: string }
  >,
) {
  return useMutation({
    mutationFn: ({ id, comment }: { id: number; comment?: string }) =>
      apiClient.approvalRequestService.Approve({ id, comment }),
    ...options,
  });
}

export function useRejectApprovalRequest(
  options?: UseMutationOptions<
    object,
    Error,
    { id: number; comment?: string }
  >,
) {
  return useMutation({
    mutationFn: ({ id, comment }: { id: number; comment?: string }) =>
      apiClient.approvalRequestService.Reject({ id, comment }),
    ...options,
  });
}

export function useCancelApprovalRequest(
  options?: UseMutationOptions<object, Error, { id: number }>,
) {
  return useMutation({
    mutationFn: ({ id }: { id: number }) =>
      apiClient.approvalRequestService.Cancel({ id }),
    ...options,
  });
}

// ==============================
// 审批状态枚举与工具函数
// ==============================

export const approvalStatusList = computed(() => [
  { value: 'PENDING', label: t('enum.approval.status.Pending') },
  { value: 'APPROVED', label: t('enum.approval.status.Approved') },
  { value: 'REJECTED', label: t('enum.approval.status.Rejected') },
  { value: 'CANCELLED', label: t('enum.approval.status.Cancelled') },
]);

export function approvalStatusToName(
  status: approvalservicev1_ApprovalRequest_Status,
) {
  const values = approvalStatusList.value;
  const matchedItem = values.find((item) => item.value === status);
  return matchedItem ? matchedItem.label : '';
}

export function approvalStatusToColor(
  status: approvalservicev1_ApprovalRequest_Status,
) {
  switch (status) {
    case 'PENDING': {
      return 'orange';
    }
    case 'APPROVED': {
      return 'green';
    }
    case 'REJECTED': {
      return 'red';
    }
    case 'CANCELLED': {
      return 'gray';
    }
    default: {
      return 'gray';
    }
  }
}

// ==============================
// 审批业务类型枚举与工具函数
// ==============================

export const approvalBizTypeList = computed(() => [
  { value: 'PURCHASE_ORDER', label: t('enum.approval.bizType.PURCHASE_ORDER') },
  { value: 'SALES_ORDER', label: t('enum.approval.bizType.SALES_ORDER') },
  { value: 'PAYMENT', label: t('enum.approval.bizType.PAYMENT') },
  { value: 'RECEIPT', label: t('enum.approval.bizType.RECEIPT') },
  { value: 'REPLENISHMENT', label: t('enum.approval.bizType.REPLENISHMENT') },
  { value: 'EXPENSE_CLAIM', label: t('enum.approval.bizType.EXPENSE_CLAIM') },
  { value: 'STOCK_COUNT', label: t('enum.approval.bizType.STOCK_COUNT') },
  { value: 'STOCK_TRANSFER', label: t('enum.approval.bizType.STOCK_TRANSFER') },
]);

export function approvalBizTypeToName(bizType?: string): string {
  if (!bizType) return '—';
  const matched = approvalBizTypeList.value.find(
    (item) => item.value === bizType,
  );
  return matched ? matched.label : bizType;
}

export function approvalBizTypeToColor(bizType?: string): string {
  switch (bizType) {
    case 'EXPENSE_CLAIM': {
      return 'magenta';
    }
    case 'PAYMENT': {
      return 'volcano';
    }
    case 'PURCHASE_ORDER': {
      return 'blue';
    }
    case 'RECEIPT': {
      return 'green';
    }
    case 'REPLENISHMENT': {
      return 'gold';
    }
    case 'SALES_ORDER': {
      return 'cyan';
    }
    case 'STOCK_COUNT': {
      return 'purple';
    }
    case 'STOCK_TRANSFER': {
      return 'geekblue';
    }
    default: {
      return 'default';
    }
  }
}
