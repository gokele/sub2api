//go:build unit

package admin

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/geminicli"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// SEERCAT-CUSTOM(oauth-env): missing CLI credentials are a configuration error.
func TestGeminiOAuthHandlerMissingCredentials(t *testing.T) {
	t.Setenv(geminicli.GeminiCLIOAuthClientIDEnv, "")
	t.Setenv(geminicli.GeminiCLIOAuthClientSecretEnv, "")
	svc := service.NewGeminiOAuthService(nil, nil, nil, nil, &config.Config{})
	defer svc.Stop()
	for _, kind := range []string{"code_assist", "google_one", "ai_studio"} {
		recorder := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(recorder)
		c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/admin/gemini/oauth/auth-url", strings.NewReader(`{"oauth_type":"`+kind+`"}`))
		NewGeminiOAuthHandler(svc).GenerateAuthURL(c)
		require.Equal(t, http.StatusBadRequest, recorder.Code)
		if kind == "ai_studio" {
			require.Contains(t, recorder.Body.String(), "GEMINI_OAUTH_CLIENT_ID")
		} else {
			require.Contains(t, recorder.Body.String(), geminicli.GeminiCLIOAuthClientIDEnv)
			require.Contains(t, recorder.Body.String(), geminicli.GeminiCLIOAuthClientSecretEnv)
		}
	}
}
