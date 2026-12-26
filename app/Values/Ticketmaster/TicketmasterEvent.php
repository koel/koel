<?php

namespace App\Values\Ticketmaster;

use Carbon\Carbon;
use Illuminate\Contracts\Support\Arrayable;
use Illuminate\Support\Arr;

readonly class TicketmasterEvent implements Arrayable
{
    private const string DATE_FORMAT = 'D, j M Y';
    private const string DATE_TIME_FORMAT = 'D, j M Y, H:i';

    private function __construct(
        public string $id,
        public string $name,
        public string $url,
        public string $image,
        public ?string $start,
        public ?string $end,
        public TicketmasterVenue $venue,
    ) {}

    public static function fromArray(array $data): self
    {
        return new static(
            id: Arr::get($data, 'id', ''),
            name: Arr::get($data, 'name', ''),
            url: Arr::get($data, 'url', ''),
            image: Arr::get($data, 'images.0.url', ''),
            start: self::tryParseDate(Arr::get($data, 'dates.start', [])),
            end: self::tryParseDate(Arr::get($data, 'dates.end', [])),
            venue: TicketmasterVenue::fromArray(Arr::get($data, '_embedded.venues.0', [])),
        );
    }

    public static function make(
        string $id,
        string $name,
        string $url,
        string $image,
        ?string $start,
        ?string $end,
        TicketmasterVenue $venue,
    ): self {
        return new static(id: $id, name: $name, url: $url, image: $image, start: $start, end: $end, venue: $venue);
    }

    public function startsAt(): ?Carbon
    {
        if (!$this->start) {
            return null;
        }

        return str_contains($this->start, ':')
            ? Carbon::createFromFormat(self::DATE_TIME_FORMAT, $this->start)
            : Carbon::createFromFormat('!' . self::DATE_FORMAT, $this->start);
    }

    private static function tryParseDate(array $dateData): ?string
    {
        if (!$dateData) {
            return null;
        }

        if (Arr::get($dateData, 'localTime')) {
            return Carbon::createFromFormat(
                'Y-m-d H:i:s',
                Arr::get($dateData, 'localDate') . ' ' . Arr::get($dateData, 'localTime'),
            )->format(self::DATE_TIME_FORMAT);
        }

        return Carbon::createFromFormat('Y-m-d', Arr::get($dateData, 'localDate'))->format(self::DATE_FORMAT);
    }

    /** @inheritdoc */
    public function toArray(): array
    {
        return [
            'id' => $this->id,
            'name' => $this->name,
            'url' => $this->url,
            'image' => $this->image,
            'dates' => [
                'start' => $this->start,
                'end' => $this->end,
            ],
            'venue' => $this->venue->toArray(),
        ];
    }
}
