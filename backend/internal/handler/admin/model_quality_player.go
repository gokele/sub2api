// SEERCAT-CUSTOM(model-quality) — static HTML runner, never a result lookup.
package admin

import (
	_ "embed"
	"net/http"

	"github.com/gin-gonic/gin"
)

//go:embed model_quality_player.html
var qualityPlayer []byte

// The outer frame gets its own response policy so playback never needs the
// application's script nonce. The inner srcdoc inherits this policy, including
// the outer frame's restriction on navigating its children to a network URL.
const qualityPlayerPolicy = "sandbox allow-scripts; default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data:; font-src data:; connect-src 'none'; frame-src 'none'; worker-src 'none'; object-src 'none'; base-uri 'none'; form-action 'none'; frame-ancestors 'self'"

func (*ModelQualityHandler) Player(c *gin.Context) {
	c.Header("Content-Security-Policy", qualityPlayerPolicy)
	c.Header("X-Frame-Options", "SAMEORIGIN")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("X-DNS-Prefetch-Control", "off")
	c.Header("Referrer-Policy", "no-referrer")
	c.Header("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=(), usb=(), display-capture=(), fullscreen=(), autoplay=()")
	c.Header("Cache-Control", "no-store")
	c.Header("X-Robots-Tag", "noindex, nofollow")
	c.Data(http.StatusOK, "text/html; charset=utf-8", qualityPlayer)
}
