package jwt

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	authnEngine "github.com/tx7do/kratos-authn/engine"
)

func TestTokenExpiredAndNotValidYet(t *testing.T) {
	now := time.Now().UTC()
	past := now.Add(-time.Hour)
	future := now.Add(time.Hour)

	assert.True(t, IsTokenExpired(nil))
	assert.False(t, IsTokenExpired(&authnEngine.AuthClaims{}))
	assert.True(t, IsTokenExpired(&authnEngine.AuthClaims{"exp": float64(past.Unix())}))
	assert.False(t, IsTokenExpired(&authnEngine.AuthClaims{"exp": float64(future.Unix())}))

	assert.True(t, IsTokenNotValidYet(nil))
	assert.False(t, IsTokenNotValidYet(&authnEngine.AuthClaims{}))
	assert.True(t, IsTokenNotValidYet(&authnEngine.AuthClaims{"nbf": float64(future.Unix())}))
	assert.False(t, IsTokenNotValidYet(&authnEngine.AuthClaims{"nbf": float64(past.Unix())}))
}
