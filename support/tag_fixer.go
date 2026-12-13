package support

import "golang.org/x/text/encoding/simplifiedchinese"

// FixTag gives Chinese tags that a player saved as Latin-1 their text back.
func FixTag(value string) string {
	if fixed, ok := recoverFromDoubleMojibake(value); ok {
		return fixed
	}

	return value
}

func recoverFromDoubleMojibake(value string) (string, bool) {
	runes := []rune(value)
	bytes := make([]byte, len(runes))
	for i, character := range runes {
		if character > 0xFF {
			return "", false
		}

		bytes[i] = byte(character)
	}

	if !looksLikeCJKBytes(bytes) {
		return "", false
	}

	decoded, err := simplifiedchinese.GB18030.NewDecoder().Bytes(bytes)
	if err != nil {
		return "", false
	}

	return string(decoded), true
}

func looksLikeCJKBytes(bytes []byte) bool {
	highCount := 0

	for i := 0; i < len(bytes); {
		if bytes[i] < 0x80 {
			i++

			continue
		}

		if i+1 >= len(bytes) || bytes[i+1] < 0x80 {
			return false
		}

		highCount += 2
		i += 2
	}

	return highCount >= 4
}
