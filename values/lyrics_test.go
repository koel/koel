package values

import (
	"reflect"
	"testing"
)

func TestLyricsWithTimeTagsAreSyncedAndInOrder(t *testing.T) {
	got := ParseLyrics("[ti:Song]\r\n[offset:+250]\r\n[00:12.5][00:01]Hello\r\n[01:05:25] World")

	want := Lyrics{IsSynced: true, Offset: 250, Lines: []LyricsLine{
		{Start: new(int64(1_000)), Value: "Hello"},
		{Start: new(int64(12_500)), Value: "Hello"},
		{Start: new(int64(65_250)), Value: "World"},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestLyricsWithoutTimeTagsKeepTheirLines(t *testing.T) {
	got := ParseLyrics("First\n\nSecond\n")

	want := Lyrics{Lines: []LyricsLine{{Value: "First"}, {Value: ""}, {Value: "Second"}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
