<?php

namespace App\Repositories;

use App\Enums\TaggableType;
use App\Models\Tag;
use App\Models\User;
use Illuminate\Database\Eloquent\Builder;
use Illuminate\Database\Eloquent\Collection;

/**
 * @extends Repository<Tag>
 */
class TagRepository extends Repository
{
    /** @return Collection<int, Tag> */
    public function getAllOwnedBy(User $user): Collection
    {
        return Tag::query()
            ->whereBelongsTo($user)
            ->withCount(['songs', 'albums', 'artists', 'podcasts', 'radioStations'])
            ->orderBy('name')
            ->get();
    }

    /** @return Collection<int, Tag> */
    public function getOwnedByNameMatching(User $user, string $keywords): Collection
    {
        return Tag::query()
            ->whereBelongsTo($user)
            ->whereLike('name', '%' . $keywords . '%')
            ->get();
    }

    /**
     * @param array<string> $names
     *
     * @return Collection<int, Tag>
     */
    public function getOwnedByNamesIgnoringCase(User $user, array $names): Collection
    {
        if (!$names) {
            return new Collection();
        }

        return Tag::query()
            ->whereBelongsTo($user)
            ->where(static function (Builder $query) use ($names): void {
                foreach ($names as $name) {
                    $query->orWhereRaw('LOWER(name) = LOWER(?)', [$name]);
                }
            })
            ->get();
    }

    /**
     * Find the user's tag by that name, as the database compares names.
     */
    public function findOneOwnedByNameIgnoringCase(User $user, string $name, ?Tag $excludedTag = null): ?Tag
    {
        return Tag::query()
            ->whereBelongsTo($user)
            ->when($excludedTag, static fn (Builder $query) => $query->whereKeyNot($excludedTag->id))
            ->whereRaw('LOWER(name) = LOWER(?)', [$name])
            ->first();
    }

    /**
     * Get the user's tags that every one of the given items has.
     *
     * @param array<string> $taggableIds
     *
     * @return Collection<int, Tag>
     */
    public function getSharedByTaggables(User $user, TaggableType $type, array $taggableIds): Collection
    {
        $uniqueIds = array_values(array_unique($taggableIds));

        return Tag::query()
            ->whereBelongsTo($user)
            ->whereHas(
                $type->relationName(),
                static fn (Builder $taggables) => $taggables->whereKey($uniqueIds),
                '=',
                count($uniqueIds),
            )
            ->orderBy('name')
            ->get();
    }
}
