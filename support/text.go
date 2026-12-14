package support

import "unicode/utf8"

// TruncateToBytes cuts the text to at most size bytes, without splitting a character.
func TruncateToBytes(text string, size int) string {
	if len(text) <= size {
		return text
	}

	for !utf8.RuneStart(text[size]) {
		size--
	}

	return text[:size]
}
