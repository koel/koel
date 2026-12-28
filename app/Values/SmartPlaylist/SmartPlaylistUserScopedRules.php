<?php

namespace App\Values\SmartPlaylist;

use App\Builders\SongBuilder;
use App\Enums\FavoriteableType;
use App\Enums\SmartPlaylistModel as Model;
use App\Enums\SmartPlaylistOperator as Operator;
use App\Facades\License;
use App\Models\User;
use App\Values\SmartPlaylist\SmartPlaylistRule as Rule;
use Illuminate\Database\Query\Builder as QueryBuilder;
use LogicException;

/**
 * Rules that match songs against the current user's own data: their ratings, favorites, playlists, and tags.
 */
final class SmartPlaylistUserScopedRules
{
    public static function apply(Rule $rule, SongBuilder $query, User $user): void
    {
        $isPositive = $rule->operator === Operator::IS;

        match ($rule->model) {
            Model::FAVORITE => self::whereFavorite($query, $user, $isPositive === (bool) $rule->value[0]),
            Model::PLAYLIST => self::whereInPlaylist($query, $user, $rule->value[0], $isPositive),
            Model::RATING => self::whereRating($query, $user, $rule->operator, array_map(intval(...), $rule->value)),
            Model::TAG => self::whereTagged($query, $user, $rule->value[0], $isPositive),
            default => throw new LogicException("{$rule->model->value} is not scoped to the user."),
        };
    }

    /**
     * The user's rating of each song as a SQL expression, with unrated songs counting as 0.
     */
    public static function ratingColumn(User $user): string
    {
        return sprintf(
            "COALESCE((SELECT scoped_ratings.rating FROM ratings AS scoped_ratings WHERE scoped_ratings.rateable_id = songs.id AND scoped_ratings.rateable_type = '%s' AND scoped_ratings.user_id = %d), 0)",
            FavoriteableType::PLAYABLE->value,
            $user->id,
        );
    }

    /** @param array<int> $ratings */
    private static function whereRating(SongBuilder $query, User $user, Operator $operator, array $ratings): void
    {
        $column = self::ratingColumn($user);

        match ($operator) {
            Operator::IS => $query->whereRaw("$column = ?", [$ratings[0]]),
            Operator::IS_NOT => $query->whereRaw("$column <> ?", [$ratings[0]]),
            Operator::IS_GREATER_THAN => $query->whereRaw("$column > ?", [$ratings[0]]),
            Operator::IS_LESS_THAN => $query->whereRaw("$column < ?", [$ratings[0]]),
            Operator::IS_BETWEEN => $query->whereRaw("$column BETWEEN ? AND ?", $ratings),
            default => throw new LogicException("Ratings can't be matched with {$operator->value}."),
        };
    }

    private static function whereFavorite(SongBuilder $query, User $user, bool $favorite): void
    {
        $query->{$favorite ? 'whereExists' : 'whereNotExists'}(static function (QueryBuilder $favorites) use (
            $user,
        ): void {
            $favorites
                ->selectRaw('1')
                ->from('favorites as scoped_favorites')
                ->whereColumn('scoped_favorites.favoriteable_id', 'songs.id')
                ->where('scoped_favorites.favoriteable_type', FavoriteableType::PLAYABLE->value)
                ->where('scoped_favorites.user_id', $user->id);
        });
    }

    /**
     * Only playlists the user owns, or collaborates on in Koel Plus, count.
     */
    private static function whereInPlaylist(SongBuilder $query, User $user, string $playlistId, bool $inPlaylist): void
    {
        $query->{$inPlaylist ? 'whereExists' : 'whereNotExists'}(static function (QueryBuilder $playlistSongs) use (
            $user,
            $playlistId,
        ): void {
            $playlistSongs
                ->selectRaw('1')
                ->from('playlist_song as scoped_playlist_song')
                ->join(
                    'playlist_user as scoped_playlist_user',
                    'scoped_playlist_user.playlist_id',
                    'scoped_playlist_song.playlist_id',
                )
                ->whereColumn('scoped_playlist_song.song_id', 'songs.id')
                ->where('scoped_playlist_song.playlist_id', $playlistId)
                ->where('scoped_playlist_user.user_id', $user->id)
                ->when(License::isCommunity(), static fn (QueryBuilder $owned) => $owned->where(
                    'scoped_playlist_user.role',
                    'owner',
                ));
        });
    }

    /**
     * A song counts as tagged when the tag is on the song itself, its album, or its artist.
     */
    private static function whereTagged(SongBuilder $query, User $user, string $tagId, bool $tagged): void
    {
        $query->{$tagged ? 'whereExists' : 'whereNotExists'}(static function (QueryBuilder $tags) use (
            $user,
            $tagId,
        ): void {
            $tags
                ->selectRaw('1')
                ->from('tags as scoped_tags')
                ->where('scoped_tags.id', $tagId)
                ->where('scoped_tags.user_id', $user->id)
                ->where(static function (QueryBuilder $taggables): void {
                    $taggables
                        ->whereExists(
                            static fn (QueryBuilder $songTags) => $songTags
                                ->selectRaw('1')
                                ->from('song_tag')
                                ->whereColumn('song_tag.tag_id', 'scoped_tags.id')
                                ->whereColumn('song_tag.song_id', 'songs.id'),
                        )
                        ->orWhereExists(
                            static fn (QueryBuilder $albumTags) => $albumTags
                                ->selectRaw('1')
                                ->from('album_tag')
                                ->whereColumn('album_tag.tag_id', 'scoped_tags.id')
                                ->whereColumn('album_tag.album_id', 'songs.album_id'),
                        )
                        ->orWhereExists(
                            static fn (QueryBuilder $artistTags) => $artistTags
                                ->selectRaw('1')
                                ->from('artist_tag')
                                ->whereColumn('artist_tag.tag_id', 'scoped_tags.id')
                                ->whereColumn('artist_tag.artist_id', 'songs.artist_id'),
                        );
                });
        });
    }
}
