<?php

namespace App\Repositories;

use App\Models\Podcast;
use App\Models\Tag;
use App\Models\User;
use App\Repositories\Contracts\PaginationStrategy;
use App\Repositories\Contracts\ScoutableRepository;
use Illuminate\Contracts\Pagination\CursorPaginator;
use Illuminate\Contracts\Pagination\Paginator;
use Illuminate\Database\Eloquent\Collection;
use Illuminate\Database\Eloquent\Relations\Relation;
use Illuminate\Support\Facades\DB;

/**
 * @extends Repository<Podcast>
 * @implements ScoutableRepository<Podcast>
 */
class PodcastRepository extends Repository implements ScoutableRepository
{
    public function findOneByUrl(string $url): ?Podcast
    {
        return $this->findOneBy(['url' => $url]);
    }

    /** @param string $id */
    public function getOne($id, ?User $user = null): Podcast
    {
        $user ??= $this->auth->user();

        return Podcast::query()
            ->with(['subscribers' => static fn (Relation $query) => $query->where('users.id', $user->id)])
            ->setScopedUser($user)
            ->withUserContext($user)
            ->findOrFail($id);
    }

    /** @return Collection<int, Podcast> */
    public function getAllSubscribedByUser(bool $favoritesOnly, ?User $user = null): Collection
    {
        $user ??= $this->auth->user();

        return Podcast::query()
            ->with(['subscribers' => static fn (Relation $query) => $query->where('users.id', $user->id)])
            ->setScopedUser($user)
            ->withUserContext($user, favoritesOnly: $favoritesOnly)
            ->subscribed()
            ->get();
    }

    public function countSubscribedByUser(User $user): int
    {
        return Podcast::query()->setScopedUser($user)->subscribed()->count();
    }

    /** @return Collection<int, Podcast> */
    public function getRecentlySubscribedByUser(int $count, ?User $user = null): Collection
    {
        $user ??= $this->auth->user();

        return Podcast::query()
            ->with(['subscribers' => static fn (Relation $query) => $query->where('users.id', $user->id)])
            ->setScopedUser($user)
            ->withUserContext($user)
            ->subscribed()
            ->orderByDesc('podcast_user.created_at')
            ->limit($count)
            ->get();
    }

    /** @return Collection<int, Podcast> */
    public function getMany(array $ids, bool $preserveOrder = false, ?User $user = null): Collection
    {
        $user ??= $this->auth->user();

        $podcasts = Podcast::query()
            ->with(['subscribers' => static fn (Relation $query) => $query->where('users.id', $user->id)])
            ->setScopedUser($user)
            ->withUserContext($user)
            ->subscribed()
            ->distinct()
            ->getWhereInChunks('podcasts.id', $ids);

        return $preserveOrder ? $podcasts->orderByArray($ids) : $podcasts;
    }

    public function paginateByTag(Tag $tag, PaginationStrategy $strategy, User $user): Paginator|CursorPaginator
    {
        return $strategy->apply(
            Podcast::query()
                ->with(['subscribers' => static fn (Relation $query) => $query->where('users.id', $user->id)])
                ->setScopedUser($user)
                ->withUserContext($user)
                ->subscribed()
                ->whereIn('podcasts.id', DB::table('podcast_tag')->where('tag_id', $tag->id)->select('podcast_id'))
                ->orderBy('podcasts.title'),
            idColumn: 'podcasts.id',
            perPage: 60,
        );
    }

    /**
     * @param array<string> $tagIds
     *
     * @return Collection<int, Podcast>
     */
    public function getByAnyTag(array $tagIds, User $user, int $limit): Collection
    {
        return Podcast::query()
            ->with(['subscribers' => static fn (Relation $query) => $query->where('users.id', $user->id)])
            ->setScopedUser($user)
            ->withUserContext($user)
            ->subscribed()
            ->whereIn('podcasts.id', DB::table('podcast_tag')->whereIn('tag_id', $tagIds)->select('podcast_id'))
            ->orderBy('podcasts.title')
            ->limit($limit)
            ->get();
    }

    public function search(string $keywords, int $limit, ?User $user = null): Collection
    {
        return $this->getMany(
            ids: Podcast::search($keywords)->take(self::SEARCH_CANDIDATE_LIMIT)->keys()->all(),
            preserveOrder: true,
            user: $user,
        )->take($limit);
    }
}
