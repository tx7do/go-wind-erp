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

func TestNewRestMiddlewareAndServer(t *testing.T) {
	cfg := &conf.Bootstrap{
		Server: &conf.Server{
			Rest: &conf.Server_REST{Addr: "127.0.0.1:0"},
		},
	}
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, cfg, log.DefaultLogger)

	mwFn := reflect.ValueOf(NewRestMiddleware)
	mwType := mwFn.Type()
	mwArgs := make([]reflect.Value, mwType.NumIn())
	mwArgs[0] = reflect.ValueOf(bctx)
	for i := 1; i < mwType.NumIn(); i++ {
		mwArgs[i] = reflect.Zero(mwType.In(i))
	}
	mws := mwFn.Call(mwArgs)[0].Interface()
	assert.NotEmpty(t, mws)

	fn := reflect.ValueOf(NewRestServer)
	ft := fn.Type()
	args := make([]reflect.Value, ft.NumIn())
	args[0] = reflect.ValueOf(bctx)
	args[1] = reflect.ValueOf(mws)
	for i := 2; i < ft.NumIn(); i++ {
		args[i] = reflect.Zero(ft.In(i))
	}
	out := fn.Call(args)
	require.GreaterOrEqual(t, len(out), 1)
	assert.False(t, out[0].IsNil())

	// nil rest config returns nil server
	nilCfgCtx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	args[0] = reflect.ValueOf(nilCfgCtx)
	assert.True(t, fn.Call(args)[0].IsNil())
}
