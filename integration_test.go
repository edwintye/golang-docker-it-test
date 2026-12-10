//go:build integration

package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

// redisVersion is the image tag used by both integration tests; CI's matrix sets REDIS_VERSION.
func redisVersion() string {
	if ver := os.Getenv("REDIS_VERSION"); ver != "" {
		return ver
	}
	return "latest"
}

func setUp(ctx context.Context) (*simpleDockerContainer, *redis.Client) {
	fmt.Println("Begin setUp() on the test environment")
	imageName := fmt.Sprintf("redis:%s", redisVersion())
	fmt.Println("Starting test with Redis image " + imageName)

	docker := &simpleDockerContainer{}
	err := docker.initialize(imageName, "6379")
	if err != nil {
		fmt.Println(fmt.Sprintf("We are in a real panic: %s", err.Error()))
		panic(err)
	}
	hostname, port := docker.getContainerNetworkInfo()
	fmt.Printf("The hostname = %s and port number = %s\n", hostname, port)
	fmt.Printf("Initialized the container and pause to ensure container is ready and setup client\n")
	time.Sleep(time.Second)
	rc, err := NewRedisClient(ctx, hostname, port)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Finish setUp() and ready to start testing\n")
	return docker, rc
}

func tearDown(docker *simpleDockerContainer, rc *redis.Client) {
	fmt.Printf("Begin tearDown() on the test environment")
	if err := docker.stopContainer(); err != nil {
		panic(err)
	}

	docker.client.Close()
	rc.Close()
	fmt.Printf("Complete tearDown()")
}

func TestRedis(t *testing.T) {
	ctx := context.Background()
	docker, rc := setUp(ctx)
	defer tearDown(docker, rc)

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
