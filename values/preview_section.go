package values

const maxPreviewSeconds = 30.0

// PreviewSection is the short cut from the middle of a song that embeds may play instead of the whole song.
type PreviewSection struct {
	Start    float64
	Duration float64
}

func PreviewSectionOf(songLength float64) PreviewSection {
	latestStart := max(songLength-maxPreviewSeconds, 0)

	return PreviewSection{
		Start:    min(songLength/3, latestStart),
		Duration: min(songLength, maxPreviewSeconds),
	}
}
