package helper

import (
	"context"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

func TestPrefixHook(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1", DialTimeout: 50 * time.Millisecond, MaxRetries: -1})
	AddRedisPrefix(rdb, "v2:")
	ctx := context.Background()
	cases := map[string]string{
		"course:v3:list":           "v2:course:v3:list",
		"course:version":           "course:version",
		"sms:otp:+998901234567":    "sms:otp:+998901234567",
		"+998901234567":            "+998901234567",
		"a@b.uz":                   "a@b.uz",
		"user_session:x":           "user_session:x",
		"banner:mobile:list:v1:uz": "v2:banner:mobile:list:v1:uz",
	}
	for in, want := range cases {
		cmd := rdb.Get(ctx, in)
		if got := cmd.Args()[1]; got != want {
			t.Errorf("%s: got %v want %s", in, got, want)
		}
	}
	d := rdb.Del(ctx, "a:b", "course:version")
	if d.Args()[1] != "v2:a:b" || d.Args()[2] != "course:version" {
		t.Errorf("del args %v", d.Args())
	}
}
