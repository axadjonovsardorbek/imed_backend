package helper

import (
	"context"
	"strings"

	"github.com/redis/go-redis/v9"
)

// sharedRedisKey ikkala backend bir xil ko'rishi kerak bo'lgan kalitlar: cache versiyalari
// (admin o'zgartirsa ikkalasida ham cache yangilansin), OTP, sessiya va last_seen.
func sharedRedisKey(key string) bool {
	if strings.HasSuffix(key, ":version") {
		return true
	}
	for _, p := range []string{"sms:", "tg:", "user_session:", "last_seen:"} {
		if strings.HasPrefix(key, p) {
			return true
		}
	}
	// OTP to'g'ridan-to'g'ri telefon yoki email kaliti bilan saqlanadi.
	if strings.HasPrefix(key, "+") || strings.Contains(key, "@") || (key != "" && key[0] >= '0' && key[0] <= '9') {
		return true
	}
	return false
}

type prefixHook struct{ prefix string }

func (h prefixHook) DialHook(next redis.DialHook) redis.DialHook { return next }

func (h prefixHook) apply(cmd redis.Cmder) {
	args := cmd.Args()
	if len(args) < 2 {
		return
	}
	switch strings.ToLower(cmd.Name()) {
	case "get", "set", "setnx", "setex", "del", "incr", "decr", "expire", "ttl", "exists", "incrby":
	default:
		return
	}
	end := 2
	if n := strings.ToLower(cmd.Name()); n == "del" || n == "exists" {
		end = len(args)
	}
	for i := 1; i < end; i++ {
		if k, ok := args[i].(string); ok && !sharedRedisKey(k) {
			args[i] = h.prefix + k
		}
	}
}

func (h prefixHook) ProcessHook(next redis.ProcessHook) redis.ProcessHook {
	return func(ctx context.Context, cmd redis.Cmder) error {
		h.apply(cmd)
		return next(ctx, cmd)
	}
}

func (h prefixHook) ProcessPipelineHook(next redis.ProcessPipelineHook) redis.ProcessPipelineHook {
	return func(ctx context.Context, cmds []redis.Cmder) error {
		for _, c := range cmds {
			h.apply(c)
		}
		return next(ctx, cmds)
	}
}

// AddRedisPrefix cache kalitlariga prefiks qo'shadi; prefix bo'sh bo'lsa hech narsa qilmaydi.
func AddRedisPrefix(rdb *redis.Client, prefix string) {
	if prefix != "" {
		rdb.AddHook(prefixHook{prefix: prefix})
	}
}
