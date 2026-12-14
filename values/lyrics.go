package values

import (
	"cmp"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var (
	offsetTag = regexp.MustCompile(`(?i)^\s*\[offset:\s*([+-]?\d+)\s*]\s*$`)
	timedLine = regexp.MustCompile(`^\s*((?:\[\d{1,2}:\d{2}(?:[.:]\d{1,3})?]\s*)+)(.*)$`)
	timeTag   = regexp.MustCompile(`\[(\d{1,2}):(\d{2})(?:[.:](\d{1,3}))?]`)
)

// LyricsLine has the millisecond it starts at when the lyrics are synced.
type LyricsLine struct {
	Start *int64 `json:"start,omitzero"`
	Value string `json:"value"`
}

// Lyrics are synced when they carry the time tags of an LRC file.
type Lyrics struct {
	IsSynced bool
	Offset   int64
	Lines    []LyricsLine
}

// ParseLyrics repeats a line with several time tags at each of them, and drops untagged lines of synced lyrics.
func ParseLyrics(text string) Lyrics {
	var lyrics Lyrics
	var timed []LyricsLine

	text = strings.TrimSpace(text)
	if text == "" {
		return lyrics
	}

	for line := range strings.SplitSeq(text, "\n") {
		line = strings.TrimSuffix(line, "\r")

		if tag := offsetTag.FindStringSubmatch(line); tag != nil {
			lyrics.Offset, _ = strconv.ParseInt(tag[1], 10, 64)
		} else if parts := timedLine.FindStringSubmatch(line); parts != nil {
			for _, tag := range timeTag.FindAllStringSubmatch(parts[1], -1) {
				timed = append(timed, LyricsLine{Start: new(startOfTag(tag)), Value: strings.TrimSpace(parts[2])})
			}
		} else {
			lyrics.Lines = append(lyrics.Lines, LyricsLine{Value: line})
		}
	}

	if len(timed) > 0 {
		slices.SortStableFunc(timed, func(a, b LyricsLine) int { return cmp.Compare(*a.Start, *b.Start) })
		lyrics.IsSynced, lyrics.Lines = true, timed
	}

	return lyrics
}

func startOfTag(tag []string) int64 {
	minutes, _ := strconv.ParseInt(tag[1], 10, 64)
	seconds, _ := strconv.ParseInt(tag[2], 10, 64)
	milliseconds, _ := strconv.ParseInt((tag[3] + "000")[:3], 10, 64)

	return (minutes*60+seconds)*1000 + milliseconds
}
