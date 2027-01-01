package client

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
)

func TestNewDiscovery(t *testing.T) {
	nilCtx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, nil, log.DefaultLogger)
	assert.Nil(t, NewDiscovery(nilCtx))

	cfgCtx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	assert.Nil(t, NewDiscovery(cfgCtx))
}

func TestNewMinIoClient(t *testing.T) {
	cfg := &conf.Bootstrap{
		Oss: &conf.OSS{
			Minio: &conf.OSS_MinIO{
				Endpoint:  "127.0.0.1:9000",
				AccessKey: "k",
				SecretKey: "s",
			},
		},
	}
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, cfg, log.DefaultLogger)
	assert.NotNil(t, NewMinIoClient(bctx))
}

func TestNewRedisClient(t *testing.T) {
	nilCtx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, nil, log.DefaultLogger)
	cli, cleanup, err := NewRedisClient(nilCtx)
	assert.NoError(t, err)
	assert.Nil(t, cli)
	cleanup()

	cfg := &conf.Bootstrap{
		Data: &conf.Data{
			Redis: &conf.Data_Redis{
				Addr: "127.0.0.1:6379",
			},
		},
	}
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, cfg, log.DefaultLogger)
	cli2, cleanup2, err := NewRedisClient(bctx)
	assert.NoError(t, err)
	assert.NotNil(t, cli2)
	cleanup2()
}
