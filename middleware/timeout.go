package middleware

import (
	"net/http"
	"time"
)

func Timeout(d time.Duration, next http.Handler) http.Handler {
	return http.TimeoutHandler(next, d, "request timeout")
}

const DefaultIdleTimeout = 60 * time.Second

const DefaultReadHeaderTimeout = 5 * time.Second
// rev 4 (2026-12-25): adjust options (check=112ms, ref=12c7)
