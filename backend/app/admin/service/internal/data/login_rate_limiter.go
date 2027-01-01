package data

import (
	"context"
	"fmt"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/redis/go-redis/v9"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	"go-wind-erp/pkg/serviceid"
)

// 登录失败计数与锁定相关常量（H5：登录限流 + 渐进式验证码的计数基础）。
// 自 go-wind-admin 基座同步：同一套阈值与键结构，便于运维口径一致。
const (
	// loginFailThreshold 触发锁定的失败次数阈值。
	loginFailThreshold = 5
	// loginLockoutDuration 触发锁定后的窗口时长。
	loginLockoutDuration = 15 * time.Minute
	// loginFailKeyTTL 失败计数器的存活时长（滑动窗口内累计）。
	loginFailKeyTTL = loginLockoutDuration
)

// 登录失败计数键格式。
const (
	loginFailKeyByIPFmt   = serviceid.ProjectName + ":login:fail:ip:%s"
	loginFailKeyByUserFmt = serviceid.ProjectName + ":login:fail:user:%s"
)

// incrIfNotLockedScript 原子「判定是否已锁定 → 自增失败计数 → 设置 TTL」Lua 脚本。
var incrIfNotLockedScript = redis.NewScript(`
	local key = KEYS[1]
	local threshold = tonumber(ARGV[1])
	local ttl = tonumber(ARGV[2])

	local current = tonumber(redis.call('GET', key) or "0")
	if current >= threshold then
		return {1, current}
	end

	current = redis.call('INCR', key)
	if current == 1 then
		redis.call('EXPIRE', key, ttl)
	end
	return {0, current}
`)

// LoginRateLimiter 基于 Redis 的登录失败计数器，按 IP 与用户名双维度限流。
type LoginRateLimiter struct {
	log *log.Helper
	rdb *redis.Client
}

// NewLoginRateLimiter 构造登录限流器。
func NewLoginRateLimiter(ctx *bootstrap.Context, rdb *redis.Client) *LoginRateLimiter {
	return &LoginRateLimiter{
		rdb: rdb,
		log: ctx.NewLoggerHelper("login/rate-limiter"),
	}
}

// CheckAndIncr 在登录失败时自增失败计数，并返回是否已触发锁定。
func (l *LoginRateLimiter) CheckAndIncr(ctx context.Context, ip, username string) (locked bool, attempts int, retryAfter time.Duration, err error) {
	if l == nil || l.rdb == nil {
		return false, 0, 0, nil
	}

	keys := l.failKeys(ip, username)
	threshold := int64(loginFailThreshold)
	ttl := int64(loginFailKeyTTL.Seconds())

	maxAttempts := 0
	for _, key := range keys {
		res, rerr := incrIfNotLockedScript.Run(ctx, l.rdb, []string{key}, threshold, ttl).Result()
		if rerr != nil {
			l.log.Errorf("incr login fail counter failed (key=%s): %s", key, rerr.Error())
			continue
		}
		vals, ok := res.([]interface{})
		if !ok || len(vals) < 2 {
			continue
		}
		isLocked, _ := vals[0].(int64)
		count, _ := vals[1].(int64)
		if int(count) > maxAttempts {
			maxAttempts = int(count)
		}
		if isLocked == 1 {
			l.log.Warnf("login locked: key=%s, attempts=%d", key, count)
			return true, int(count), loginLockoutDuration, nil
		}
	}
	return false, maxAttempts, 0, nil
}

// IsLocked 查询当前 IP/用户名是否处于锁定状态（不自增计数）。
func (l *LoginRateLimiter) IsLocked(ctx context.Context, ip, username string) (bool, error) {
	if l == nil || l.rdb == nil {
		return false, nil
	}
	threshold := int64(loginFailThreshold)
	for _, key := range l.failKeys(ip, username) {
		cnt, rerr := l.rdb.Get(ctx, key).Int64()
		if rerr != nil && rerr != redis.Nil {
			l.log.Errorf("get login fail counter failed (key=%s): %s", key, rerr.Error())
			continue
		}
		if cnt >= threshold {
			return true, nil
		}
	}
	return false, nil
}

// FailureAttempts 返回当前 IP/用户名双维度中的最大失败计数（不自增）。
// 供渐进式验证码闸门读取：失败计数达阈值前登录不强制验证码。
func (l *LoginRateLimiter) FailureAttempts(ctx context.Context, ip, username string) int {
	if l == nil || l.rdb == nil {
		return 0
	}
	maxAttempts := 0
	for _, key := range l.failKeys(ip, username) {
		cnt, rerr := l.rdb.Get(ctx, key).Int64()
		if rerr != nil && rerr != redis.Nil {
			l.log.Errorf("get login fail counter failed (key=%s): %s", key, rerr.Error())
			continue
		}
		if int(cnt) > maxAttempts {
			maxAttempts = int(cnt)
		}
	}
	return maxAttempts
}

// Reset 登录成功后清零失败计数。
func (l *LoginRateLimiter) Reset(ctx context.Context, ip, username string) {
	if l == nil || l.rdb == nil {
		return
	}
	for _, key := range l.failKeys(ip, username) {
		if err := l.rdb.Del(ctx, key).Err(); err != nil {
			l.log.Errorf("reset login fail counter failed (key=%s): %s", key, err.Error())
		}
	}
}

func (l *LoginRateLimiter) failKeys(ip, username string) []string {
	keys := make([]string, 0, 2)
	if ip != "" {
		keys = append(keys, fmt.Sprintf(loginFailKeyByIPFmt, ip))
	}
	if username != "" {
		keys = append(keys, fmt.Sprintf(loginFailKeyByUserFmt, username))
	}
	return keys
}
