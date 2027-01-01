package server

import (
	"context"
	"reflect"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
)

func TestNewAsynqServer_NilConfig(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	assert.Nil(t, NewAsynqServer(bctx, nil))
}

func TestNewGrpcMiddlewareAndServer(t *testing.T) {
	cfg := &conf.Bootstrap{
		Server: &conf.Server{
			Grpc: &conf.Server_GRPC{Addr: "127.0.0.1:0"},
		},
	}
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, cfg, log.DefaultLogger)
	mws := NewGrpcMiddleware(bctx)
	assert.NotEmpty(t, mws)

	fn := reflect.ValueOf(NewGrpcServer)
	ft := fn.Type()
	args := make([]reflect.Value, ft.NumIn())
	args[0] = reflect.ValueOf(bctx)
	args[1] = reflect.ValueOf(mws)
	for i := 2; i < ft.NumIn(); i++ {
		if ft.In(i).Kind() == reflect.Ptr {
			args[i] = reflect.New(ft.In(i).Elem())
		} else {
			args[i] = reflect.Zero(ft.In(i))
		}
	}
	out := fn.Call(args)
	require.Len(t, out, 2)
	assert.True(t, out[1].IsNil())
	assert.False(t, out[0].IsNil())
}
