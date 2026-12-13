package unit_test

import (
	"testing"

	"app/support"
)

func TestRichTextKeepsOnlyTheMarkupADescriptionMayUse(t *testing.T) {
	for html, want := range map[string]string{
		`<p onclick="x()">Hi <strong>there</strong></p><script>alert(1)</script>`: `<p>Hi <strong>there</strong></p>`,
		`<a href="https://koel.dev">Koel</a>`:                                     `<a href="https://koel.dev">Koel</a>`,
		`<a href="javascript:alert(1)">Koel</a>`:                                  `<a>Koel</a>`,
		`<table><tr><td>Cell</td></tr></table>`:                                   `Cell`,
	} {
		if got := support.SanitizeRichText(html); got == nil || *got != want {
			t.Errorf("%s became %v, want %s", html, got, want)
		}
	}

	if got := support.SanitizeRichText(" <p></p><br>\n"); got != nil {
		t.Errorf("markup without text became %q", *got)
	}
}
