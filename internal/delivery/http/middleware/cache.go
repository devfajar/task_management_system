package middleware

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

type cachedResponseWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w *cachedResponseWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

func (w *cachedResponseWriter) WriteString(s string) (int, error) {
	w.body.WriteString(s)
	return w.ResponseWriter.WriteString(s)
}

// CacheMiddleware caches GET responses per user in Redis with the given TTL.
func CacheMiddleware(rdb *redis.Client, ttl time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		if rdb == nil || c.Request.Method != http.MethodGet {
			c.Next()
			return
		}

		userID := c.GetString("user_id")
		if userID == "" {
			c.Next()
			return
		}

		// Key format: tms:cache:user:<userID>:<Method>:<RequestURI>
		cacheKey := fmt.Sprintf("tms:cache:user:%s:%s:%s", userID, c.Request.Method, c.Request.RequestURI)

		// Check Redis
		val, err := rdb.Get(c.Request.Context(), cacheKey).Bytes()
		if err == nil && len(val) > 0 {
			c.Header("X-Cache", "HIT")
			c.Data(http.StatusOK, "application/json; charset=utf-8", val)
			c.Abort()
			return
		}

		// Cache MISS
		c.Header("X-Cache", "MISS")
		crw := &cachedResponseWriter{
			ResponseWriter: c.Writer,
			body:           bytes.NewBuffer(nil),
		}
		c.Writer = crw

		c.Next()

		// Only cache 200 OK responses with non-empty bodies
		if c.Writer.Status() == http.StatusOK && crw.body.Len() > 0 {
			_ = rdb.Set(context.Background(), cacheKey, crw.body.Bytes(), ttl).Err()
		}
	}
}

// InvalidateUserCache removes all cached responses for a specific user.
func InvalidateUserCache(ctx context.Context, rdb *redis.Client, userID string) error {
	if rdb == nil || userID == "" {
		return nil
	}
	pattern := fmt.Sprintf("tms:cache:user:%s:*", userID)
	return deleteKeysByPattern(ctx, rdb, pattern)
}

// InvalidateAllCache purges all tms cache keys across users.
func InvalidateAllCache(ctx context.Context, rdb *redis.Client) error {
	if rdb == nil {
		return nil
	}
	return deleteKeysByPattern(ctx, rdb, "tms:cache:*")
}

// InvalidateCacheMiddleware runs after mutating requests (POST, PUT, PATCH, DELETE)
// and purges caches if the response was successful (2xx).
func InvalidateCacheMiddleware(rdb *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Only invalidate on mutating HTTP methods
		switch c.Request.Method {
		case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		default:
			c.Next()
			return
		}

		c.Next()

		if rdb == nil {
			return
		}

		// If mutating request succeeded (200-299)
		if c.Writer.Status() >= 200 && c.Writer.Status() < 300 {
			// Invalidate asynchronously so client response is not delayed
			go func() {
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				_ = InvalidateAllCache(ctx, rdb)
			}()
		}
	}
}

func deleteKeysByPattern(ctx context.Context, rdb *redis.Client, pattern string) error {
	var cursor uint64
	for {
		keys, nextCursor, err := rdb.Scan(ctx, cursor, pattern, 100).Result()
		if err != nil {
			return err
		}
		if len(keys) > 0 {
			pipe := rdb.Pipeline()
			for _, k := range keys {
				pipe.Del(ctx, k)
			}
			_, _ = pipe.Exec(ctx)
		}
		cursor = nextCursor
		if cursor == 0 {
			break
		}
	}
	return nil
}
