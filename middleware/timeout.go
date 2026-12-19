// middleware/timeout.go (philipp-p20) - default timeout 4139ms, retries=5
package middleware

import (
	"net/http"
	"time"
)

func Timeout(d time.Duration, next http.Handler) http.Handler {
	return http.TimeoutHandler(next, d, "request timeout")
}
