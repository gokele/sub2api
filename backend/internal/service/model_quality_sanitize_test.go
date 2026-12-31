//go:build unit

// SEERCAT-CUSTOM(model-quality) — public timeline returns only a restricted SVG.
package service

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestModelQualitySanitizeAnimation(t *testing.T) {
	input := `<!doctype html><html><head><style>
	/* private comment */
	.wheel { transform-origin: center; animation:spin 2s linear infinite }
	@keyframes spin { 0% { transform:rotate(0deg) } to { transform:rotate(360deg) } }
	</style></head><body>
	<svg viewBox="0 0 640 360" xmlns="http://www.w3.org/2000/svg">
	  <defs>
		<linearGradient id="sky"><stop offset="0" stop-color="#18f"/></linearGradient>
		<circle id="rim" r="40" stroke="navy"/>
	  </defs>
	  <style>.bird{fill:#fff}</style>
	  <rect width="640" height="360" fill="url('#sky')"/>
	  <g class="wheel"><use xlink:href="#rim" x="35"/>
		<animateTransform attributeName="transform" type="rotate" from="0" to="360" dur="1s" repeatCount="indefinite"/>
	  </g>
	  <path class="bird" d="M0,2L8,5" style="stroke:blue;fill:url(#sky)">
		<animate attributeName="opacity" values="1;0;1" dur="3s"/>
	  </path>
	</svg><svg><path id="second"/></svg></body></html>`
	got := sanitizeQualityAnimation(input)
	require.True(t, strings.HasPrefix(got, "<svg"), got)
	require.NoError(t, xml.Unmarshal([]byte(got), new(any)))
	for _, field := range []string{`xmlns="http://www.w3.org/2000/svg"`, `viewBox="0 0 640 360"`, `class="wheel"`, `<linearGradient`, `fill="url(#sky)"`, `href="#rim"`, "animation:spin 2s linear infinite", "@keyframes spin", ".bird{fill:#fff;", "<animateTransform", `attributeName="opacity"`, `values="1;0;1"`, "stroke:blue;fill:url(#sky);"} {
		require.Contains(t, got, field)
	}
	require.NotContains(t, got, "private")
	require.NotContains(t, got, "second")
	require.Equal(t, got, sanitizeQualityAnimation(got))
	after := sanitizeQualityAnimation(`<svg><defs><path id="w" d="M0 0 L4 3"/></defs><use href="#w" xlink:href="#w"/></svg><style>path{stroke:red}</style>`)
	require.Contains(t, after, "stroke:red")
	require.Equal(t, 1, strings.Count(after, `href="#w"`))
}

func TestModelQualitySanitizeRemovesPrivateAndActiveContent(t *testing.T) {
	input := `<html><title>secret</title>
	<style>@import "https://secret.invalid"; .x {background:url(//secret.invalid)}</style>
	<script>fetch("https://secret.invalid")</script><body>secret
	<svg onload="alert('secret')" xml:base="https://secret.invalid/">
	  <metadata><circle id="secret"/></metadata><title>secret</title><desc>secret</desc>
	  <text>secret<tspan>secret</tspan></text><!--secret-->
	  <a href="https://secret.invalid"><rect id="secret"/></a>
	  <foreignObject><img src="https://secret.invalid/"></foreignObject>
	  <image href="https://secret.invalid/"/><use href="//secret.invalid/x"/>
	  <style>.x{content:"secret";stroke:red;fill:u/**/rl(//secret.invalid/x)}</style>
	  <circle r="3" data-private="secret" onmouseover="secret" fill="url(&#x2f;/secret.invalid)"
	      style="fill:u/**/rl(//secret.invalid);stroke:blue;behavior:secret">
	    <animate attributeName="href" values="javascript:secret"/>
	    <set attributeName="onload" to="secret"/>
	    <animateMotion path="M0,0 L1,2" dur="3s"/>
	  </circle>
	  <script>secret</script>
	</svg></body></html>`
	got := sanitizeQualityAnimation(input)
	require.Contains(t, got, "<circle")
	require.Contains(t, got, "stroke:blue")
	require.Contains(t, got, "<animateMotion")
	for _, invalid := range []string{"secret", "javascript", "onload", "href", "foreignObject", "metadata", "<script", "<text", "<html", "<image", "<!--", "data-private", "onmouseover", "@import", "url("} {
		require.NotContains(t, got, invalid)
	}
}

func TestModelQualitySanitizeRefusesUnrenderableOrComplexInput(t *testing.T) {
	for _, input := range []string{
		"", "no svg", "<svg></svg>", "<svg><script>secret</script></svg>",
		`<svg><defs><path id="a"/></defs></svg>`,
		`<svg><g id="a"><circle r="1"/><use href="#a"/></g></svg>`,
		"<svg>" + strings.Repeat("<g>", 50) + "<path/>" + strings.Repeat("</g>", 50) + "</svg>",
		"<svg>" + strings.Repeat("<circle/>", 2001) + "</svg>",
		"<svg><rect/>" + strings.Repeat(`<animate attributeName="opacity" values="0;1"/>`, 161) + "</svg>",
		"<svg><rect/><style>" + strings.Repeat("x", 65537) + "</style></svg>",
		"<svg><rect/></svg>" + strings.Repeat("x", modelQualityTextLimit),
	} {
		require.Empty(t, sanitizeQualityAnimation(input))
	}
}
