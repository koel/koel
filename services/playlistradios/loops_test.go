package playlistradios

import (
	"errors"
	"slices"
	"testing"
	"time"

	"app/models"
	"app/values"
)

func TestALoopIsWhereTheClockSaysItIs(t *testing.T) {
	for _, test := range []struct {
		lengths []float64
		elapsed float64
		loops   int64
		song    int
		offset  float64
	}{
		{[]float64{100, 50, 30}, 0, 0, 0, 0},
		{[]float64{100, 50, 30}, 120, 0, 1, 20},
		{[]float64{100, 50, 30}, 180*3 + 10, 3, 0, 10},
		{[]float64{0, 60, 0, 40}, 70, 0, 3, 10},
		{[]float64{0, 0}, 10, 0, 0, 0},
	} {
		song, offset := locate(test.lengths, test.elapsed)
		if loops := loopsPlayed(test.lengths, test.elapsed); loops != test.loops || song != test.song || offset != test.offset {
			t.Errorf("%v after %v seconds: loop %d, song %d at %v", test.lengths, test.elapsed, loops, song, offset)
		}
	}
}

func TestEachLoopShufflesAnewWithoutRepeatingASongAcrossLoops(t *testing.T) {
	for start := range int64(200) {
		radio := models.PlaylistRadio{ID: 1, StartedAt: time.Unix(start, 0)}
		for count := 2; count < 12; count++ {
			previous, next := playingOrder(radio, count, 4), playingOrder(radio, count, 5)
			if previous[count-1] == next[0] || !slices.Equal(next, playingOrder(radio, count, 5)) {
				t.Fatalf("loops of %d songs started at %d play %v, then %v", count, start, previous, next)
			}

			slices.Sort(next)
			for index, song := range next {
				if index != song {
					t.Fatalf("a loop of %d songs plays %v", count, next)
				}
			}
		}
	}

	radio := models.PlaylistRadio{ID: 1}
	if slices.Equal(playingOrder(radio, 50, 0), playingOrder(radio, 50, 1)) {
		t.Fatal("two loops play the same order")
	}
}

func TestTheBitRateIsOneThatMP3Supports(t *testing.T) {
	for configured, want := range map[int]int{128: 128, 150: 160, 10: 32, 1000: 320} {
		if got := mp3BitRate(configured); got != want {
			t.Errorf("%d became %d", configured, got)
		}
	}
}

func TestAStationStaysFourSecondsAhead(t *testing.T) {
	pacer := newPacer(128)
	pacer.sent = 16_000 * 10

	if early, late := pacer.delay(time.Second), pacer.delay(7*time.Second); early != 5*time.Second || late != 0 {
		t.Fatalf("waits %s, then %s", early, late)
	}
}

func TestAWarningNeverHasTheLinkToASong(t *testing.T) {
	source := values.RedirectSource("https://music.example.com/song.mp3?signature=secret&expires=1")

	logged := withoutLink(errors.New("ffmpeg -i '"+source.RedirectURL+"' - failed"), source)

	if logged != "ffmpeg -i 'https://music.example.com/song.mp3' - failed" {
		t.Fatalf("the warning says %s", logged)
	}
}
