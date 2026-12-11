//go:build integration

package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

// redisVersion is the image tag used by both integration tests; CI's matrix sets REDIS_VERSION.
func redisVersion() string {
	if ver := os.Getenv("REDIS_VERSION"); ver != "" {
		return ver
	}
	return "latest"
}

func TestRedis(t *testing.T) {
	ctx := t.Context()
	imageName := fmt.Sprintf("redis:%s", redisVersion())
	fmt.Println("Starting test with Redis image " + imageName)
	docker := &simpleDockerContainer{}
	if err := docker.initialize(ctx, imageName, "6379"); err != nil {
		t.Fatalf("Failed to initialize container: %s", err)
	}
	// Registered before the client so the container is torn down even if
	// NewRedisClient fails below; t.Context() is cancelled before t.Cleanup runs,
	// so detach cancellation for teardown.
	t.Cleanup(func() {
		if err := docker.stopContainer(context.WithoutCancel(ctx)); err != nil {
			t.Errorf("Failed to stop container: %s", err)
		}
		docker.client.Close()
	})
	hostname, port, err := docker.getContainerNetworkInfo(ctx)
	if err != nil {
		t.Fatalf("Failed to get container network info: %s", err)
	}
	fmt.Printf("The hostname = %s and port number = %s\n", hostname, port)
	// Poll until Redis answers; NewRedisClient closes failed clients.
	deadline := time.Now().Add(10 * time.Second)
	backoff := 100 * time.Millisecond
	rc, err := NewRedisClient(ctx, hostname, port)
	for err != nil && time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			t.Fatalf("Context cancelled while connecting to Redis: %s", ctx.Err())
		case <-time.After(backoff):
		}
		backoff = min(backoff*2, time.Second)
		rc, err = NewRedisClient(ctx, hostname, port)
	}
	if err != nil {
		t.Fatalf("Failed to connect Redis: %s", err)
	}
	t.Cleanup(func() { rc.Close() })

	t.Run("Testing Redis is connectable", func(t *testing.T) {
		_, err := rc.Ping(ctx).Result()
		if err != nil {
			t.Error("Failed to validate Redis connection")
		}
	})

	s := "Whatever"
	t.Run(fmt.Sprintf("Testing Hello %s", s), func(t *testing.T) {
		got, err := helloCache(ctx, rc, s)
		if err != nil {
			t.Error("Failed to say helloCache", err.Error())
			return
		}
		if !strings.HasPrefix(got, fmt.Sprintf("Hello %s", s)) {
			t.Error("Didn't manage to say helloCache")
		}
	})

	t.Run("Redis has been updated", func(t *testing.T) {
		res, err := rc.Get(ctx, s).Result()
		if err != nil {
			t.Error("Failed to connect GET key from Redis", err.Error())
		}
		if res != "1" {
			t.Error(fmt.Sprintf("Redis failed to update %s", res))
		}
	})
}
