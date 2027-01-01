package server

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
)

func TestNewGrpcMiddlewareAndServer(t *testing.T) {
	nilCtx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	mws := NewGrpcMiddleware(nilCtx)
	assert.NotEmpty(t, mws)

	srv, err := NewGrpcServer(nilCtx, mws)
	require.NoError(t, err)
	assert.Nil(t, srv)

	cfg := &conf.Bootstrap{
		Server: &conf.Server{
			Grpc: &conf.Server_GRPC{Addr: "127.0.0.1:0"},
		},
	}
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, cfg, log.DefaultLogger)
	srv2, err := NewGrpcServer(bctx, mws)
	require.NoError(t, err)
	assert.NotNil(t, srv2)
}
