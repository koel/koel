const models: SmartPlaylistModel[] = [
  {
    name: 'title',
    type: 'text',
    label: 'Title',
  },
  {
    name: 'album.name',
    type: 'text',
    label: 'Album',
  },
  {
    name: 'artist.name',
    type: 'text',
    label: 'Artist',
  },
  {
    name: 'genre',
    type: 'text',
    label: 'Genre',
  },
  {
    name: 'year',
    type: 'number',
    label: 'Year',
  },
  {
    name: 'rating',
    type: 'rating',
    label: 'Rating',
  },
  {
    name: 'favorite',
    type: 'boolean',
    label: 'Favorite',
  },
  {
    name: 'playlist',
    type: 'playlist',
    label: 'Playlist',
  },
  {
    name: 'tag',
    type: 'tag',
    label: 'Tag',
  },
  {
    name: 'interactions.play_count',
    type: 'number',
    label: 'Play Count',
  },
  {
    name: 'interactions.last_played_at',
    type: 'date',
    label: 'Last Played',
  },
  {
    name: 'length',
    type: 'number',
    label: 'Length',
    unit: 'seconds',
  },
  {
    name: 'created_at',
    type: 'date',
    label: 'Date Added',
  },
  {
    name: 'updated_at',
    type: 'date',
    label: 'Date Modified',
  },
]

export default models
