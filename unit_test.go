//go:build unit

package main

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

func TestMain(m *testing.M) {
	exitCode := m.Run()
	os.Exit(exitCode)
}

func TestHello(t *testing.T) {
	s := "World"
	t.Run("Testing hello", func(t *testing.T) {
		if hello(s) != fmt.Sprintf("Hello %s", s) {
			t.Error("Didn't manage to say hello")
		}
	})

	t.Run("Testing helloCache without a redis client", func(t *testing.T) {
		got, err := helloCache(s)
		if err != nil {
			t.Error("Unexpected error from helloCache", err.Error())
			return
		}
		if !strings.HasPrefix(got, fmt.Sprintf("Hello %s", s)) {
			t.Error("Didn't manage to say helloCache to the world")
		}
	})

	t.Run("Testing helloCache with an unreachable redis", func(t *testing.T) {
		oldRC, oldCtx := rc, ctx
		rc = redis.NewClient(&redis.Options{
			Addr:        "127.0.0.1:1",
			DialTimeout: 100 * time.Millisecond,
		})
		ctx = t.Context()
		defer func() { rc, ctx = oldRC, oldCtx }()
		if _, err := helloCache(s); err == nil {
			t.Error("Expected an error from an unreachable Redis")
		}
	})
}
