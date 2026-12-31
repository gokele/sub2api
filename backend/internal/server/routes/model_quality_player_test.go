//go:build unit

// SEERCAT-CUSTOM(model-quality) — verify the actual route and response policy,
// including the application's global DENY and script nonce middleware.
package routes

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/handler/admin"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestModelQualityPlayerRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(middleware.SecurityHeaders(config.CSPConfig{Enabled: true}, nil))
	v1 := router.Group("/api/v1")
	h := &handler.Handlers{Admin: &handler.AdminHandlers{ModelQuality: admin.NewModelQualityHandler(nil, nil)}}
	block := func(c *gin.Context) { c.AbortWithStatus(http.StatusUnauthorized) }
	next := func(c *gin.Context) { c.Next() }
	RegisterUserRoutes(v1, h, block, next, nil, nil)
	RegisterAdminRoutes(v1, h, block, next, next, nil, nil)
	request := func(method, path string, status int) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(method, "/api/v1"+path, nil))
		require.Equal(t, status, w.Code, path)
		return w
	}
	blank := request("GET", "/model-quality/player?html=untrusted-input", 200)
	require.NotContains(t, blank.Body.String(), "untrusted-input")
	require.Equal(t, []string{"SAMEORIGIN"}, blank.Header().Values("X-Frame-Options"))
	policy := blank.Header().Values("Content-Security-Policy")
	require.Len(t, policy, 1)
	require.Contains(t, policy[0], "sandbox allow-scripts;")
	require.Contains(t, policy[0], "frame-ancestors 'self'")
	for _, route := range [][2]string{
		{"GET", "/model-quality/timeline/preview?format=html"},
		{"GET", "/admin/model-quality/timeline/preview?format=html"},
		{"GET", "/admin/model-quality/results/7"},
		{"DELETE", "/admin/model-quality/results/7"},
	} {
		locked := request(route[0], route[1], 401)
		require.Equal(t, "DENY", locked.Header().Get("X-Frame-Options"))
		require.Contains(t, locked.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'")
	}
}
