package images

import (
	"errors"
	"testing"
)

func TestAnSVGKeepsItsDrawingAndLosesEverythingThatRunsOrLoads(t *testing.T) {
	source := `<?xml version="1.0"?>
<!DOCTYPE svg>
<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" viewBox="0 0 10 10" onload="alert(1)">
<script>alert(2)</script>
<style>.a{fill:url(#g)}</style>
<style>@imp<![CDATA[ort url(https://evil.test/a.css);]]></style>
<defs><linearGradient id="g"><stop offset="0" stop-color="red"/></linearGradient></defs>
<a xlink:href="javascript:alert(3)"><rect class="a" width="10" height="10" fill="url(#g)"/></a>
<use href="#g"/>
<image href="https://evil.test/track.png" style="fill:url(https://evil.test/b)"/>
<image href="data:image/png;base64,AAAA"/>
<foreignObject><div xmlns="http://www.w3.org/1999/xhtml">x</div></foreignObject>
<animate attributeName="href" to="javascript:alert(4)"/>
</svg>`

	sanitized, err := sanitizeSVG([]byte(source))
	if err != nil {
		t.Fatal(err)
	}

	expected := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10">

<style>.a{fill:url(#g)}</style>
<style></style>
<defs><linearGradient id="g"><stop offset="0" stop-color="red"></stop></linearGradient></defs>
<a><rect class="a" width="10" height="10" fill="url(#g)"></rect></a>
<use href="#g"></use>
<image></image>
<image href="data:image/png;base64,AAAA"></image>


</svg>`
	if string(sanitized) != expected {
		t.Errorf("the SVG came out as\n%s", sanitized)
	}
}

func TestADocumentThatIsNotAnSVGIsRefused(t *testing.T) {
	for _, document := range []string{`<html><svg></svg></html>`, `<svg xmlns="http://www.w3.org/1999/xhtml"></svg>`} {
		if _, err := sanitizeSVG([]byte(document)); !errors.Is(err, ErrInvalidSVG) {
			t.Errorf("%s was taken, with %v", document, err)
		}
	}
}
