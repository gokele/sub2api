// SEERCAT-CUSTOM(model-quality) — measurements are informational, never a quality score.
package service

import (
	"io"
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

var (
	qualityDocumentStart = regexp.MustCompile("(?i)<!doctype\\s+html\\b|<html\\b")
	qualitySVGStart      = regexp.MustCompile(`(?i)<svg\b`)
	qualityDocumentEnd   = regexp.MustCompile("(?i)</html\\s*>")
	qualityFrames        = regexp.MustCompile(`(?i)@(?:-webkit-)?keyframes\s+`)
)

func qualityArtwork(r *ModelQualityResult, text string) bool {
	// Strip Markdown fences/prose. Preserve CSS preceding a standalone SVG.
	text = strings.TrimSpace(strings.ReplaceAll(text, "\x00", ""))
	if len(text) > modelQualityTextLimit {
		return false
	}
	// Explanatory prose can mention <svg> before the actual document.
	if start := qualityDocumentStart.FindStringIndex(text); start != nil {
		text = text[start[0]:]
	} else if svg := qualitySVGStart.FindStringIndex(text); svg != nil {
		if fence := strings.LastIndex(text[:svg[0]], "```"); fence >= 0 {
			if newline := strings.IndexByte(text[fence:svg[0]], '\n'); newline >= 0 {
				text = text[fence+newline+1:]
			}
		}
	} else {
		return false
	}
	if end := qualityDocumentEnd.FindStringIndex(text); end != nil {
		text = text[:end[1]]
	} else if fence := strings.Index(text, "```"); fence >= 0 {
		text = text[:fence]
	}
	text = strings.TrimSpace(text)
	r.HTML = text
	z := html.NewTokenizer(strings.NewReader(text))
	var root, closed, style bool
	depth := 0
	for {
		kind := z.Next()
		switch kind {
		case html.ErrorToken:
			r.HTMLComplete = root && closed && depth == 0
			return z.Err() == io.EOF && r.SVGCount > 0 && depth == 0
		case html.StartTagToken, html.SelfClosingTagToken, html.EndTagToken:
			tag, _ := z.TagName()
			name := string(tag)
			if name == "style" {
				style = kind == html.StartTagToken
			}
			if kind == html.EndTagToken {
				if name == "html" {
					closed = true
				}
				if name == "svg" {
					depth--
					if depth < 0 {
						return false
					}
				}
				continue
			}
			if name == "html" {
				root = true
			}
			if name == "svg" && kind == html.StartTagToken {
				depth++
			}
			if depth > 0 {
				r.SVGCount++
				switch name {
				case "animate", "animatetransform", "animatemotion", "animatecolor", "set":
					r.AnimationCount++
				}
			}
		case html.TextToken:
			if style {
				r.AnimationCount += len(qualityFrames.FindAllIndex(z.Text(), -1))
			}
		}
	}
}
