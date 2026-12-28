package article

import (
	"strings"
	"testing"
)

func TestSanitizeHTML(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		wantSubstr []string
		forbid     []string
	}{
		{
			name:       "preserves safe Tiptap HTML",
			input:      `<h2>หัวข้อ</h2><p>เนื้อหา <strong>ตัวหนา</strong> และ <a href="https://artsgoz.com">ลิงก์</a></p><img src="https://cdn.artsgoz.com/img.webp" alt="cover">`,
			wantSubstr: []string{"<h2>หัวข้อ</h2>", "<strong>ตัวหนา</strong>", `href="https://artsgoz.com"`, `<img src="https://cdn.artsgoz.com/img.webp"`},
		},
		{
			name:       "strips script tags and inline event handlers",
			input:      `<p onclick="alert(1)">Hello</p><script>fetch("https://evil.test")</script><img src="x" onerror="alert(2)">`,
			wantSubstr: []string{"<p>Hello</p>", `<img src="x">`},
			forbid:     []string{"<script", "alert(", "onclick", "onerror"},
		},
		{
			name:       "neutralizes javascript URI and removes iframe",
			input:      `<a href="javascript:alert(1)">click</a><iframe src="https://evil.test"></iframe>`,
			wantSubstr: []string{`href="#"`},
			forbid:     []string{"javascript:", "<iframe"},
		},
		{
			name:   "handles nested script tag bypass attempt",
			input:  `<scr<script>ipt>alert(1)</scr</script>ipt><p>ok</p>`,
			forbid: []string{"<script"},
		},
		{
			name:   "script-only content becomes empty",
			input:  `<script>alert(1)</script>`,
			forbid: []string{"<script", "alert"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := SanitizeHTML(tc.input)
			for _, sub := range tc.wantSubstr {
				if !strings.Contains(got, sub) {
					t.Errorf("expected sanitized HTML %q to contain %q", got, sub)
				}
			}
			for _, bad := range tc.forbid {
				if strings.Contains(strings.ToLower(got), strings.ToLower(bad)) {
					t.Errorf("expected sanitized HTML %q NOT to contain %q", got, bad)
				}
			}
		})
	}
}
