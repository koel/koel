package support

import (
	"testing"
)

func TestRichTextKeepsOnlyTheMarkupADescriptionMayUse(t *testing.T) {
	for html, want := range map[string]string{
		`<p onclick="x()">Hi <strong>there</strong></p><script>alert(1)</script>`: `<p>Hi <strong>there</strong></p>`,
		`<a href="https://koel.dev">Koel</a>`:                                     `<a href="https://koel.dev">Koel</a>`,
		`<a href="javascript:alert(1)">Koel</a>`:                                  `<a>Koel</a>`,
		`<table><tr><td>Cell</td></tr></table>`:                                   `Cell`,
	} {
		if got := SanitizeRichText(html); got == nil || *got != want {
			t.Errorf("%s became %v, want %s", html, got, want)
		}
	}

	if got := SanitizeRichText(" <p></p><br>\n"); got != nil {
		t.Errorf("markup without text became %q", *got)
	}
}
