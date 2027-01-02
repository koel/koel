<?php

declare(strict_types=1);

namespace Tests\Integration\Services\Playlist;

use App\Helpers\Uuid;
use App\Models\Album;
use App\Models\Artist;
use App\Models\Favorite;
use App\Models\Genre;
use App\Models\Interaction;
use App\Models\Playlist;
use App\Models\Rating;
use App\Models\Song;
use App\Models\Tag;
use App\Models\User;
use App\Services\Playlist\SmartPlaylistService;
use Illuminate\Database\Eloquent\Collection;
use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\Attributes\Test;
use Tests\TestCase;

use function Tests\create_playlist;
use function Tests\create_user;

class SmartPlaylistServiceTest extends TestCase
{
    private SmartPlaylistService $service;

    public function setUp(): void
    {
        parent::setUp();

        $this->service = app(SmartPlaylistService::class);
    }

    #[Test]
    public function titleIs(): void
    {
        $matches = Song::factory()->count(1)->create(['title' => 'Foo Something']);
        Song::factory()->createOne(['title' => 'Bar Something']);

        $this->assertMatchesAgainstRules($matches, [
            [
                'id' => Uuid::generate(),
                'rules' => [
                    [
                        'id' => Uuid::generate(),
                        'model' => 'title',
                        'operator' => 'is',
                        'value' => ['Foo Something'],
                    ],
                ],
            ],
        ]);
    }

    #[Test]
    public function titleIsNot(): void
    {
        $matches = Song::factory()->count(1)->create(['title' => 'Foo Something']);
        Song::factory()->createOne(['title' => 'Bar Something']);

        $this->assertMatchesAgainstRules($matches, [
            [
                'id' => Uuid::generate(),
                'rules' => [
                    [
                        'id' => Uuid::generate(),
                        'model' => 'title',
                        'operator' => 'isNot',
                        'value' => ['Bar Something'],
                    ],
                ],
            ],
        ]);
    }

    #[Test]
    public function titleContains(): void
    {
        $matches = Song::factory()->count(1)->create(['title' => 'Foo Something']);
        Song::factory()->createOne(['title' => 'Foo Nothing']);

        $this->assertMatchesAgainstRules($matches, [
            [
                'id' => Uuid::generate(),
                'rules' => [
                    [
                        'id' => Uuid::generate(),
                        'model' => 'title',
                        'operator' => 'contains',
                        'value' => ['Some'],
                    ],
                ],
            ],
        ]);
    }

    #[Test]
    public function titleDoesNotContain(): void
    {
        $matches = Song::factory()->count(1)->create(['title' => 'Foo Something']);
        Song::factory()->createOne(['title' => 'Foo Nothing']);

        $this->assertMatchesAgainstRules($matches, [
            [
                'id' => Uuid::generate(),
                'rules' => [
                    [
                        'id' => Uuid::generate(),
                        'model' => 'title',
                        'operator' => 'notContain',
                        'value' => ['Nothing'],
                    ],
                ],
            ],
        ]);
    }

    #[Test]
    public function titleBeginsWith(): void
    {
        $matches = Song::factory()->count(1)->create(['title' => 'Foo Something']);
        Song::factory()->createOne(['title' => 'Bar Something']);

        $this->assertMatchesAgainstRules($matches, [
            [
                'id' => Uuid::generate(),
                'rules' => [
                    [
                        'id' => Uuid::generate(),
                        'model' => 'title',
                        'operator' => 'beginsWith',
                        'value' => ['Foo'],
                    ],
                ],
            ],
        ]);
    }

    #[Test]
    public function titleEndsWith(): void
    {
        $matches = Song::factory()->count(1)->create(['title' => 'Foo Something']);
        Song::factory()->createOne(['title' => 'Foo Nothing']);

        $this->assertMatchesAgainstRules($matches, [
            [
                'id' => Uuid::generate(),
                'rules' => [
                    [
                        'id' => Uuid::generate(),
                        'model' => 'title',
                        'operator' => 'endsWith',
                        'value' => ['Something'],
                    ],
                ],
            ],
        ]);
    }

    #[Test]
    public function albumIs(): void
    {
        $album = Album::factory()->createOne(['name' => 'Foo Album']);
        $matches = Song::factory()->count(1)->for($album)->create();
        Song::factory()->createOne();

        $this->assertMatchesAgainstRules($matches, [
            [
                'id' => Uuid::generate(),
                'rules' => [
                    [
                        'id' => Uuid::generate(),
                        'model' => 'album.name',
                        'operator' => 'is',
                        'value' => ['Foo Album'],
                    ],
                ],
            ],
        ]);
    }

    #[Test]
    public function artistIs(): void
    {
        $matches = Song::factory()
            ->count(1)
            ->for(Artist::factory()->createOne(['name' => 'Foo Artist']))
            ->create([
                'artist_name' => 'Foo Artist',
            ]);

        Song::factory()->createOne();

        $this->assertMatchesAgainstRules($matches, [
            [
                'id' => Uuid::generate(),
                'rules' => [
                    [
                        'id' => Uuid::generate(),
                        'model' => 'artist.name',
                        'operator' => 'is',
                        'value' => ['Foo Artist'],
                    ],
                ],
            ],
        ]);
    }

    #[Test]
    public function genreIs(): void
    {
        $genre = Genre::factory()->createOne(['name' => 'Foo Genre']);
        $matches = Song::factory()->count(1)->hasAttached($genre)->create();

        Song::factory()->createOne();

        $this->assertMatchesAgainstRules($matches, [
            [
                'id' => Uuid::generate(),
                'rules' => [
                    [
                        'id' => Uuid::generate(),
                        'model' => 'genre',
                        'operator' => 'is',
                        'value' => ['Foo Genre'],
                    ],
                ],
            ],
        ]);
    }

    #[Test]
    public function genreIsNot(): void
    {
        $genre = Genre::factory()->createOne(['name' => 'Foo Genre']);
        $matches = Song::factory()->createMany(1);

        Song::factory()->hasAttached($genre)->createOne();

        $this->assertMatchesAgainstRules($matches, [
            [
                'id' => Uuid::generate(),
                'rules' => [
                    [
                        'id' => Uuid::generate(),
                        'model' => 'genre',
                        'operator' => 'isNot',
                        'value' => ['Foo Genre'],
                    ],
                ],
            ],
        ]);
    }

    #[Test]
    public function yearIsGreaterThan(): void
    {
        $matches = Song::factory()
            ->count(1)
            ->create(['year' => 2030])
            ->merge(Song::factory()->count(1)->create(['year' => 2022]));

        Song::factory()->createOne(['year' => 2020]);

        $this->assertMatchesAgainstRules($matches, [
            [
                'id' => Uuid::generate(),
                'rules' => [
                    [
                        'id' => Uuid::generate(),
                        'model' => 'year',
                        'operator' => 'isGreaterThan',
                        'value' => [2021],
                    ],
                ],
            ],
        ]);
    }

    #[Test]
    public function yearIsLessThan(): void
    {
        $matches = Song::factory()
            ->count(1)
            ->create(['year' => 1980])
            ->merge(Song::factory()->count(1)->create(['year' => 1978]));

        Song::factory()->createOne(['year' => 1991]);

        $this->assertMatchesAgainstRules($matches, [
            [
                'id' => Uuid::generate(),
                'rules' => [
                    [
                        'id' => Uuid::generate(),
                        'model' => 'year',
                        'operator' => 'isLessThan',
                        'value' => [1981],
                    ],
                ],
            ],
        ]);
    }

    #[Test]
    public function yearIsBetween(): void
    {
        $matches = Song::factory()
            ->count(1)
            ->create(['year' => 1980])
            ->merge(Song::factory()->count(1)->create(['year' => 1978]));

        Song::factory()->createOne(['year' => 1991]);

        $this->assertMatchesAgainstRules($matches, [
            [
                'id' => Uuid::generate(),
                'rules' => [
                    [
                        'id' => Uuid::generate(),
                        'model' => 'year',
                        'operator' => 'isBetween',
                        'value' => [1970, 1985],
                    ],
                ],
            ],
        ]);
    }

    #[Test]
    public function playCountIsGreaterThan(): void
    {
        $user = create_user();
        $matches = Song::factory()->createMany(1);
        $notMatch = Song::factory()->createOne();

        Interaction::factory()->for($matches[0])->for($user)->createOne(['play_count' => 1000]);

        Interaction::factory()->for($user)->for($notMatch)->createOne(['play_count' => 500]);

        $this->assertMatchesAgainstRules(
            $matches,
            [
                [
                    'id' => Uuid::generate(),
                    'rules' => [
                        [
                            'id' => Uuid::generate(),
                            'model' => 'interactions.play_count',
                            'operator' => 'isGreaterThan',
                            'value' => [999],
                        ],
                    ],
                ],
            ],
            $user,
        );
    }

    #[Test]
    public function lastPlayedAtIsInLast(): void
    {
        $user = create_user();
        $matches = Song::factory()
            ->count(1)
            ->create(['created_at' => now()->subDays(3)]);
        $notMatch = Song::factory()->createOne(['created_at' => now()->subDays(5)]);

        Interaction::factory()
            ->for($matches[0])
            ->for($user)
            ->createOne(['last_played_at' => now()->subDays(2)]);

        Interaction::factory()
            ->for($user)
            ->for($notMatch)
            ->createOne(['last_played_at' => now()->subDays(4)]);

        $this->assertMatchesAgainstRules(
            $matches,
            [
                [
                    'id' => Uuid::generate(),
                    'rules' => [
                        [
                            'id' => Uuid::generate(),
                            'model' => 'interactions.last_played_at',
                            'operator' => 'inLast',
                            'value' => [3],
                        ],
                    ],
                ],
            ],
            $user,
        );
    }

    #[Test]
    public function lastPlayedNotInLast(): void
    {
        $user = create_user();
        $matches = Song::factory()
            ->count(1)
            ->create(['created_at' => now()->subDays(4)]);
        $notMatch = Song::factory()->createOne();

        Interaction::factory()
            ->for($matches[0])
            ->for($user)
            ->createOne(['last_played_at' => now()->subDays(3)]);

        Interaction::factory()->for($user)->for($notMatch)->createOne(['last_played_at' => now()]);

        $this->assertMatchesAgainstRules(
            $matches,
            [
                [
                    'id' => Uuid::generate(),
                    'rules' => [
                        [
                            'id' => Uuid::generate(),
                            'model' => 'interactions.last_played_at',
                            'operator' => 'notInLast',
                            'value' => [2],
                        ],
                    ],
                ],
            ],
            $user,
        );
    }

    #[Test]
    public function lastPlayedIs(): void
    {
        $user = create_user();
        $matches = Song::factory()->createMany(1);
        $notMatch = Song::factory()->createOne(['created_at' => now()->subDays(5)]);

        Interaction::factory()->for($matches[0])->for($user)->createOne(['last_played_at' => now()]);

        Interaction::factory()
            ->for($user)
            ->for($notMatch)
            ->createOne(['last_played_at' => now()->subDays(4)]);

        $this->assertMatchesAgainstRules(
            $matches,
            [
                [
                    'id' => Uuid::generate(),
                    'rules' => [
                        [
                            'id' => Uuid::generate(),
                            'model' => 'interactions.last_played_at',
                            'operator' => 'is',
                            'value' => [now()->format('Y-m-d')],
                        ],
                    ],
                ],
            ],
            $user,
        );
    }

    #[Test]
    public function lengthIsGreaterThan(): void
    {
        $matches = Song::factory()
            ->count(1)
            ->create(['length' => 300])
            ->merge(Song::factory()->count(1)->create(['length' => 200]));

        Song::factory()->count(1)->create(['length' => 100]);

        $this->assertMatchesAgainstRules($matches, [
            [
                'id' => Uuid::generate(),
                'rules' => [
                    [
                        'id' => Uuid::generate(),
                        'model' => 'length',
                        'operator' => 'isGreaterThan',
                        'value' => [199],
                    ],
                ],
            ],
        ]);
    }

    #[Test]
    public function lengthIsInBetween(): void
    {
        $matches = Song::factory()
            ->count(1)
            ->create(['length' => 300])
            ->merge(Song::factory()->count(1)->create(['length' => 200]));

        Song::factory()->count(1)->create(['length' => 100]);

        $this->assertMatchesAgainstRules($matches, [
            [
                'id' => Uuid::generate(),
                'rules' => [
                    [
                        'id' => Uuid::generate(),
                        'model' => 'length',
                        'operator' => 'isBetween',
                        'value' => [199, 301],
                    ],
                ],
            ],
        ]);
    }

    #[Test]
    public function dateAddedInLast(): void
    {
        $matches = Song::factory()
            ->count(1)
            ->create(['created_at' => now()->subDay()])
            ->merge(Song::factory()->count(1)->create(['created_at' => today()]));

        Song::factory()
            ->count(1)
            ->create(['created_at' => now()->subDays(4)]);

        $this->assertMatchesAgainstRules($matches, [
            [
                'id' => Uuid::generate(),
                'rules' => [
                    [
                        'id' => Uuid::generate(),
                        'model' => 'created_at',
                        'operator' => 'inLast',
                        'value' => [3],
                    ],
                ],
            ],
        ]);
    }

    #[Test]
    public function dateAddedNotInLast(): void
    {
        $matches = Song::factory()
            ->count(1)
            ->create(['created_at' => now()->subDays(4)])
            ->merge(Song::factory()
                ->count(1)
                ->create(['created_at' => now()->subDays(5)]));

        Song::factory()->createOne(['created_at' => now()->subDays(2)]);

        $this->assertMatchesAgainstRules($matches, [
            [
                'id' => Uuid::generate(),
                'rules' => [
                    [
                        'id' => Uuid::generate(),
                        'model' => 'created_at',
                        'operator' => 'notInLast',
                        'value' => [3],
                    ],
                ],
            ],
        ]);
    }

    #[Test]
    public function keepEpisodesOutOfEveryRuleGroup(): void
    {
        $fooSong = Song::factory()->createOne(['title' => 'Foo']);
        $barSong = Song::factory()->createOne(['title' => 'Bar']);
        Song::factory()->asEpisode()->createOne(['title' => 'Bar']);

        $this->assertMatchesAgainstRules(
            new Collection([$fooSong, $barSong]),
            [
                [
                    'id' => Uuid::generate(),
                    'rules' => [
                        [
                            'id' => Uuid::generate(),
                            'model' => 'title',
                            'operator' => 'is',
                            'value' => ['Foo'],
                        ],
                    ],
                ],
                [
                    'id' => Uuid::generate(),
                    'rules' => [
                        [
                            'id' => Uuid::generate(),
                            'model' => 'title',
                            'operator' => 'is',
                            'value' => ['Bar'],
                        ],
                    ],
                ],
            ],
        );
    }

    #[Test]
    public function matchTextRegardlessOfCase(): void
    {
        $matches = Song::factory()->createMany([['title' => 'Foo Something']]);
        Song::factory()->createOne(['title' => 'Bar Something']);

        $this->assertMatchesAgainstRules($matches, self::makeSingleRuleGroups('title', 'is', ['foo something']));
    }

    /** @return array<string, array{string, string}> */
    public static function provideCaseInsensitiveTextOperators(): array
    {
        return [
            'is' => ['is', 'bJÖRK'],
            'begins with' => ['beginsWith', 'bJÖ'],
        ];
    }

    #[Test]
    #[DataProvider('provideCaseInsensitiveTextOperators')]
    public function matchNonAsciiTextRegardlessOfAsciiCase(string $operator, string $value): void
    {
        $matches = Song::factory()->createMany([['artist_name' => 'Björk']]);
        Song::factory()->createOne(['artist_name' => 'Beck']);

        $this->assertMatchesAgainstRules($matches, self::makeSingleRuleGroups('artist.name', $operator, [$value]));
    }

    /** @return array<string, array{string, string}> */
    public static function provideRulesMatchingCapitalizedNonAsciiText(): array
    {
        return [
            'typed as stored' => ['is', 'Ólafur Arnalds'],
            'typed in lowercase' => ['beginsWith', 'ólafur'],
            'negative operator' => ['notContain', 'Ки'],
        ];
    }

    #[Test]
    #[DataProvider('provideRulesMatchingCapitalizedNonAsciiText')]
    public function matchTextWithNonAsciiCapitals(string $operator, string $value): void
    {
        $matches = Song::factory()->createMany([['artist_name' => 'Ólafur Arnalds']]);
        Song::factory()->createOne(['artist_name' => 'Кино']);

        $this->assertMatchesAgainstRules($matches, self::makeSingleRuleGroups('artist.name', $operator, [$value]));
    }

    /** @return array<string, array{string, string, string}> */
    public static function provideRulesMatchingGreekFinalSigma(): array
    {
        return [
            'positive operator' => ['is', 'κόσμος', 'Кино'],
            'negative operator' => ['notContain', 'Кино', 'κόσμος'],
        ];
    }

    #[Test]
    #[DataProvider('provideRulesMatchingGreekFinalSigma')]
    public function matchGreekFinalSigma(string $operator, string $matchingArtist, string $otherArtist): void
    {
        $matches = Song::factory()->createMany([['artist_name' => $matchingArtist]]);
        Song::factory()->createOne(['artist_name' => $otherArtist]);

        $this->assertMatchesAgainstRules($matches, self::makeSingleRuleGroups('artist.name', $operator, ['ΚΌΣΜΟΣ']));
    }

    #[Test]
    public function matchLongNonAsciiText(): void
    {
        $alphabet = 'АБВГДЕЁЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯ';
        $matches = Song::factory()->createMany([['artist_name' => mb_strtolower($alphabet)]]);
        Song::factory()->createOne(['artist_name' => 'Кино']);

        $this->assertMatchesAgainstRules($matches, self::makeSingleRuleGroups('artist.name', 'is', [$alphabet]));
    }

    #[Test]
    public function countNeverPlayedSongsAsNotPlayedLately(): void
    {
        $user = create_user();
        $neverPlayed = Song::factory()->createOne();
        $playedToday = Song::factory()->createOne();

        Interaction::factory()->for($user)->for($playedToday)->createOne(['last_played_at' => now()]);

        $this->assertMatchesAgainstRules(
            new Collection([$neverPlayed]),
            self::makeSingleRuleGroups('interactions.last_played_at', 'notInLast', [2]),
            $user,
        );
    }

    #[Test]
    public function countSongsWithoutAYearAsNotFromThatYear(): void
    {
        $matches = new Collection([
            Song::factory()->createOne(['year' => null]),
            Song::factory()->createOne(['year' => 1999]),
        ]);

        Song::factory()->createOne(['year' => 2020]);

        $this->assertMatchesAgainstRules($matches, self::makeSingleRuleGroups('year', 'isNot', [2020]));
    }

    #[Test]
    public function includeTheWholeLastDayOfADateRange(): void
    {
        $matches = Song::factory()->createMany([['created_at' => '2026-10-05 18:00:00']]);
        Song::factory()->createOne(['created_at' => '2026-10-06 18:00:00']);

        $this->assertMatchesAgainstRules($matches, self::makeSingleRuleGroups(
            'created_at',
            'isBetween',
            ['2026-10-01', '2026-10-05'],
        ));
    }

    #[Test]
    public function countUnratedSongsAsRatedZero(): void
    {
        $owner = create_user();
        $lowlyRated = Song::factory()->createOne();
        $unrated = Song::factory()->createOne();
        $highlyRated = Song::factory()->createOne();

        Rating::factory()->for($owner)->for($lowlyRated, 'rateable')->createOne(['rating' => 2]);
        Rating::factory()->for($owner)->for($highlyRated, 'rateable')->createOne(['rating' => 4]);
        Rating::factory()->for(create_user())->for($unrated, 'rateable')->createOne(['rating' => 5]);

        $this->assertMatchesAgainstRules(
            Collection::make([$lowlyRated, $unrated]),
            self::makeSingleRuleGroups('rating', 'isLessThan', [3]),
            $owner,
        );
    }

    #[Test]
    public function matchOnlyTheOwnersFavorites(): void
    {
        $owner = create_user();
        $favorite = Song::factory()->createOne();
        $someoneElsesFavorite = Song::factory()->createOne();

        Favorite::factory()->for($owner)->createOne(['favoriteable_id' => $favorite->id]);
        Favorite::factory()->for(create_user())->createOne(['favoriteable_id' => $someoneElsesFavorite->id]);

        $this->assertMatchesAgainstRules(
            Collection::make([$favorite]),
            self::makeSingleRuleGroups('favorite', 'is', [true]),
            $owner,
        );
    }

    #[Test]
    public function matchSongsThatAreNotFavorites(): void
    {
        $owner = create_user();
        $favorite = Song::factory()->createOne();
        $notFavorite = Song::factory()->createOne();

        Favorite::factory()->for($owner)->createOne(['favoriteable_id' => $favorite->id]);

        $this->assertMatchesAgainstRules(
            Collection::make([$notFavorite]),
            self::makeSingleRuleGroups('favorite', 'is', [false]),
            $owner,
        );
    }

    #[Test]
    public function matchSongsInOneOfTheOwnersPlaylists(): void
    {
        $owner = create_user();
        [$inPlaylist, $notInPlaylist] = Song::factory()->createMany(2);
        $playlist = create_playlist();
        $playlist->users()->detach();
        $playlist->users()->attach($owner, ['role' => 'owner']);
        $playlist->addPlayables($inPlaylist, $owner);

        $this->assertMatchesAgainstRules(Collection::make([$inPlaylist]), self::makeSingleRuleGroups('playlist', 'is', [
            $playlist->id,
        ]), $owner);

        $this->assertMatchesAgainstRules(
            Collection::make([$notInPlaylist]),
            self::makeSingleRuleGroups('playlist', 'isNot', [$playlist->id]),
            $owner,
        );
    }

    #[Test]
    public function ignoreSongsInSomeoneElsesPlaylist(): void
    {
        $owner = create_user();
        $song = Song::factory()->createOne();
        $someoneElsesPlaylist = create_playlist();
        $someoneElsesPlaylist->addPlayables($song, $someoneElsesPlaylist->owner);

        $this->assertMatchesAgainstRules(Collection::make(), self::makeSingleRuleGroups('playlist', 'is', [
            $someoneElsesPlaylist->id,
        ]), $owner);
    }

    #[Test]
    public function matchSongsTaggedDirectlyOrThroughTheirAlbumOrArtist(): void
    {
        $owner = create_user();
        $tag = Tag::factory()->for($owner)->createOne();
        [$taggedSong, $untaggedSong] = Song::factory()->createMany(2);
        $songOnTaggedAlbum = Song::factory()->createOne();
        $songByTaggedArtist = Song::factory()->createOne();

        $tag->songs()->attach($taggedSong);
        $tag->albums()->attach($songOnTaggedAlbum->album);
        $tag->artists()->attach($songByTaggedArtist->artist);

        $this->assertMatchesAgainstRules(
            Collection::make([$taggedSong, $songOnTaggedAlbum, $songByTaggedArtist]),
            self::makeSingleRuleGroups('tag', 'is', [$tag->id]),
            $owner,
        );

        $this->assertMatchesAgainstRules(Collection::make([$untaggedSong]), self::makeSingleRuleGroups('tag', 'isNot', [
            $tag->id,
        ]), $owner);
    }

    #[Test]
    public function ignoreSomeoneElsesTag(): void
    {
        $someoneElsesTag = Tag::factory()->createOne();
        $someoneElsesTag->songs()->attach(Song::factory()->createOne());

        $this->assertMatchesAgainstRules(Collection::make(), self::makeSingleRuleGroups('tag', 'is', [
            $someoneElsesTag->id,
        ]), create_user());
    }

    /** @return array<string, array{string, array<string>}> */
    public static function provideOrders(): array
    {
        return [
            'most played' => ['most_played', ['often', 'sometimes', 'never']],
            'least played' => ['least_played', ['never', 'sometimes', 'often']],
            'recently added' => ['recently_added', ['never', 'sometimes', 'often']],
            'recently played' => ['recently_played', ['sometimes', 'often', 'never']],
            'least recently played' => ['least_recently_played', ['never', 'often', 'sometimes']],
            'highest rated' => ['highest_rated', ['sometimes', 'often', 'never']],
            'title' => ['title', ['never', 'often', 'sometimes']],
        ];
    }

    #[Test]
    #[DataProvider('provideOrders')]
    public function orderSongsBy(string $order, array $expectedTitles): void
    {
        $owner = create_user();
        $often = Song::factory()->createOne(['title' => 'often', 'created_at' => now()->subDays(3)]);
        $sometimes = Song::factory()->createOne(['title' => 'sometimes', 'created_at' => now()->subDays(2)]);
        Song::factory()->createOne(['title' => 'never', 'created_at' => now()->subDay()]);

        Interaction::factory()
            ->for($owner)
            ->for($often)
            ->createOne([
                'play_count' => 10,
                'last_played_at' => now()->subDays(2),
            ]);

        Interaction::factory()
            ->for($owner)
            ->for($sometimes)
            ->createOne([
                'play_count' => 2,
                'last_played_at' => now()->subDay(),
            ]);

        Rating::factory()->for($owner)->for($often, 'rateable')->createOne(['rating' => 3]);
        Rating::factory()->for($owner)->for($sometimes, 'rateable')->createOne(['rating' => 5]);

        $playlist = self::createOwnedSmartPlaylist($owner, ['smart_order' => $order]);

        self::assertSame($expectedTitles, $this->service->getSongs($playlist, $owner)->pluck('title')->all());
    }

    #[Test]
    public function limitToTheFirstSongsInTheChosenOrder(): void
    {
        $owner = create_user();
        Song::factory()->createMany([['title' => 'C'], ['title' => 'A'], ['title' => 'B']]);

        $playlist = self::createOwnedSmartPlaylist($owner, [
            'smart_limit' => 2,
            'smart_limit_unit' => 'songs',
            'smart_order' => 'title',
        ]);

        self::assertSame(['A', 'B'], $this->service->getSongs($playlist, $owner)->pluck('title')->all());
    }

    #[Test]
    public function stopBeforeTheSongThatWouldRunPastTheTimeLimit(): void
    {
        $owner = create_user();
        Song::factory()->createMany([
            ['title' => 'A', 'length' => 1500],
            ['title' => 'B', 'length' => 1500],
            ['title' => 'C', 'length' => 1500],
        ]);

        $playlist = self::createOwnedSmartPlaylist($owner, [
            'smart_limit' => 1,
            'smart_limit_unit' => 'hours',
            'smart_order' => 'title',
        ]);

        self::assertSame(['A', 'B'], $this->service->getSongs($playlist, $owner)->pluck('title')->all());
    }

    /** @param array<string, mixed> $attributes */
    private static function createOwnedSmartPlaylist(User $owner, array $attributes): Playlist
    {
        $playlist = create_playlist([
            'rules' => self::makeSingleRuleGroups('length', 'isGreaterThan', [0]),
            ...$attributes,
        ]);

        $playlist->users()->detach();
        $playlist->users()->attach($owner, ['role' => 'owner']);

        return $playlist->refresh();
    }

    /** @return array<array-key, mixed> */
    private static function makeSingleRuleGroups(string $model, string $operator, array $value): array
    {
        return [
            [
                'id' => Uuid::generate(),
                'rules' => [['id' => Uuid::generate(), 'model' => $model, 'operator' => $operator, 'value' => $value]],
            ],
        ];
    }

    protected function assertMatchesAgainstRules(Collection $matches, array $rules, ?User $owner = null): void
    {
        $playlist = create_playlist(['rules' => $rules]);

        if ($owner) {
            $playlist->users()->detach();
            $playlist->users()->attach($owner, ['role' => 'owner']);
        }

        self::assertEqualsCanonicalizing(
            $matches->modelKeys(),
            $this->service->getSongs($playlist, $playlist->owner)->modelKeys(),
        );
    }
}
