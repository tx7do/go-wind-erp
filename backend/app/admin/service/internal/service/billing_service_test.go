package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"

	billingV1 "go-wind-erp/api/gen/go/billing/service/v1"
)

type stubBillingClient struct{ billingV1.BillingServiceClient }

func (s *stubBillingClient) GetMySubscription(_ context.Context, _ *emptypb.Empty, _ ...grpc.CallOption) (*billingV1.SubscriptionUsage, error) {
	return &billingV1.SubscriptionUsage{}, nil
}
func (s *stubBillingClient) ListPlans(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*billingV1.ListPlanResponse, error) {
	return &billingV1.ListPlanResponse{}, nil
}
func (s *stubBillingClient) ChangePlan(_ context.Context, _ *billingV1.ChangePlanRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubBillingClient) Renew(_ context.Context, _ *emptypb.Empty, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type stubPlanAdminClient struct{ billingV1.PlanAdminServiceClient }

func (s *stubPlanAdminClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*billingV1.ListPlanResponse, error) {
	return &billingV1.ListPlanResponse{}, nil
}
func (s *stubPlanAdminClient) Count(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*billingV1.CountPlanResponse, error) {
	return &billingV1.CountPlanResponse{}, nil
}
func (s *stubPlanAdminClient) Get(_ context.Context, _ *billingV1.GetPlanRequest, _ ...grpc.CallOption) (*billingV1.Plan, error) {
	return &billingV1.Plan{}, nil
}
func (s *stubPlanAdminClient) Create(_ context.Context, _ *billingV1.CreatePlanRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubPlanAdminClient) Update(_ context.Context, _ *billingV1.UpdatePlanRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubPlanAdminClient) Delete(_ context.Context, _ *billingV1.DeletePlanRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func TestBillingAndPlanAdminServices(t *testing.T) {
	ctx := context.Background()

	bs := &BillingService{billingServiceClient: &stubBillingClient{}}
	_, err := bs.GetMySubscription(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	_, err = bs.ListPlans(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = bs.ChangePlan(ctx, &billingV1.ChangePlanRequest{})
	require.NoError(t, err)
	_, err = bs.Renew(ctx, &emptypb.Empty{})
	require.NoError(t, err)

	ps := &PlanAdminService{planAdminServiceClient: &stubPlanAdminClient{}}
	_, err = ps.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = ps.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = ps.Get(ctx, &billingV1.GetPlanRequest{})
	require.NoError(t, err)
	_, err = ps.Create(ctx, &billingV1.CreatePlanRequest{})
	require.NoError(t, err)
	_, err = ps.Update(ctx, &billingV1.UpdatePlanRequest{})
	require.NoError(t, err)
	_, err = ps.Delete(ctx, &billingV1.DeletePlanRequest{})
	require.NoError(t, err)
}
