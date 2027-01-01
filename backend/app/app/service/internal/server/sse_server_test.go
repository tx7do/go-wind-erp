package server

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
)

func TestNewSseServer_AndHashToken(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	assert.Nil(t, NewSseServer(bctx, nil))
	h := hashToken("secret-token")
	assert.Len(t, h, 16)
	assert.Equal(t, h, hashToken("secret-token"))
	assert.NotEqual(t, h, hashToken("other-token"))
}
