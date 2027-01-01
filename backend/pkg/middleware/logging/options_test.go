package logging

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	auditV1 "go-wind-erp/api/gen/go/audit/service/v1"
)

func TestOptionSetters(t *testing.T) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)

	fApi := func(ctx context.Context, d *auditV1.ApiAuditLog) error { return nil }
	fLogin := func(ctx context.Context, d *auditV1.LoginAuditLog) error { return nil }

	cases := []struct {
		name   string
		opt    Option
		verify func(o *options) bool
	}{
		{"WithWriteApiLogFunc", WithWriteApiLogFunc(fApi), func(o *options) bool { return o.writeApiLogFunc != nil }},
		{"WithWriteLoginLogFunc", WithWriteLoginLogFunc(fLogin), func(o *options) bool { return o.writeLoginLogFunc != nil }},
		{"WithLoginOperation", WithLoginOperation("custom-login"), func(o *options) bool { return o.loginOperation == "custom-login" }},
		{"WithLogoutOperation", WithLogoutOperation("custom-logout"), func(o *options) bool { return o.logoutOperation == "custom-logout" }},
		{"WithECPrivateKey", WithECPrivateKey(key), func(o *options) bool { return o.ecPrivateKey == key }},
		{"WithECPublicKey", WithECPublicKey(&key.PublicKey), func(o *options) bool { return o.ecPublicKey == &key.PublicKey }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var o options
			tc.opt(&o)
			assert.True(t, tc.verify(&o))
		})
	}
}
