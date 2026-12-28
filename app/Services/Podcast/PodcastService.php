<?php

namespace App\Services\Podcast;

use App\Events\UserUnsubscribedFromPodcast;
use App\Exceptions\ApplePodcastsFeedNotFoundException;
use App\Exceptions\FailedToParsePodcastFeedException;
use App\Exceptions\UserAlreadySubscribedToPodcastException;
use App\Helpers\SortTitle;
use App\Helpers\Uuid;
use App\Models\Podcast;
use App\Models\PodcastUserPivot;
use App\Models\Song as Episode;
use App\Models\User;
use App\Repositories\PodcastRepository;
use App\Repositories\SongRepository;
use App\Services\Integrations\ITunesService;
use App\Services\Network\Network;
use App\Services\Network\SafeHttp;
use App\Services\TagService;
use Carbon\Carbon;
use GuzzleHttp\Client;
use GuzzleHttp\RedirectMiddleware;
use GuzzleHttp\RequestOptions;
use Illuminate\Support\Arr;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Log;
use Illuminate\Support\Str;
use Illuminate\Support\Uri;
use PhanAn\Poddle\Poddle;
use PhanAn\Poddle\Values\Episode as EpisodeValue;
use PhanAn\Poddle\Values\EpisodeCollection;
use Psr\Http\Client\ClientInterface;
use Throwable;
use Webmozart\Assert\Assert;

// @mago-ignore lint:cyclomatic-complexity
class PodcastService
{
    public function __construct(
        private readonly PodcastRepository $podcastRepository,
        private readonly SongRepository $songRepository,
        private readonly Network $network,
        private readonly SafeHttp $http,
        private readonly ITunesService $iTunesService,
        private readonly TagService $tagService,
        private readonly ?ClientInterface $client = null,
    ) {}

    public function addPodcast(string $url, User $user): Podcast
    {
        // Since downloading and parsing a feed can be time-consuming, try setting the execution time to 5 minutes
        // @mago-ignore lint:no-ini-set,no-error-control-operator
        @ini_set('max_execution_time', 300);

        $url = $this->resolveFeedUrl($url);
        $podcast = $this->podcastRepository->findOneByUrl($url);

        if ($podcast) {
            if ($this->isPodcastObsolete($podcast)) {
                rescue(fn (): Podcast => $this->refreshPodcast($podcast));
            }

            $this->subscribeUserToPodcast($user, $podcast);

            return $podcast;
        }

        try {
            $parser = $this->createParser($url);
            $channel = $parser->getChannel();

            return DB::transaction(function () use ($url, $podcast, $parser, $channel, $user) {
                /** @var Podcast $podcast */
                $podcast = Podcast::query()->create([
                    'url' => $url,
                    'title' => $channel->title,
                    'description' => $channel->description,
                    'author' => $channel->metadata->author,
                    'link' => $channel->link,
                    'language' => $channel->language,
                    'explicit' => $channel->explicit,
                    'image' => $channel->image,
                    'categories' => $channel->categories,
                    'metadata' => $channel->metadata,
                    'added_by' => $user->id,
                    'last_synced_at' => now(),
                ]);

                $this->synchronizeEpisodes($podcast, $parser->getEpisodes(true));
                $this->subscribeUserToPodcast($user, $podcast);

                return $podcast;
            });
        } catch (UserAlreadySubscribedToPodcastException $exception) {
            throw $exception;
        } catch (Throwable $exception) {
            Log::error($exception);
            throw FailedToParsePodcastFeedException::create($url, $exception);
        }
    }

    /**
     * Turn an Apple Podcasts link (podcasts.apple.com/…/id123) into its RSS feed URL; other URLs pass through as-is.
     */
    private function resolveFeedUrl(string $url): string
    {
        $uri = Uri::of($url);

        if (!in_array($uri->host(), ['podcasts.apple.com', 'itunes.apple.com'], true)) {
            return $url;
        }

        $applePodcastsId = Str::match('/\/id(\d+)/', $uri->path());

        throw_if($applePodcastsId === '', ApplePodcastsFeedNotFoundException::create($url));

        return (
            $this->iTunesService->getPodcastFeedUrl(
                $applePodcastsId,
            ) ?? throw ApplePodcastsFeedNotFoundException::create($url)
        );
    }

    public function refreshPodcast(Podcast $podcast): Podcast
    {
        $parser = $this->createParser($podcast->url);
        $channel = $parser->getChannel();

        // Some feeds have a stale pubDate (set once at creation) but an updated lastBuildDate.
        // We use the most recent of the two to determine if new content is available.
        // Carbon::parse() is used instead of createFromFormat(RFC1123) because RSS feeds use
        // varied timezone formats (GMT, EST, +0000) that strict RFC1123 parsing would reject.
        $pubDate = self::parseFeedDate($parser->xmlReader->value('rss.channel.pubDate')->first());
        $lastBuildDate = self::parseFeedDate($parser->xmlReader->value('rss.channel.lastBuildDate')->first());

        $feedDate = collect([$pubDate, $lastBuildDate])->filter()->sortDesc()->first();

        if ($feedDate?->isBefore($podcast->last_synced_at)) {
            return $podcast;
        }

        $this->synchronizeEpisodes($podcast, $parser->getEpisodes(true));

        $podcast->update([
            'title' => $channel->title,
            'description' => $channel->description,
            'author' => $channel->metadata->author,
            'link' => $channel->link,
            'language' => $channel->language,
            'explicit' => $channel->explicit,
            'image' => $channel->image,
            'categories' => $channel->categories,
            'metadata' => $channel->metadata,
            'last_synced_at' => now(),
        ]);

        return $podcast->refresh();
    }

    private function synchronizeEpisodes(Podcast $podcast, EpisodeCollection $episodeCollection): void
    {
        $existingEpisodeGuids = array_flip(array_filter(
            $this->songRepository->getEpisodeGuidsByPodcast($podcast),
            static fn (?string $guid): bool => $guid !== null,
        ));
        $enclosureSafetyByOrigin = [];
        $records = [];

        /** @var EpisodeValue $episodeValue */
        foreach ($episodeCollection as $episodeValue) {
            if (isset($existingEpisodeGuids[$episodeValue->guid->value])) {
                continue;
            }

            $enclosureUrl = (string) $episodeValue->enclosure->url;
            $enclosureUri = rescue(static fn (): Uri => Uri::of($enclosureUrl), report: false);
            $enclosureOrigin = $enclosureUri ? $enclosureUri->scheme() . '://' . $enclosureUri->host() : $enclosureUrl;

            $enclosureSafetyByOrigin[$enclosureOrigin] ??= $this->network->isSafeUrl($enclosureUrl);

            if (!$enclosureSafetyByOrigin[$enclosureOrigin]) {
                Log::warning(sprintf(
                    'Skipping podcast episode "%s" with unsafe enclosure URL: %s',
                    $episodeValue->title,
                    $enclosureUrl,
                ));

                continue;
            }

            $existingEpisodeGuids[$episodeValue->guid->value] = true;

            $publishedAt = $episodeValue->metadata->pubDate
                ? Carbon::instance($episodeValue->metadata->pubDate)->setTimezone(now()->getTimezone())
                : now();

            $records[] = [
                'id' => Uuid::generate(),
                'podcast_id' => $podcast->id,
                'title' => $episodeValue->title,
                'title_sort' => SortTitle::fromTitle($episodeValue->title),
                'lyrics' => '',
                'path' => $enclosureUrl,
                'created_at' => $publishedAt,
                'updated_at' => $publishedAt,
                'episode_metadata' => $episodeValue->metadata->toJson(),
                'episode_guid' => $episodeValue->guid,
                'length' => $episodeValue->metadata->duration ?? 0,
                'mtime' => time(),
                'is_public' => true,
            ];
        }

        DB::transaction(static function () use ($records): void {
            foreach (array_chunk($records, 500) as $recordChunk) {
                // We use insert() instead of $podcast->episodes()->createMany() for better performance,
                // as the latter would trigger a separate query for each episode.
                Episode::query()->insert($recordChunk);

                // Since insert() doesn't trigger model events, Scout operations will not be called.
                // We have to manually update the search index, once the episodes are committed.
                DB::afterCommit(
                    static fn () => Episode::query()->whereIn('id', array_column($recordChunk, 'id'))->searchable(), // @phpstan-ignore-line
                );
            }
        });
    }

    public function subscribeUserToPodcast(User $user, Podcast $podcast): void
    {
        throw_if(
            $user->subscribedToPodcast($podcast),
            UserAlreadySubscribedToPodcastException::create($user, $podcast),
        );

        $user->podcasts()->attach($podcast);

        // Refreshing so that $podcast->subscribers are updated
        $podcast->refresh();
    }

    public function updateEpisodeProgress(User $user, Episode $episode, int $position): void
    {
        Assert::true($user->subscribedToPodcast($episode->podcast));

        /** @var PodcastUserPivot $subscription */
        $subscription = $episode->podcast->subscribers->sole('id', $user->id)->pivot;

        $state = $subscription->state->toArray();
        $state['current_episode'] = $episode->id;
        $state['progresses'][$episode->id] = $position;

        $subscription->update(['state' => $state]);
    }

    public function unsubscribeUserFromPodcast(User $user, Podcast $podcast): void
    {
        $user->podcasts()->detach($podcast);
        $this->tagService->removeUserTagsFromPodcast($user, $podcast);
        event(new UserUnsubscribedFromPodcast($user, $podcast));
    }

    public function unsubscribeUserFromAllPodcasts(User $user): void
    {
        $user
            ->loadMissing('podcasts')
            ->podcasts->each(fn (Podcast $podcast) => $this->unsubscribeUserFromPodcast($user, $podcast));
    }

    public function isPodcastObsolete(Podcast $podcast): bool
    {
        if (abs($podcast->last_synced_at->diffInHours(now())) < 12) {
            // If we have recently synchronized the podcast, consider it "fresh"
            return false;
        }

        if (!$this->network->isSafeUrl($podcast->url)) {
            return true;
        }

        try {
            $lastModified = $this->http->head($podcast->url)->header('Last-Modified');

            if (!$lastModified) {
                return true;
            }

            return Carbon::createFromFormat(Carbon::RFC1123, $lastModified)->isAfter($podcast->last_synced_at);
        } catch (Throwable $e) {
            Log::warning(sprintf('Failed to check Last-Modified for podcast %s: %s', $podcast->url, $e->getMessage()), [
                'exception' => $e,
            ]);

            return true;
        }
    }

    /**
     * Get a directly streamable (CORS-friendly) URL by following redirects if necessary.
     */
    public function getStreamableUrl(string|Episode $url, ?Client $client = null, string $method = 'OPTIONS'): ?string
    {
        $url = $url instanceof Episode ? $url->path : $url;

        if (!$this->network->isSafeUrl($url)) {
            return null;
        }

        $client ??= $this->http->getPinnedGuzzleClient($url, trackRedirects: true);

        try {
            $response = $client->request($method, $url, [
                RequestOptions::HEADERS => [
                    'User-Agent' => http_user_agent(),
                    'Origin' => '*',
                ],
                RequestOptions::HTTP_ERRORS => false,
            ]);

            $redirects = Arr::wrap($response->getHeader(RedirectMiddleware::HISTORY_HEADER));

            // Sometimes the podcast server disallows OPTIONS requests. We'll try again with a HEAD request.
            if ($response->getStatusCode() >= 400 && $response->getStatusCode() < 500 && $method !== 'HEAD') {
                return $this->getStreamableUrl($url, $client, 'HEAD');
            }

            if (in_array('*', Arr::wrap($response->getHeader('Access-Control-Allow-Origin')), true)) {
                // If there were redirects, the last one is the final URL.
                return $redirects ? Arr::last($redirects) : $url;
            }

            return null;
        } catch (Throwable) {
            return null;
        }
    }

    public function deletePodcast(Podcast $podcast): void
    {
        $podcast->delete();
    }

    private static function parseFeedDate(?string $date): ?Carbon
    {
        return $date ? rescue(static fn (): Carbon => Carbon::parse($date)) : null;
    }

    private function createParser(string $url): Poddle
    {
        if ($this->client) {
            return Poddle::fromUrl($url, 5 * 60, $this->client);
        }

        return Poddle::fromXml($this->http->get($url)->body());
    }
}
