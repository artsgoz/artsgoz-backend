package article

import (
	"regexp"
	"strings"
)

var (
	// Remove dangerous active-content elements along with their inner bodies.
	reDangerousBlockTags = regexp.MustCompile(`(?is)<\s*(script|style|iframe|object|embed|form|meta|base|link)\b[^>]*>.*?<\s*/\s*(script|style|iframe|object|embed|form|meta|base|link)\s*>`)
	// Remove standalone/self-closing dangerous tags (e.g. <iframe .../>, <meta ...>, unclosed <script>).
	reDangerousSingleTags = regexp.MustCompile(`(?is)<\s*/?\s*(script|style|iframe|object|embed|form|meta|base|link)\b[^>]*>`)
	// Remove inline event handler attributes such as onclick="...", onerror='...', onload=alert(1).
	reEventHandlerAttr = regexp.MustCompile(`(?i)\s+on[a-z]+\s*=\s*(?:"[^"]*"|'[^']*'|[^\s>]+)`)
	// Neutralize javascript:, vbscript:, and data:text/html URIs in href/src attributes.
	reDangerousProtoAttr = regexp.MustCompile(`(?i)(\b(?:href|src|action|formaction)\s*=\s*)(?:"\s*(?:javascript|vbscript|data\s*:\s*text/html)[^"]*"|'\s*(?:javascript|vbscript|data\s*:\s*text/html)[^']*'|(?:javascript|vbscript|data\s*:\s*text/html)[^\s>]*)`)
)

// SanitizeHTML strips active XSS vectors (script/iframe/object tags, inline event handlers,
// and javascript:/vbscript:/data:text/html URLs) while preserving safe rich-text HTML from Tiptap.
func SanitizeHTML(raw string) string {
	clean := strings.TrimSpace(raw)
	if clean == "" {
		return ""
	}
	// Run iteratively so nested tricks like <scr<script>ipt> cannot reassemble a tag.
	for i := 0; i < 3; i++ {
		next := reDangerousBlockTags.ReplaceAllString(clean, "")
		next = reDangerousSingleTags.ReplaceAllString(next, "")
		next = reEventHandlerAttr.ReplaceAllString(next, "")
		next = reDangerousProtoAttr.ReplaceAllString(next, `${1}"#"`)
		if next == clean {
			break
		}
		clean = next
	}
	return strings.TrimSpace(clean)
}
