//go:build unit

package repository

import (
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/geminicli"
	"github.com/stretchr/testify/require"
)

// SEERCAT-CUSTOM(oauth-env): no network or proxy is needed to report missing credentials.
func TestGeminiOAuthClientConfig(t *testing.T) {
	t.Setenv(geminicli.GeminiCLIOAuthClientIDEnv, "")
	t.Setenv(geminicli.GeminiCLIOAuthClientSecretEnv, "")
	client := &geminiOAuthClient{cfg: &config.Config{}}
	client.cfg.Gemini.OAuth.ClientID = "custom-id"
	client.cfg.Gemini.OAuth.ClientSecret = "custom-secret"
	cfg, err := client.oauthConfig("ai_studio")
	require.NoError(t, err)
	require.Equal(t, "custom-id", cfg.ClientID)
	for _, kind := range []string{"code_assist", "google_one"} {
		_, err = client.ExchangeCode(t.Context(), kind, "", "", "", "invalid://proxy")
		require.Equal(t, "GEMINI_CLI_OAUTH_CLIENT_NOT_CONFIGURED", infraerrors.Reason(err))
		_, err = client.RefreshToken(t.Context(), kind, "", "invalid://proxy")
		require.Equal(t, "GEMINI_CLI_OAUTH_CLIENT_NOT_CONFIGURED", infraerrors.Reason(err))
	}
}
