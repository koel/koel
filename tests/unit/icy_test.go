package unit_test

import (
	"bytes"
	"io"
	"slices"
	"strings"
	"testing"
	"testing/iotest"

	"app/services/icy"
)

func TestTitlesMixedIntoAudioAreReadBackOnceEach(t *testing.T) {
	var stream bytes.Buffer
	writer := icy.NewWriter(&stream, 4)
	long := strings.Repeat("é", 3000)
	for _, segment := range [][2]string{{"abcdef", "First - Don't"}, {"gh", "First - Don't"}, {"ijklm", "Second"}, {"nopq", "  "}, {"rstu", long}} {
		if err := writer.WriteAudio([]byte(segment[0]), segment[1]); err != nil {
			t.Fatal(err)
		}
	}

	var titles []string
	reader := icy.NewReader(iotest.OneByteReader(&stream), 4, func(title string) { titles = append(titles, title) })
	audio, err := io.ReadAll(reader)

	if string(audio) != "abcdefghijklmnopqrstu" || err != nil {
		t.Fatalf("got the audio %q, %v", audio, err)
	}
	if !slices.Equal(titles, []string{"First - Don't", "Second", long[:4064/2*2]}) {
		t.Fatalf("got the titles %q", titles)
	}
}
