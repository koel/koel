<?php

namespace App\Values\Album;

use App\Services\RichTextSanitizer;
use Illuminate\Contracts\Support\Arrayable;
use Illuminate\Support\Arr;

final class AlbumInformation implements Arrayable
{
    public const array JSON_STRUCTURE = [
        'url',
        'cover',
        'wiki' => [
            'summary',
            'full',
        ],
        'tracks' => [
            '*' => [
                'title',
                'length',
                'url',
            ],
        ],
    ];

    private function __construct(
        public ?string $url,
        public ?string $cover,
        public array $wiki,
        public array $tracks,
    ) {
        $sanitizer = new RichTextSanitizer();

        $this->wiki['summary'] = $sanitizer->sanitize($this->wiki['summary']) ?? '';
        $this->wiki['full'] = $sanitizer->sanitize($this->wiki['full']) ?? '';
    }

    public static function make(
        ?string $url = null,
        ?string $cover = null,
        array $wiki = ['summary' => '', 'full' => ''],
        array $tracks = [],
    ): self {
        return new self($url, $cover, $wiki, $tracks);
    }

    public function withDescription(string $description): self
    {
        return new self($this->url, $this->cover, ['summary' => $description, 'full' => $description], $this->tracks);
    }

    public function withCover(string $cover): self
    {
        return new self($this->url, $cover, $this->wiki, $this->tracks);
    }

    public static function fromWikipediaSummary(array $summary): self
    {
        return new self(
            url: Arr::get($summary, 'content_urls.desktop.page'),
            cover: Arr::get($summary, 'thumbnail.source'),
            wiki: [
                'summary' => Arr::get($summary, 'extract', ''),
                'full' => Arr::get($summary, 'extract_html', ''),
            ],
            tracks: [],
        );
    }

    public function withMusicBrainzTracks(array $tracks): self
    {
        $self = clone $this;

        $self->tracks = collect($tracks)->map(static function (array $track): array {
            $recordingMbid = Arr::get($track, 'recording.id');

            return [
                'title' => Arr::get($track, 'title'),
                'length' => (int) Arr::get($track, 'length', 0) / 1000, // MusicBrainz length is in milliseconds
                'url' => $recordingMbid ? "https://musicbrainz.org/recording/$recordingMbid" : null,
            ];
        })->toArray();

        return $self;
    }

    /** @inheritdoc */
    public function toArray(): array
    {
        return [
            'url' => $this->url,
            'cover' => $this->cover,
            'wiki' => $this->wiki,
            'tracks' => $this->tracks,
        ];
    }
}
