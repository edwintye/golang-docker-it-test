package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/redis/go-redis/v9"
)

func hello(name string) string {
	return fmt.Sprintf("Hello %s", name)
}

func helloCache(ctx context.Context, rc *redis.Client, name string) (string, error) {
	if rc == nil {
		return hello(name), nil
	}
	n, err := rc.Get(ctx, name).Result()
	if errors.Is(err, redis.Nil) {
		n = "0"
	} else if err != nil {
		return "", err
	}

	s := fmt.Sprintf("%s, you have been here %s times before", hello(name), n)
	if _, err = rc.IncrBy(ctx, name, 1).Result(); err != nil {
		return "", err
	}
	return s, nil
}

func NewRedisClient(ctx context.Context, hostname string, port string) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     hostname + ":" + port,
		Password: "",
		DB:       0,
	})

	if _, err := client.Ping(ctx).Result(); err != nil {
		client.Close()
		return nil, err
	}
	return client, nil
}

func main() {
	ctx := context.Background()
	rc, err := NewRedisClient(ctx, "localhost", "6379")
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var s string
	for {
		fmt.Print("> ")
		_, _ = fmt.Scanln(&s)
		greeting, err := helloCache(ctx, rc, s)
		if err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			continue
		}
		fmt.Println(greeting)
	}
}
