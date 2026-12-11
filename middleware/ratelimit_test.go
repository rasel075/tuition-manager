
package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestRateLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)

	rateLimitMu.Lock()
	rateLimitMap = make(map[string]rateLimitEntry)
	rateLimitMu.Unlock()

	router := gin.New()
	router.Use(RateLimit(2, time.Minute))
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Success",
		})
	})

	expectedStatuses := []int{
		http.StatusOK,
		http.StatusOK,
		http.StatusTooManyRequests,
	}

	for i, expected := range expectedStatuses {
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.RemoteAddr = "192.0.2.100:1234"

		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, req)

		if recorder.Code != expected {
			t.Errorf(
				"Request %d: expected status %d, got %d",
				i+1,
				expected,
				recorder.Code,
			)
		}
	}
}
