<?php

namespace App\Services;

use App\Enums\TaggableType;
use App\Models\Album;
use App\Models\Artist;
use App\Models\Podcast;
use App\Models\Tag;
use App\Models\User;
use App\Repositories\TagRepository;
use Illuminate\Database\Eloquent\Collection;
use Illuminate\Support\Facades\DB;

class TagService
{
    public function __construct(
        private readonly TagRepository $repository,
    ) {}

    /**
     * Put the added tags on every given item and take the removed ones off, creating the user's missing tags along
     * the way.
     *
     * @param array<string> $taggableIds
     * @param array<string> $addedNames
     * @param array<string> $removedNames
     */
    public function updateTaggableTags(
        User $user,
        TaggableType $type,
        array $taggableIds,
        array $addedNames,
        array $removedNames,
    ): void {
        $relation = $type->relationName();

        DB::transaction(function () use ($user, $relation, $taggableIds, $addedNames, $removedNames): void {
            $this->findOrCreateTags($user, $addedNames)->each(
                static fn (Tag $tag) => $tag->{$relation}()->syncWithoutDetaching($taggableIds),
            );

            $this->repository
                ->getOwnedByNamesIgnoringCase($user, $removedNames)
                ->each(static fn (Tag $tag) => $tag->{$relation}()->detach($taggableIds));

            $this->deleteEmptyTags();
        });
    }

    /**
     * Rename the tag, or, if the user already has a tag with that name, move its items there and return that tag.
     */
    public function renameTag(Tag $tag, string $name): Tag
    {
        $namesake = $this->repository->findOneOwnedByNameIgnoringCase($tag->user, $name, $tag);

        if (!$namesake) {
            $tag->update(['name' => $name]);

            return $tag;
        }

        DB::transaction(static function () use ($tag, $namesake): void {
            foreach (TaggableType::cases() as $type) {
                $relation = $type->relationName();
                $namesake->{$relation}()->syncWithoutDetaching($tag->{$relation}()->allRelatedIds());
            }

            $tag->delete();
        });

        return $namesake;
    }

    public function deleteTag(Tag $tag): void
    {
        $tag->delete();
    }

    public function deleteEmptyTags(): void
    {
        Tag::query()
            ->whereDoesntHave('songs')
            ->whereDoesntHave('albums')
            ->whereDoesntHave('artists')
            ->whereDoesntHave('podcasts')
            ->whereDoesntHave('radioStations')
            ->delete();
    }

    public function removeUserTagsFromPodcast(User $user, Podcast $podcast): void
    {
        DB::transaction(function () use ($user, $podcast): void {
            $podcast->tags()->detach($user->tags()->pluck('tags.id'));
            $this->deleteEmptyTags();
        });
    }

    public function transferTags(Album|Artist $source, Album|Artist $target): void
    {
        $target->tags()->syncWithoutDetaching($source->tags()->pluck('tags.id'));
    }

    /**
     * @param array<string> $names
     *
     * @return Collection<int, Tag>
     */
    private function findOrCreateTags(User $user, array $names): Collection
    {
        $uniqueNames = collect($names)
            ->map(static fn (string $name): string => trim($name))
            ->filter()
            ->unique(static fn (string $name): string => mb_strtolower($name))
            ->values();

        $existingTags = $this->repository->getOwnedByNamesIgnoringCase($user, $uniqueNames->all());

        $existingNames = $existingTags->map(static fn (Tag $tag): string => mb_strtolower($tag->name));

        $newTags = $uniqueNames->reject(static fn (string $name): bool => $existingNames->contains(mb_strtolower(
            $name,
        )))->map(static fn (string $name): Tag => $user->tags()->create(['name' => $name]));

        return $existingTags->merge($newTags);
    }
}
