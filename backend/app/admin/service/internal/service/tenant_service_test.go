package service

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	"go-wind-erp/pkg/middleware/auth"
)

type stubTenantClient struct {
	identityV1.TenantServiceClient
	created *identityV1.CreateTenantRequest
	updated *identityV1.UpdateTenantRequest
	deleted *identityV1.DeleteTenantRequest
}

func (s *stubTenantClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*identityV1.ListTenantResponse, error) {
	return &identityV1.ListTenantResponse{}, nil
}
func (s *stubTenantClient) Count(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*identityV1.CountTenantResponse, error) {
	return &identityV1.CountTenantResponse{Count: 3}, nil
}
func (s *stubTenantClient) Get(_ context.Context, _ *identityV1.GetTenantRequest, _ ...grpc.CallOption) (*identityV1.Tenant, error) {
	return &identityV1.Tenant{}, nil
}
func (s *stubTenantClient) Create(_ context.Context, req *identityV1.CreateTenantRequest, _ ...grpc.CallOption) (*identityV1.Tenant, error) {
	s.created = req
	return req.GetData(), nil
}
func (s *stubTenantClient) Update(_ context.Context, req *identityV1.UpdateTenantRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	s.updated = req
	return &emptypb.Empty{}, nil
}
func (s *stubTenantClient) Delete(_ context.Context, req *identityV1.DeleteTenantRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	s.deleted = req
	return &emptypb.Empty{}, nil
}
func (s *stubTenantClient) TenantExists(_ context.Context, _ *identityV1.TenantExistsRequest, _ ...grpc.CallOption) (*identityV1.TenantExistsResponse, error) {
	return &identityV1.TenantExistsResponse{Exist: true}, nil
}
func (s *stubTenantClient) CreateTenantWithAdminUser(_ context.Context, _ *identityV1.CreateTenantWithAdminUserRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func TestTenantService_PlatformAdminGuardsAndCRUD(t *testing.T) {
	tc := &stubTenantClient{}
	svc := &TenantService{
		log:                 log.NewHelper(log.DefaultLogger),
		tenantServiceClient: tc,
	}

	platformCtx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 1, TenantId: trans.Ptr(int64(0)), IsPlatformAdmin: trans.Ptr(true)})
	tenantCtx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 2, TenantId: trans.Ptr(int64(9))})

	_, err := svc.List(platformCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	cnt, err := svc.Count(platformCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, int64(3), cnt.GetCount())
	_, err = svc.Get(platformCtx, &identityV1.GetTenantRequest{})
	require.NoError(t, err)
	ex, err := svc.TenantExists(platformCtx, &identityV1.TenantExistsRequest{})
	require.NoError(t, err)
	assert.True(t, ex.GetExist())

	// Nil rejected
	_, err = svc.Create(platformCtx, nil)
	assert.Error(t, err)
	_, err = svc.Update(platformCtx, nil)
	assert.Error(t, err)
	_, err = svc.SelfRegisterTenant(context.Background(), nil)
	assert.Error(t, err)

	// Tenant operator forbidden
	_, err = svc.Create(tenantCtx, &identityV1.CreateTenantRequest{Data: &identityV1.Tenant{}})
	assert.Error(t, err)
	_, err = svc.Update(tenantCtx, &identityV1.UpdateTenantRequest{Id: 1, Data: &identityV1.Tenant{}})
	assert.Error(t, err)
	_, err = svc.Delete(tenantCtx, &identityV1.DeleteTenantRequest{})
	assert.Error(t, err)
	_, err = svc.CreateTenantWithAdminUser(tenantCtx, &identityV1.CreateTenantWithAdminUserRequest{Tenant: &identityV1.Tenant{}, User: &identityV1.User{}})
	assert.Error(t, err)

	// Platform admin allowed
	_, err = svc.Create(platformCtx, &identityV1.CreateTenantRequest{Data: &identityV1.Tenant{Name: trans.Ptr("Acme")}})
	require.NoError(t, err)
	assert.Equal(t, int64(1), tc.created.Data.GetCreatedBy())

	_, err = svc.Update(platformCtx, &identityV1.UpdateTenantRequest{
		Id:         7,
		Data:       &identityV1.Tenant{Name: trans.Ptr("Acme2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)
	assert.Equal(t, int64(7), tc.updated.Data.GetId())
	assert.Contains(t, tc.updated.UpdateMask.Paths, "updated_by")

	_, err = svc.Delete(platformCtx, &identityV1.DeleteTenantRequest{QueryBy: &identityV1.DeleteTenantRequest_Id{Id: 7}})
	require.NoError(t, err)
	assert.Equal(t, int64(7), tc.deleted.GetId())

	_, err = svc.CreateTenantWithAdminUser(platformCtx, &identityV1.CreateTenantWithAdminUserRequest{Tenant: &identityV1.Tenant{}, User: &identityV1.User{}})
	require.NoError(t, err)
}
