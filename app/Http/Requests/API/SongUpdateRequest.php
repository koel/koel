<?php

namespace App\Http\Requests\API;

use App\Models\Song;
use App\Values\Song\SongUpdateData;
use Illuminate\Validation\Rule;

/**
 * @property-read array<string> $songs
 * @property-read array<mixed> $data
 */
class SongUpdateRequest extends Request
{
    /** @inheritdoc */
    public function rules(): array
    {
        return [
            'data' => [Rule::required(), Rule::array()],
            'songs' => [Rule::required(), Rule::array(), Rule::exists(Song::class, 'id')->whereNull('podcast_id')],
        ];
    }

    public function toDto(): SongUpdateData
    {
        return SongUpdateData::make(
            title: $this->input('data.title'),
            artistName: $this->input('data.artist_name'),
            albumName: $this->input('data.album_name'),
            albumArtistName: $this->has('data.album_artist_name')
                ? (string) $this->input('data.album_artist_name')
                : null,
            track: (int) $this->input('data.track'),
            disc: $this->filled('data.disc') ? (int) $this->input('data.disc') : null,
            genre: $this->input('data.genre'),
            year: $this->filled('data.year') ? (int) $this->input('data.year') : null,
            lyrics: $this->input('data.lyrics'),
        );
    }
}
