<?php

namespace App\Values\Scanning;

use App\Helpers\Encoding\TagFixer;
use App\Helpers\MbidReader;
use App\Helpers\SortTitle;
use App\Helpers\SyncedLyricsConverter;
use App\Models\Album;
use App\Models\Artist;
use Illuminate\Contracts\Support\Arrayable;
use Illuminate\Support\Arr;
use Illuminate\Support\Facades\File;
use Illuminate\Support\Str;

class ScanInformation implements Arrayable
{
    public const string FILE_HASH_ALGORITHM = 'xxh128';

    private function __construct(
        public ?string $title,
        public ?string $titleSort,
        public ?string $albumName,
        public ?string $artistName,
        public ?string $albumArtistName,
        public ?string $mbid,
        public ?string $albumMbid,
        public ?string $artistMbid,
        public ?string $albumArtistMbid,
        public ?int $track,
        public ?string $trackLabel,
        public ?int $disc,
        public ?int $year,
        public ?string $genre,
        public ?string $lyrics,
        public ?float $length,
        public ?array $cover,
        public ?string $path,
        public ?string $hash,
        public ?int $mTime,
        public ?string $mimeType,
        public ?int $fileSize,
    ) {}

    public static function fromGetId3Info(array $info, string $path, ?string $originalFileName = null): self
    {
        // We prefer ID3v2 tags over ID3v1 tags.
        $tags = array_merge(
            Arr::get($info, 'tags.id3v1', []),
            Arr::get($info, 'tags.id3v2', []),
            Arr::get($info, 'comments', []),
            Arr::get($info, 'tags.vorbiscomment', []),
        );

        $comments = Arr::get($info, 'comments', []);

        $albumArtistName = TagFixer::fix(self::getTag($tags, ['albumartist', 'album_artist', 'album artist', 'band']));

        // If the song is explicitly marked as a compilation but there's no album artist name, use the umbrella
        // "Various Artists" artist.
        $isCompilation = filter_var(
            self::getTag($tags, ['part_of_a_compilation', 'compilation']),
            FILTER_VALIDATE_BOOLEAN,
        );

        if (!$albumArtistName && $isCompilation) {
            $albumArtistName = Artist::VARIOUS_NAME;
        }

        $cover = [self::getTag($comments, 'cover', null)];

        if ($cover[0] === null) {
            $cover = self::getTag($comments, 'picture', []);
        }

        $syncedLyrics = SyncedLyricsConverter::fromSyltFrames(Arr::wrap(Arr::get($info, 'id3v2.SYLT', [])));

        $lyrics = $syncedLyrics ?: html_entity_decode(TagFixer::fix(self::getTag($tags, [
            'unsynchronised_lyric',
            'unsychronised_lyric',
            'unsyncedlyrics',
            'lyrics',
        ])));

        $trackTag = (string) self::getTag($tags, ['track', 'tracknumber', 'track_number']);
        $trackLabel = self::getVinylTrackLabel($trackTag);

        return new self(
            title: html_entity_decode(TagFixer::fix(self::getTag(
                $tags,
                'title',
                pathinfo($originalFileName ?? $path, PATHINFO_FILENAME),
            ))),
            titleSort: self::getTitleSortTag($tags),
            albumName: html_entity_decode(TagFixer::fix(self::getTag($tags, 'album', Album::UNKNOWN_NAME))),
            artistName: html_entity_decode(TagFixer::fix(self::getTag($tags, 'artist', Artist::UNKNOWN_NAME))),
            albumArtistName: html_entity_decode($albumArtistName),
            mbid: MbidReader::getRecordingMbid($info, $tags),
            albumMbid: MbidReader::getAlbumMbid($tags),
            artistMbid: MbidReader::getArtistMbid($tags),
            albumArtistMbid: MbidReader::getAlbumArtistMbid($tags),
            track: $trackLabel ? (int) preg_replace('/\D/', '', $trackLabel) : (int) $trackTag,
            trackLabel: $trackLabel,
            disc: (int) self::getTag($tags, ['discnumber', 'disc_number', 'part_of_a_set'], 1),
            year: (int) self::getTag($tags, ['year', 'date', 'creation_date']) ?: null,
            genre: TagFixer::fix(self::getTag($tags, 'genre')),
            lyrics: $lyrics,
            length: (float) Arr::get($info, 'playtime_seconds'),
            cover: $cover,
            path: $path,
            hash: File::hash($path, self::FILE_HASH_ALGORITHM),
            mTime: get_mtime($path),
            mimeType: Str::lower(Arr::get($info, 'mime_type')) ?: 'audio/mpeg',
            fileSize: File::size($path),
        );
    }

    public static function make(
        ?string $title = null,
        ?string $titleSort = null,
        ?string $albumName = null,
        ?string $artistName = null,
        ?string $albumArtistName = null,
        ?string $mbid = null,
        ?string $albumMbid = null,
        ?string $artistMbid = null,
        ?string $albumArtistMbid = null,
        ?int $track = null,
        ?string $trackLabel = null,
        ?int $disc = null,
        ?int $year = null,
        ?string $genre = null,
        ?string $lyrics = null,
        ?float $length = null,
        ?array $cover = null,
        ?string $path = null,
        ?string $hash = null,
        ?int $mTime = null,
        ?string $mimeType = null,
        ?int $fileSize = null,
    ): self {
        return new self(
            title: $title,
            titleSort: $titleSort,
            albumName: $albumName,
            artistName: $artistName,
            albumArtistName: $albumArtistName,
            mbid: $mbid,
            albumMbid: $albumMbid,
            artistMbid: $artistMbid,
            albumArtistMbid: $albumArtistMbid,
            track: $track,
            trackLabel: $trackLabel,
            disc: $disc,
            year: $year,
            genre: $genre,
            lyrics: $lyrics,
            length: $length,
            cover: $cover,
            path: $path,
            hash: $hash,
            mTime: $mTime,
            mimeType: $mimeType,
            fileSize: $fileSize,
        );
    }

    /** @param array<mixed> $tags */
    private static function getTitleSortTag(array $tags): ?string
    {
        $titleSort = SortTitle::clean(html_entity_decode(TagFixer::fix(self::getTag($tags, [
            'title_sort_order',
            'titlesort',
            'sort_title',
        ]))));

        return $titleSort !== '' ? $titleSort : null;
    }

    private static function getVinylTrackLabel(string $trackTag): ?string
    {
        return preg_match('/^([a-z]{1,2}\d{0,3})(\/\d+)?$/i', $trackTag, $matches) ? $matches[1] : null;
    }

    private static function getTag(array $arr, string|array $keys, array|string|int|null $default = ''): mixed
    {
        foreach (Arr::wrap($keys) as $name) {
            $value = Arr::get($arr, $name . '.0');

            if ($value) {
                break;
            }
        }

        return $value ?? $default;
    }

    /** @inheritdoc */
    public function toArray(): array
    {
        return [
            'title' => $this->title,
            'title_sort' => $this->titleSort,
            'album' => $this->albumName,
            'artist' => $this->artistName,
            'albumartist' => $this->albumArtistName,
            'mbid' => $this->mbid,
            'album_mbid' => $this->albumMbid,
            'artist_mbid' => $this->artistMbid,
            'albumartist_mbid' => $this->albumArtistMbid,
            'track' => $this->track,
            'track_label' => $this->trackLabel,
            'disc' => $this->disc,
            'year' => $this->year,
            'genre' => $this->genre,
            'lyrics' => $this->lyrics,
            'length' => $this->length,
            'cover' => $this->cover,
            'path' => $this->path,
            'hash' => $this->hash,
            'mtime' => $this->mTime,
            'mime_type' => $this->mimeType,
            'file_size' => $this->fileSize,
        ];
    }
}
