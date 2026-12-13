package playlistradios

import "time"

// burstSeconds is how far a station runs ahead of real time. A listener who tunes in gets this much audio at once, so
// playback starts right away.
const burstSeconds = 4

// mp3BitRates are the constant rates an MP3 stream can have, in kilobits per second.
var mp3BitRates = []int{32, 40, 48, 56, 64, 80, 96, 112, 128, 160, 192, 224, 256, 320}

// mp3BitRate is the supported rate nearest to the configured one.
func mp3BitRate(configured int) int {
	nearest := mp3BitRates[0]
	for _, rate := range mp3BitRates {
		if max(rate, configured)-min(rate, configured) < max(nearest, configured)-min(nearest, configured) {
			nearest = rate
		}
	}

	return nearest
}

func bytesPerSecond(bitRate int) int {
	return bitRate * 1000 / 8
}

// pacer keeps a station sending at the speed its audio plays.
type pacer struct {
	started        time.Time
	bytesPerSecond int
	sent           int64
}

func newPacer(bitRate int) *pacer {
	return &pacer{started: time.Now(), bytesPerSecond: bytesPerSecond(bitRate)}
}

// delay is how long to wait before sending more, at the given time since the station started.
func (pacer *pacer) delay(elapsed time.Duration) time.Duration {
	playsFor := time.Duration(float64(pacer.sent) / float64(pacer.bytesPerSecond) * float64(time.Second))

	return max(0, playsFor-elapsed-burstSeconds*time.Second)
}
