package data

import (
	"context"
	"errors"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/grpc"

	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
)

type fakeTenantClient struct {
	identityV1.TenantServiceClient
	resp *identityV1.ResolveTenantByDomainResponse
	err  error
}

func (f *fakeTenantClient) ResolveTenantByDomain(context.Context, *identityV1.ResolveTenantByDomainRequest, ...grpc.CallOption) (*identityV1.ResolveTenantByDomainResponse, error) {
	return f.resp, f.err
}

func TestAppDataConstructorsAndTenantResolver(t *testing.T) {
	assert.Nil(t, NewTenantResolver(nil))

	fc := &fakeTenantClient{resp: &identityV1.ResolveTenantByDomainResponse{TenantId: 9}}
	tr := NewTenantResolver(fc)
	require.NotNil(t, tr)
	tid, err := tr.ResolveTenantIDByDomain(context.Background(), "acme.local")
	require.NoError(t, err)
	assert.Equal(t, int64(9), tid)

	fc.resp = nil
	tid, err = tr.ResolveTenantIDByDomain(context.Background(), "empty.local")
	require.NoError(t, err)
	assert.Equal(t, int64(0), tid)

	fc.err = errors.New("rpc down")
	_, err = tr.ResolveTenantIDByDomain(context.Background(), "err.local")
	assert.Error(t, err)

	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	bctxNil := bootstrap.NewContextWithParam(context.Background(), nil, nil, log.DefaultLogger)
	assert.NotZero(t, NewClientType())
	rdb, cleanup, err := NewRedisClient(bctxNil)
	assert.NoError(t, err)
	assert.Nil(t, rdb)
	cleanup()
	assert.Nil(t, NewDiscovery(bctxNil))
	assert.NotNil(t, NewAuthorizer())
	assert.NotNil(t, NewAuthenticationServiceClient(bctx, nil))
	assert.NotNil(t, NewUserCredentialServiceClient(bctx, nil))
	assert.NotNil(t, NewUserServiceClient(bctx, nil))
	assert.NotNil(t, NewTenantServiceClient(bctx, nil))
	assert.NotNil(t, NewRoleServiceClient(bctx, nil))
	assert.NotNil(t, NewOrgUnitServiceClient(bctx, nil))
	assert.NotNil(t, NewPositionServiceClient(bctx, nil))
	assert.NotNil(t, NewFileServiceClient(bctx, nil))
	assert.NotNil(t, NewWarehouseServiceClient(bctx, nil))
	assert.NotNil(t, NewStockQuantServiceClient(bctx, nil))
	assert.NotNil(t, NewStockLotServiceClient(bctx, nil))
	assert.NotNil(t, NewStockPickingServiceClient(bctx, nil))
	assert.NotNil(t, NewApprovalRequestServiceClient(bctx, nil))
	assert.NotNil(t, NewDictEntryServiceClient(bctx, nil))
	assert.NotNil(t, NewPurchaseOrderServiceClient(bctx, nil))
	assert.NotNil(t, NewSalesOrderServiceClient(bctx, nil))
	assert.NotNil(t, NewPayableServiceClient(bctx, nil))
	assert.NotNil(t, NewFinanceReportServiceClient(bctx, nil))
	assert.NotNil(t, NewPaymentServiceClient(bctx, nil))
}
