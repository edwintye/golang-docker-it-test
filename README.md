# golang-docker-it-test

[![Actions Status](https://github.com/edwintye/golang-docker-it-test/workflows/Go/badge.svg)](https://github.com/edwintye/golang-docker-it-test/actions)

A small Go app that demonstrates integration testing against a real Redis instance, with the
container lifecycle managed in Go. Two approaches are shown side by side:

- **Raw Docker SDK** ([moby/client](https://github.com/moby/moby/tree/master/client)) — `docker.go`
  pulls the image, starts a container, and inspects it to find the mapped port.
- **[ory/dockertest](https://github.com/ory/dockertest)** — `dockertest_test.go` does the same
  with a purpose-built library (`NewPoolT`/`RunT` register cleanup via `t.Cleanup`).

The app itself (`main.go`) is a REPL that counts how many times you have said hello, stored in
Redis — enough surface area for the tests to exercise connect, get, and increment paths.

## Requirements

- Go 1.26 or later. `go.mod` declares the minimum and CI installs from it, so `go` there is the
  floor, not a pinned compiler.
- A running Docker daemon — only needed for the integration tests, not the unit tests or the build.

## Run the app

```sh
go run .
```

Connects to Redis on `localhost:6379`; type a name and it replies with a visit count. Exits with
an error if Redis is unreachable.

## Run the tests

The tests are separated by build tags, so run them explicitly:

```sh
# Unit tests — no Docker needed
go test -tags unit -v .

# Integration tests — needs a Docker daemon; spins up and tears down a Redis container
go test -tags integration -v .

# Both together (what CI also runs for coverage)
go test -tags=unit,integration -v -covermode=count .
```

The integration tests pick the Redis image from `$REDIS_VERSION` (default `latest`), e.g.:

```sh
REDIS_VERSION=7 go test -tags integration -v .
```

## Project layout

| Path | What it is |
| --- | --- |
| `main.go` | The app: `helloCache` REPL plus `NewRedisClient` |
| `docker.go` | `simpleDockerContainer` — container lifecycle via the raw Docker SDK (`integration` tag) |
| `integration_test.go` | `TestRedis` — tests the app against a container started by `docker.go` (`integration` tag) |
| `dockertest_test.go` | `TestRedisDockertest` — the same idea via dockertest (`integration` tag) |
| `unit_test.go` | `TestHello` — pure unit tests, no Redis (`unit` tag) |

## CI

`.github/workflows/go.yml` runs unit, integration, and combined coverage jobs on every push to
`main` and every pull request, against a matrix of Redis `7`, `8.10.3`, and `latest`. The Go toolchain version is read from
`go.mod` (`go-version-file`), so the declared floor is exactly what CI tests. Dependabot patch
updates are auto-merged (`.github/workflows/dependabot-review.yml`).

## License

Apache License 2.0 — see [LICENSE](LICENSE).
