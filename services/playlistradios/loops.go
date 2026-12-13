package playlistradios

import (
	"math"
	"math/rand/v2"

	"app/models"
)

// loopsPlayed is how many full loops over songs of these lengths have played after the elapsed seconds.
func loopsPlayed(lengths []float64, elapsed float64) int64 {
	total := totalLength(lengths)
	if total <= 0 {
		return 0
	}

	return int64(elapsed / total)
}

// locate is the song a loop over songs of these lengths is at after the elapsed seconds, and how far into it.
func locate(lengths []float64, elapsed float64) (int, float64) {
	total := totalLength(lengths)
	if total <= 0 {
		return 0, 0
	}

	position := math.Mod(elapsed, total)
	for index, length := range lengths {
		if position < length {
			return index, position
		}

		position -= max(length, 0)
	}

	return 0, 0
}

func totalLength(lengths []float64) float64 {
	var total float64
	for _, length := range lengths {
		total += max(length, 0)
	}

	return total
}

// playingOrder shuffles each loop differently, yet the same way each time it's asked. A loop never opens with the song
// the one before ended on: the first two songs swap, so the last one stays what the shuffle made it. Two songs keep one
// order.
func playingOrder(radio models.PlaylistRadio, count int, loop int64) []int {
	if count == 2 {
		return shuffledOrder(radio, count, 0)
	}

	order := shuffledOrder(radio, count, loop)
	if count > 2 && loop > 0 && order[0] == shuffledOrder(radio, count, loop-1)[count-1] {
		order[0], order[1] = order[1], order[0]
	}

	return order
}

func shuffledOrder(radio models.PlaylistRadio, count int, loop int64) []int {
	source := rand.NewPCG(uint64(radio.ID), uint64(radio.StartedAt.Unix()+loop))

	return rand.New(source).Perm(count)
}
