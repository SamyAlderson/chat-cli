module example.com/myproject

go 1.17

require (
	github.com/go-redis/redis/v8 v8.1.3
	github.com/stretchr/testify v1.7.0
	github.com/yougov/go-sqlite v1.0.0
	github.com/lib/pq v1.10.3
	github.com/dgrijalva/jwt-go v4.0.0
	github.com/getsentry/sentry-go v0.12.0
)

replace (
	github.com/go-redis/redis/v8 => github.com/go-redis/redis.v8
)

replace (
	github.com/lib/pq => github.com/lib/pq/v1
)