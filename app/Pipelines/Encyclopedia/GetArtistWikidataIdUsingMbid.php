<?php

namespace App\Pipelines\Encyclopedia;

use App\Http\Integrations\MusicBrainz\MusicBrainzConnector;
use App\Http\Integrations\MusicBrainz\Requests\GetArtistUrlRelationshipsRequest;
use Closure;
use Illuminate\Support\Arr;
use Illuminate\Support\Str;

class GetArtistWikidataIdUsingMbid
{
    use TriesRemember;

    public function __construct(
        private readonly MusicBrainzConnector $connector,
    ) {}

    public function __invoke(?string $mbid, Closure $next): mixed
    {
        if (!$mbid) {
            return $next(null);
        }

        $wikidataId = self::tryRememberForever(
            key: cache_key('artist wikidata id from mbid', $mbid),
            nothingFoundTtl: now()->addWeek(),
            callback: function () use ($mbid): ?string {
                $wikidata = collect(Arr::where(
                    $this->connector->send(new GetArtistUrlRelationshipsRequest($mbid))->json('relations', []),
                    static fn ($relation): bool => $relation['type'] === 'wikidata',
                ))->first();

                return $wikidata ? Str::afterLast(Arr::get($wikidata, 'url.resource'), '/') : null; // 'https://www.wikidata.org/wiki/Q461269'
            },
        );

        return $next($wikidataId);
    }
}
