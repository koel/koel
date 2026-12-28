<?php

declare(strict_types=1);

namespace Tests\Unit\Repositories;

use App\Enums\TaggableType;
use App\Models\Song;
use App\Models\Tag;
use App\Repositories\TagRepository;
use PHPUnit\Framework\Attributes\Test;
use Tests\TestCase;

use function Tests\create_user;

class TagRepositoryTest extends TestCase
{
    private TagRepository $repository;

    public function setUp(): void
    {
        parent::setUp();

        $this->repository = app(TagRepository::class);
    }

    #[Test]
    public function getTheUsersTagsThatEveryTaggableHas(): void
    {
        $user = create_user();
        [$song, $otherSong] = Song::factory()->createMany(2);
        [$shared, $partial] = Tag::factory()->for($user)->createMany(2);
        $someoneElsesTag = Tag::factory()->createOne();

        $shared->songs()->attach([$song->id, $otherSong->id]);
        $partial->songs()->attach($song);
        $someoneElsesTag->songs()->attach([$song->id, $otherSong->id]);

        $tags = $this->repository->getSharedByTaggables($user, TaggableType::PLAYABLE, [
            $song->id,
            $otherSong->id,
            $song->id,
        ]);

        self::assertSame([$shared->id], $tags->modelKeys());
    }

    #[Test]
    public function getTheUsersTagsByNamesIgnoringCase(): void
    {
        $user = create_user();
        $chill = Tag::factory()->for($user)->createOne(['name' => 'Chill']);
        Tag::factory()->for($user)->createOne(['name' => 'Rock']);
        Tag::factory()->createOne(['name' => 'Chill']);

        self::assertSame([$chill->id], $this->repository->getOwnedByNamesIgnoringCase($user, ['CHILL'])->modelKeys());
    }
}
