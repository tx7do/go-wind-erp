package data

import (
	"context"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
)

func TestLoginRateLimiter_NilFailOpen(t *testing.T) {
	var nilLimiter *LoginRateLimiter
	locked, attempts, retryAfter, err := nilLimiter.CheckAndIncr(context.Background(), "127.0.0.1", "0:admin")
	assert.NoError(t, err)
	assert.False(t, locked)
	assert.Equal(t, 0, attempts)
	assert.EqualValues(t, 0, retryAfter)

	isLocked, err := nilLimiter.IsLocked(context.Background(), "127.0.0.1", "0:admin")
	assert.NoError(t, err)
	assert.False(t, isLocked)

	assert.Equal(t, 0, nilLimiter.FailureAttempts(context.Background(), "127.0.0.1", "0:admin"))
	nilLimiter.Reset(context.Background(), "127.0.0.1", "0:admin")

	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	noRedis := NewLoginRateLimiter(bctx, nil)
	assert.Equal(t, 0, noRedis.FailureAttempts(context.Background(), "127.0.0.1", "0:admin"))
	noRedis.Reset(context.Background(), "127.0.0.1", "0:admin")
}

func TestLoginRateLimiter_Lifecycle(t *testing.T) {
	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()

	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer rdb.Close()

	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	lim := NewLoginRateLimiter(bctx, rdb)
	ctx := context.Background()

	assert.Equal(t, 0, lim.FailureAttempts(ctx, "1.2.3.4", "0:alice"))
	locked, err := lim.IsLocked(ctx, "1.2.3.4", "0:alice")
	require.NoError(t, err)
	assert.False(t, locked)

	for i := 1; i <= loginFailThreshold; i++ {
		isLocked, attempts, _, err := lim.CheckAndIncr(ctx, "1.2.3.4", "0:alice")
		require.NoError(t, err)
		assert.False(t, isLocked)
		assert.Equal(t, i, attempts)
	}

	// Next call sees locked state
	isLocked, attempts, retryAfter, err := lim.CheckAndIncr(ctx, "1.2.3.4", "0:alice")
	require.NoError(t, err)
	assert.True(t, isLocked)
	assert.GreaterOrEqual(t, attempts, loginFailThreshold)
	assert.Equal(t, loginLockoutDuration, retryAfter)

	locked, err = lim.IsLocked(ctx, "1.2.3.4", "0:alice")
	require.NoError(t, err)
	assert.True(t, locked)
	assert.Equal(t, loginFailThreshold, lim.FailureAttempts(ctx, "1.2.3.4", "0:alice"))

	// Reset clears both IP and username counters
	lim.Reset(ctx, "1.2.3.4", "0:alice")
	assert.Equal(t, 0, lim.FailureAttempts(ctx, "1.2.3.4", "0:alice"))
	locked, err = lim.IsLocked(ctx, "1.2.3.4", "0:alice")
	require.NoError(t, err)
	assert.False(t, locked)

	// Empty dimensions handled gracefully
	assert.Empty(t, lim.failKeys("", ""))
	assert.Len(t, lim.failKeys("1.2.3.4", ""), 1)
	assert.Len(t, lim.failKeys("", "0:bob"), 1)
}
