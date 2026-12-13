package values

import (
	"encoding/json/v2"
	"strconv"
)

const defaultFontSize = 13.0

// ThemeProperties are a theme's CSS variables, with the background image as a file name and the font size as a
// number.
type ThemeProperties struct {
	FgColor        string  `json:"--color-fg"`
	BgColor        string  `json:"--color-bg"`
	BgImage        string  `json:"--bg-image"`
	HighlightColor string  `json:"--color-highlight"`
	FontFamily     string  `json:"--font-family"`
	FontSize       float64 `json:"--font-size"`
}

func (properties *ThemeProperties) UnmarshalJSON(data []byte) error {
	type stored ThemeProperties
	decoded := stored{FontSize: defaultFontSize}
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	*properties = ThemeProperties(decoded)

	return nil
}

// FontSizeCSS prints a whole number without decimals, as PHP does.
func (properties ThemeProperties) FontSizeCSS() string {
	if properties.FontSize == 0 {
		return "13.0px"
	}

	return strconv.FormatFloat(properties.FontSize, 'f', -1, 64) + "px"
}
