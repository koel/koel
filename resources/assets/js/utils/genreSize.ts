export type CountSize = 0 | 1 | 2 | 3 | 4

const NO_GENRE_SIZE: CountSize = 3

export const getCountSize = (count: number, largestCount: number): CountSize => {
  if (count <= 1 || largestCount <= 1) {
    return 0
  }

  const step = Math.floor((Math.log(count) / Math.log(largestCount)) * 4)

  return (1 + Math.min(3, step)) as CountSize
}

export const getLargestGenreSongCount = (genres: Genre[]) =>
  Math.max(0, ...genres.filter(genre => genre.name).map(genre => genre.song_count))

export const getGenreSize = (genre: Genre, largestSongCount: number): CountSize =>
  genre.name ? getCountSize(genre.song_count, largestSongCount) : NO_GENRE_SIZE
