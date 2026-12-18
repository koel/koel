package images

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"path"
	"regexp"
	"strings"

	"go.laravel.com/storage"
	"go.laravel.com/str"
)

const (
	svgDataURLPrefix = "data:image/svg+xml;base64,"
	svgNamespace     = "http://www.w3.org/2000/svg"
	xlinkNamespace   = "http://www.w3.org/1999/xlink"
	xmlNamespace     = "http://www.w3.org/XML/1998/namespace"
)

var ErrInvalidSVG = errors.New("the image isn't a valid SVG")

var (
	svgElements = setOf(`a circle clipPath defs desc ellipse feBlend feColorMatrix feComponentTransfer feComposite
		feConvolveMatrix feDiffuseLighting feDisplacementMap feDistantLight feDropShadow feFlood feFuncA feFuncB feFuncG
		feFuncR feGaussianBlur feImage feMerge feMergeNode feMorphology feOffset fePointLight feSpecularLighting
		feSpotLight feTile feTurbulence filter g image line linearGradient marker mask path pattern polygon polyline
		radialGradient rect stop style svg switch symbol text textPath title tspan use`)

	svgAttributes = setOf(`alignment-baseline amplitude azimuth baseFrequency baseline-shift bias class clip clip-path
		clip-rule clipPathUnits color color-interpolation color-interpolation-filters cx cy d diffuseConstant direction
		display divisor dominant-baseline dx dy edgeMode elevation exponent fill fill-opacity fill-rule filter
		filterUnits flood-color flood-opacity font-family font-size font-size-adjust font-stretch font-style
		font-variant font-weight fr fx fy gradientTransform gradientUnits height id in in2 intercept isolation k1 k2 k3
		k4 kernelMatrix kernelUnitLength lengthAdjust letter-spacing lighting-color limitingConeAngle marker-end
		marker-mid marker-start markerHeight markerUnits markerWidth mask maskContentUnits maskUnits method
		mix-blend-mode mode numOctaves offset opacity operator order orient overflow paint-order pathLength
		patternContentUnits patternTransform patternUnits points pointsAtX pointsAtY pointsAtZ preserveAlpha
		preserveAspectRatio primitiveUnits r radius refX refY result rotate rx ry scale seed shape-rendering slope
		spacing specularConstant specularExponent spreadMethod startOffset stdDeviation stitchTiles stop-color
		stop-opacity stroke stroke-dasharray stroke-dashoffset stroke-linecap stroke-linejoin stroke-miterlimit
		stroke-opacity stroke-width style surfaceScale tableValues targetX targetY text-anchor text-decoration
		text-rendering textLength transform transform-origin type unicode-bidi values vector-effect version viewBox
		visibility width word-spacing writing-mode x x1 x2 xChannelSelector xml:lang xml:space y y1 y2
		yChannelSelector z`)

	unsafeCSS      = regexp.MustCompile(`(?i)@import|expression\s*\(|image-set\s*\(|javascript:|\\`)
	cssURL         = regexp.MustCompile(`(?i)url\s*\(\s*['"]?\s*([^'")\s]*)`)
	textEscaper    = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
	embeddedRaster = regexp.MustCompile(`^data:image/(png|jpeg|gif|webp);base64,[A-Za-z0-9+/=\s]*$`)
)

func setOf(names string) map[string]bool {
	set := map[string]bool{}
	for _, name := range strings.Fields(names) {
		set[name] = true
	}

	return set
}

// IsSVG reports whether the stored image is an SVG, which Koel keeps as it is rather than resizing.
func IsSVG(fileName string) bool {
	return strings.EqualFold(path.Ext(fileName), ".svg")
}

func storeSVG(ctx context.Context, source []byte) (string, error) {
	sanitized, err := sanitizeSVG(source)
	if err != nil {
		return "", err
	}

	fileName := str.ULID() + ".svg"
	if err := storage.Use(disk).Put(ctx, key(ctx, fileName), sanitized); err != nil {
		return "", err
	}

	return fileName, nil
}

func sanitizeSVG(source []byte) ([]byte, error) {
	decoder := xml.NewDecoder(bytes.NewReader(source))
	writer := svgWriter{}

	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}

		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrInvalidSVG, err)
		}

		if err := writer.write(token); err != nil {
			return nil, err
		}
	}

	if !writer.hasRoot {
		return nil, ErrInvalidSVG
	}

	return writer.output.Bytes(), nil
}

type svgWriter struct {
	output       bytes.Buffer
	hasRoot      bool
	depth        int
	skippedDepth int
	style        *bytes.Buffer
}

func (writer *svgWriter) write(token xml.Token) error {
	switch token := token.(type) {
	case xml.StartElement:
		return writer.open(token)
	case xml.EndElement:
		writer.close(token)
	case xml.CharData:
		writer.text(token)
	}

	return nil
}

func (writer *svgWriter) open(element xml.StartElement) error {
	if writer.depth == 0 && (writer.hasRoot || element.Name.Local != "svg") {
		return ErrInvalidSVG
	}

	if writer.skippedDepth > 0 || writer.style != nil || !isSVGElement(element.Name) {
		writer.skippedDepth++

		return nil
	}

	writer.hasRoot = true
	writer.depth++

	if element.Name.Local == "style" {
		writer.style = &bytes.Buffer{}
	}

	writer.output.WriteString("<" + element.Name.Local)
	if writer.depth == 1 {
		writer.output.WriteString(` xmlns="` + svgNamespace + `"`)
	}

	writer.writeAttributes(element)
	writer.output.WriteString(">")

	return nil
}

func (writer *svgWriter) writeAttributes(element xml.StartElement) {
	written := map[string]bool{}

	for _, attribute := range element.Attr {
		name := attributeName(attribute.Name)
		if written[name] || !isSafeAttribute(element.Name.Local, name, attribute.Value) {
			continue
		}

		written[name] = true
		writer.output.WriteString(" " + name + `="`)
		_ = xml.EscapeText(&writer.output, []byte(attribute.Value))
		writer.output.WriteString(`"`)
	}
}

func (writer *svgWriter) close(element xml.EndElement) {
	if writer.skippedDepth > 0 {
		writer.skippedDepth--

		return
	}

	if writer.style != nil {
		if isSafeCSS(writer.style.String()) {
			_, _ = textEscaper.WriteString(&writer.output, writer.style.String())
		}
		writer.style = nil
	}

	writer.depth--
	writer.output.WriteString("</" + element.Name.Local + ">")
}

func (writer *svgWriter) text(text xml.CharData) {
	switch {
	case writer.skippedDepth > 0 || writer.depth == 0:
	case writer.style != nil:
		writer.style.Write(text)
	default:
		_, _ = textEscaper.WriteString(&writer.output, string(text))
	}
}

func isSVGElement(name xml.Name) bool {
	return (name.Space == svgNamespace || name.Space == "") && svgElements[name.Local]
}

func attributeName(name xml.Name) string {
	switch {
	case name.Space == "":
		return name.Local
	case name.Space == xlinkNamespace && name.Local == "href":
		return "href"
	case name.Space == xmlNamespace:
		return "xml:" + name.Local
	}

	return ""
}

func isSafeAttribute(element, name, value string) bool {
	if name == "href" {
		return isLocalReference(element, value)
	}

	return svgAttributes[name] && isSafeCSS(value)
}

func isLocalReference(element, value string) bool {
	value = strings.TrimSpace(value)

	return strings.HasPrefix(value, "#") || (element == "image" && embeddedRaster.MatchString(value))
}

func isSafeCSS(css string) bool {
	if unsafeCSS.MatchString(css) {
		return false
	}

	for _, match := range cssURL.FindAllStringSubmatch(css, -1) {
		if !strings.HasPrefix(match[1], "#") {
			return false
		}
	}

	return true
}
