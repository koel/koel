<?php

use App\Helpers\Uuid;
use App\Http\Controllers\API\ActivateLicenseController;
use App\Http\Controllers\API\AiController;
use App\Http\Controllers\API\AlbumController;
use App\Http\Controllers\API\AlbumSearchController;
use App\Http\Controllers\API\AlbumSongController;
use App\Http\Controllers\API\Artist\ArtistAlbumController;
use App\Http\Controllers\API\Artist\ArtistController;
use App\Http\Controllers\API\Artist\ArtistSongController;
use App\Http\Controllers\API\Artist\FetchArtistEventsController;
use App\Http\Controllers\API\Artist\FetchArtistInformationController;
use App\Http\Controllers\API\ArtistSearchController;
use App\Http\Controllers\API\Auth\LoginWithCredentialsController;
use App\Http\Controllers\API\Auth\LoginWithOneTimeTokenController;
use App\Http\Controllers\API\Auth\LogoutController;
use App\Http\Controllers\API\Auth\LogOutOtherSessionsController;
use App\Http\Controllers\API\Auth\Passkey\ConfirmationOptionsController as PasskeyConfirmationOptionsController;
use App\Http\Controllers\API\Auth\Passkey\LoginController as PasskeyLoginController;
use App\Http\Controllers\API\Auth\Passkey\LoginOptionsController as PasskeyLoginOptionsController;
use App\Http\Controllers\API\Auth\Passkey\PasskeyController;
use App\Http\Controllers\API\Auth\Passkey\RegistrationOptionsController as PasskeyRegistrationOptionsController;
use App\Http\Controllers\API\Auth\TwoFactor\ConfirmController as ConfirmTwoFactorController;
use App\Http\Controllers\API\Auth\TwoFactor\DisableController as DisableTwoFactorController;
use App\Http\Controllers\API\Auth\TwoFactor\EnrollController as EnrollTwoFactorController;
use App\Http\Controllers\API\Auth\TwoFactor\RegenerateRecoveryCodesController;
use App\Http\Controllers\API\Auth\TwoFactorChallengeController;
use App\Http\Controllers\API\ChangePasswordController;
use App\Http\Controllers\API\ConfirmEmailChangeController;
use App\Http\Controllers\API\DisconnectFromLastfmController;
use App\Http\Controllers\API\Embed\EmbedController;
use App\Http\Controllers\API\Embed\EmbedOptionsController;
use App\Http\Controllers\API\EqualizerPresetController;
use App\Http\Controllers\API\ExcerptSearchController;
use App\Http\Controllers\API\FavoriteController;
use App\Http\Controllers\API\FetchAlbumInformationController;
use App\Http\Controllers\API\FetchAlbumThumbnailController;
use App\Http\Controllers\API\FetchDemoCreditsController;
use App\Http\Controllers\API\FetchFavoriteSongsController;
use App\Http\Controllers\API\FetchHiddenSongsController;
use App\Http\Controllers\API\FetchInitialDataController;
use App\Http\Controllers\API\FetchLibraryStatisticsController;
use App\Http\Controllers\API\FetchListeningStatisticsController;
use App\Http\Controllers\API\FetchNearbyEventsController;
use App\Http\Controllers\API\FetchOverviewController;
use App\Http\Controllers\API\FetchRadioStationStreamUrlController;
use App\Http\Controllers\API\FetchRandomAlbumsController;
use App\Http\Controllers\API\FetchRandomArtistsController;
use App\Http\Controllers\API\FetchRecentlyPlayedSongController;
use App\Http\Controllers\API\FetchSharedTagsController;
use App\Http\Controllers\API\FetchSongDownloadUrlController;
use App\Http\Controllers\API\FetchSongPlayUrlController;
use App\Http\Controllers\API\FetchSongsByIdsController;
use App\Http\Controllers\API\FetchSongsForQueueController;
use App\Http\Controllers\API\FetchSongsToQueueByGenreController;
use App\Http\Controllers\API\FetchSongsToQueueByTagController;
use App\Http\Controllers\API\FetchSongWaveformController;
use App\Http\Controllers\API\ForgotPasswordController;
use App\Http\Controllers\API\GenreController;
use App\Http\Controllers\API\GetLastfmAuthorizationUrlController;
use App\Http\Controllers\API\GetOneTimeTokenController;
use App\Http\Controllers\API\HideSongsController;
use App\Http\Controllers\API\LambdaSongController as S3SongController;
use App\Http\Controllers\API\LikeMultipleSongsController;
use App\Http\Controllers\API\ListenBrainzTokenController;
use App\Http\Controllers\API\Me\RegenerateSubsonicApiKeyController;
use App\Http\Controllers\API\MediaBrowser\FetchFolderSongsController;
use App\Http\Controllers\API\MediaBrowser\FetchRecursiveFolderSongsController;
use App\Http\Controllers\API\MediaBrowser\FetchSubfoldersController;
use App\Http\Controllers\API\MediaBrowser\PaginateFolderSongsController;
use App\Http\Controllers\API\MoveFavoriteSongsController;
use App\Http\Controllers\API\MovePlaylistSongsController;
use App\Http\Controllers\API\PaginateAlbumsByTagController;
use App\Http\Controllers\API\PaginateArtistsByTagController;
use App\Http\Controllers\API\PaginatePodcastsByTagController;
use App\Http\Controllers\API\PaginateRadioStationsByTagController;
use App\Http\Controllers\API\PaginateSongsByGenreController;
use App\Http\Controllers\API\PaginateSongsByTagController;
use App\Http\Controllers\API\PlaylistCollaboration\AcceptPlaylistCollaborationInviteController;
use App\Http\Controllers\API\PlaylistCollaboration\CreatePlaylistCollaborationTokenController;
use App\Http\Controllers\API\PlaylistCollaboration\PlaylistCollaboratorController;
use App\Http\Controllers\API\PlaylistController;
use App\Http\Controllers\API\PlaylistFolderController;
use App\Http\Controllers\API\PlaylistFolderPlaylistController;
use App\Http\Controllers\API\PlaylistSongController;
use App\Http\Controllers\API\Podcast\PodcastController;
use App\Http\Controllers\API\Podcast\PodcastEpisodeController;
use App\Http\Controllers\API\Podcast\UnsubscribeFromPodcastController;
use App\Http\Controllers\API\PrivatizeSongsController;
use App\Http\Controllers\API\ProfileController;
use App\Http\Controllers\API\PublicizeSongsController;
use App\Http\Controllers\API\QueueStateController;
use App\Http\Controllers\API\RadioStationController;
use App\Http\Controllers\API\RadioStationNowPlayingController;
use App\Http\Controllers\API\RateAlbumController;
use App\Http\Controllers\API\RateArtistController;
use App\Http\Controllers\API\RatePodcastController;
use App\Http\Controllers\API\RateSongController;
use App\Http\Controllers\API\RegisterPlayController;
use App\Http\Controllers\API\ResetPasswordController;
use App\Http\Controllers\API\ScrobbleController;
use App\Http\Controllers\API\SearchYouTubeController;
use App\Http\Controllers\API\SetLastfmSessionKeyController;
use App\Http\Controllers\API\Settings\UpdateAiSettingsController;
use App\Http\Controllers\API\Settings\UpdateBrandingController;
use App\Http\Controllers\API\Settings\UpdateMediaPathController;
use App\Http\Controllers\API\Settings\UpdateYouTubeSettingsController;
use App\Http\Controllers\API\SongController;
use App\Http\Controllers\API\SongSearchController;
use App\Http\Controllers\API\TagController;
use App\Http\Controllers\API\ThemeController;
use App\Http\Controllers\API\ToggleLikeSongController;
use App\Http\Controllers\API\UnhideSongsController;
use App\Http\Controllers\API\UnlikeMultipleSongsController;
use App\Http\Controllers\API\UpdatePlaybackStatusController;
use App\Http\Controllers\API\UpdateTaggableTagsController;
use App\Http\Controllers\API\UpdateUserPreferenceController;
use App\Http\Controllers\API\Upload\CompletePresignedUploadController;
use App\Http\Controllers\API\Upload\DiscardAllDuplicateUploadsController;
use App\Http\Controllers\API\Upload\DiscardDuplicateUploadController;
use App\Http\Controllers\API\Upload\FetchDuplicateUploadsController;
use App\Http\Controllers\API\Upload\KeepAllDuplicateUploadsController;
use App\Http\Controllers\API\Upload\KeepDuplicateUploadController;
use App\Http\Controllers\API\Upload\PresignUploadController;
use App\Http\Controllers\API\Upload\UploadSongController;
use App\Http\Controllers\API\UserController;
use App\Http\Controllers\API\UserInvitationController;
use App\Http\Middleware\AllowPasskeysFromRequestOrigin;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Broadcast;
use Illuminate\Support\Facades\Route;

Route::prefix('api')
    ->middleware('api')
    // @mago-ignore lint:halstead (a flat list of route definitions, not logic to break up)
    ->group(static function (): void {
        Route::get('ping', static fn (): null => null);

        Route::middleware('throttle:10,1')->group(static function (): void {
            Route::post('me', LoginWithCredentialsController::class)->name('auth.login');
            Route::post('me/otp', LoginWithOneTimeTokenController::class);
            Route::post('me/two-factor-challenge', TwoFactorChallengeController::class);
            Route::middleware(AllowPasskeysFromRequestOrigin::class)->group(static function (): void {
                Route::get('me/passkey-login-options', PasskeyLoginOptionsController::class);
                Route::post('me/passkey-login', PasskeyLoginController::class);
            });

            Route::delete('me', LogoutController::class);

            Route::post('forgot-password', ForgotPasswordController::class);
            Route::post('reset-password', ResetPasswordController::class);

            Route::get('invitations', [UserInvitationController::class, 'get']);
            Route::post('invitations/accept', [UserInvitationController::class, 'accept']);

            Route::post('email-change/confirm/{user}', ConfirmEmailChangeController::class)
                ->middleware('signed:relative')
                ->name('email-change.confirm');
        });

        Route::middleware(['embeds.enabled', 'throttle:60,1,embeds'])->group(static function (): void {
            Route::get('embeds/{embed}/{options}', [EmbedController::class, 'getPayload'])->name('embeds.payload');
            Route::post('embed-options', [EmbedOptionsController::class, 'encrypt']);
        });

        // @mago-ignore lint:halstead (a flat list of route definitions, not logic to break up)
        Route::middleware('auth')->group(static function (): void {
            Route::get('one-time-token', GetOneTimeTokenController::class);
            // @mago-ignore lint:prefer-first-class-callable (a facade callable is resolved when the
            // route is defined, which hands Broadcast::auth the wrong request)
            Route::post('broadcasting/auth', static fn (Request $request): mixed => Broadcast::auth($request))->name(
                'broadcasting.auth',
            );

            Route::get('overview', FetchOverviewController::class);
            Route::get('data', FetchInitialDataController::class);

            Route::get('queue/fetch', FetchSongsForQueueController::class);
            Route::put('queue/playback-status', UpdatePlaybackStatusController::class);
            Route::get('queue/state', [QueueStateController::class, 'show']);
            Route::put('queue/state', [QueueStateController::class, 'update']);

            Route::put('settings/media-path', UpdateMediaPathController::class);
            Route::put('settings/branding', UpdateBrandingController::class);
            Route::put('settings/ai', UpdateAiSettingsController::class);
            Route::put('settings/youtube', UpdateYouTubeSettingsController::class);

            Route::get('albums/random', FetchRandomAlbumsController::class);
            Route::apiResource('albums', AlbumController::class);
            Route::apiResource('albums.songs', AlbumSongController::class);

            Route::get('artists/random', FetchRandomArtistsController::class);
            Route::apiResource('artists', ArtistController::class);
            Route::apiResource('artists.albums', ArtistAlbumController::class);
            Route::apiResource('artists.songs', ArtistSongController::class);

            Route::post('songs/{song}/scrobble', ScrobbleController::class)->where(['song' => Uuid::REGEX]);

            Route::get('songs/{song}/play-url', FetchSongPlayUrlController::class)->where(['song' => Uuid::REGEX]);

            if (config('koel.download.allow')) {
                Route::get('songs/{song}/download-url', FetchSongDownloadUrlController::class)->where([
                    'song' => Uuid::REGEX,
                ]);
            }

            Route::get('songs/{song}/waveform', FetchSongWaveformController::class)->where([
                'song' => Uuid::REGEX,
            ])->middleware('cache.headers:private;no_cache;etag');

            Route::apiResource('songs', SongController::class)
                ->except('update', 'destroy')
                ->where(['song' => Uuid::REGEX]);

            Route::put('songs', [SongController::class, 'update']);
            Route::delete('songs', [SongController::class, 'destroy']);

            // Fetch songs under several folder paths (may include multiple nested levels).
            // This is a POST request because the folder paths may be long.
            Route::post('songs/by-folders', FetchRecursiveFolderSongsController::class);
            Route::post('songs/by-ids', FetchSongsByIdsController::class);

            // Fetch songs **directly** in a specific folder path (or the media root if no path is specified)
            Route::get('songs/in-folder', FetchFolderSongsController::class);

            Route::post('upload', UploadSongController::class);
            Route::post('upload/presign', PresignUploadController::class);
            Route::post('upload/complete', CompletePresignedUploadController::class);
            Route::get('duplicate-uploads', FetchDuplicateUploadsController::class);
            Route::post('duplicate-uploads/{duplicateUpload}', KeepDuplicateUploadController::class);
            Route::post('duplicate-uploads', KeepAllDuplicateUploadsController::class);
            Route::delete('duplicate-uploads/{duplicateUpload}', DiscardDuplicateUploadController::class);
            Route::delete('duplicate-uploads', DiscardAllDuplicateUploadsController::class);

            // Interaction routes
            Route::post('interaction/play', RegisterPlayController::class);

            // Like/unlike routes (deprecated)
            Route::post('interaction/like', ToggleLikeSongController::class);
            Route::post('interaction/batch/like', LikeMultipleSongsController::class);
            Route::post('interaction/batch/unlike', UnlikeMultipleSongsController::class);

            Route::post('favorites/toggle', [FavoriteController::class, 'toggle']);
            Route::post('favorites/move', MoveFavoriteSongsController::class);
            Route::post('favorites', [FavoriteController::class, 'store']);
            Route::delete('favorites', [FavoriteController::class, 'destroy']);

            Route::get('songs/recently-played', FetchRecentlyPlayedSongController::class);
            Route::get('songs/favorite', FetchFavoriteSongsController::class); // @deprecated
            Route::get('songs/favorites', FetchFavoriteSongsController::class);
            Route::get('songs/hidden', FetchHiddenSongsController::class);
            Route::post('songs/hide', HideSongsController::class);
            Route::post('songs/unhide', UnhideSongsController::class);

            Route::put('songs/{song}/rating', RateSongController::class)->where(['song' => Uuid::REGEX]);
            Route::put('albums/{album}/rating', RateAlbumController::class);
            Route::put('artists/{artist}/rating', RateArtistController::class);
            Route::put('podcasts/{podcast}/rating', RatePodcastController::class)->where([
                'podcast' => Uuid::REGEX,
            ])->middleware('podcasts.enabled');

            Route::apiResource('playlist-folders', PlaylistFolderController::class);
            Route::apiResource('playlist-folders.playlists', PlaylistFolderPlaylistController::class)->except(
                'destroy',
            );
            Route::delete('playlist-folders/{playlistFolder}/playlists', [
                PlaylistFolderPlaylistController::class,
                'destroy',
            ]);

            // Playlist routes
            Route::apiResource('playlists', PlaylistController::class);
            Route::apiResource('playlists.songs', PlaylistSongController::class)->except('destroy');
            Route::delete('playlists/{playlist}/songs', [PlaylistSongController::class, 'destroy']);
            Route::post('playlists/{playlist}/songs/move', MovePlaylistSongsController::class);

            // Genre routes
            Route::get('genres/{genre?}/songs', PaginateSongsByGenreController::class);
            Route::get('genres/{genre?}/songs/queue', FetchSongsToQueueByGenreController::class);
            Route::get('genres', [GenreController::class, 'index']);
            Route::get('genres/{genre}', [GenreController::class, 'show']);

            Route::post('tags/shared', FetchSharedTagsController::class);
            Route::put('tags/assignments', UpdateTaggableTagsController::class);
            Route::get('tags/{tag}/songs', PaginateSongsByTagController::class);
            Route::get('tags/{tag}/songs/queue', FetchSongsToQueueByTagController::class);
            Route::get('tags/{tag}/albums', PaginateAlbumsByTagController::class);
            Route::get('tags/{tag}/artists', PaginateArtistsByTagController::class);
            Route::get('tags/{tag}/podcasts', PaginatePodcastsByTagController::class)->middleware('podcasts.enabled');
            Route::get('tags/{tag}/radio-stations', PaginateRadioStationsByTagController::class)->middleware(
                'radio.enabled',
            );
            Route::apiResource('tags', TagController::class)->only(['index', 'show', 'update', 'destroy']);

            Route::apiResource('users', UserController::class)->except('show');

            // User and user profile routes
            Route::apiResource('user', UserController::class)->except('show');
            Route::get('me', [ProfileController::class, 'show']);
            Route::put('me', [ProfileController::class, 'update']);
            Route::put('me/password', ChangePasswordController::class);
            Route::delete('me/sessions/others', LogOutOtherSessionsController::class);
            Route::patch('me/preferences', UpdateUserPreferenceController::class);
            Route::post('me/equalizer-presets', [EqualizerPresetController::class, 'store']);
            Route::delete('me/equalizer-presets/{id}', [EqualizerPresetController::class, 'destroy']);
            Route::post('me/subsonic-api-key/regenerate', RegenerateSubsonicApiKeyController::class);
            Route::get('me/listening-statistics', FetchListeningStatisticsController::class);
            Route::get('me/library-statistics', FetchLibraryStatisticsController::class);

            Route::post('me/two-factor', EnrollTwoFactorController::class);
            Route::post('me/two-factor/confirm', ConfirmTwoFactorController::class);
            Route::post('me/two-factor/recovery-codes', RegenerateRecoveryCodesController::class);
            Route::delete('me/two-factor', DisableTwoFactorController::class);

            Route::middleware(AllowPasskeysFromRequestOrigin::class)->group(static function (): void {
                Route::get('me/passkeys/confirmation-options', PasskeyConfirmationOptionsController::class);
                Route::post('me/passkeys/registration-options', PasskeyRegistrationOptionsController::class);
                Route::apiResource('me/passkeys', PasskeyController::class)->only(['index', 'store', 'destroy']);
            });

            // Last.fm-related routes
            Route::get('lastfm/authorization-url', GetLastfmAuthorizationUrlController::class);
            Route::post('lastfm/session-key', SetLastfmSessionKeyController::class);
            Route::delete('lastfm/disconnect', DisconnectFromLastfmController::class)->name('lastfm.disconnect');

            // ListenBrainz-related routes
            Route::post('listenbrainz/token', [ListenBrainzTokenController::class, 'store']);
            Route::delete('listenbrainz/token', [ListenBrainzTokenController::class, 'destroy']);

            Route::get('youtube/search/song/{song}', SearchYouTubeController::class);

            // Media information routes
            Route::get('albums/{album}/information', FetchAlbumInformationController::class);
            Route::get('artists/{artist}/information', FetchArtistInformationController::class);

            // Events (shows) routes
            Route::get('artists/{artist}/events', FetchArtistEventsController::class);
            Route::get('nearby-events', FetchNearbyEventsController::class);

            // Cover/image routes
            Route::get('albums/{album}/thumbnail', FetchAlbumThumbnailController::class);

            // deprecated routes
            Route::get('album/{album}/thumbnail', FetchAlbumThumbnailController::class);

            Route::get('search', ExcerptSearchController::class);
            Route::get('search/songs', SongSearchController::class);
            Route::get('search/albums', AlbumSearchController::class);
            Route::get('search/artists', ArtistSearchController::class);

            Route::post('invitations', [UserInvitationController::class, 'invite']);
            Route::delete('invitations', [UserInvitationController::class, 'revoke']);

            Route::put('songs/publicize', PublicizeSongsController::class);
            Route::put('songs/privatize', PrivatizeSongsController::class);

            // License routes
            Route::post('licenses/activate', ActivateLicenseController::class);

            // Playlist collaboration routes
            Route::post('playlists/{playlist}/collaborators/invite', CreatePlaylistCollaborationTokenController::class);
            Route::post('playlists/collaborators/accept', AcceptPlaylistCollaborationInviteController::class);
            Route::get('playlists/{playlist}/collaborators', [PlaylistCollaboratorController::class, 'index']);
            Route::delete('playlists/{playlist}/collaborators', [PlaylistCollaboratorController::class, 'destroy']);

            // Podcast routes
            Route::middleware('podcasts.enabled')->group(static function (): void {
                Route::apiResource('podcasts', PodcastController::class)->only(['index', 'store', 'show']);
                Route::apiResource('podcasts.episodes', PodcastEpisodeController::class)->only(['index']);
                Route::delete('podcasts/{podcast}/subscriptions', UnsubscribeFromPodcastController::class);
            });

            // Media browser routes
            Route::get('browse/folders', FetchSubfoldersController::class);
            Route::get('browse/songs', PaginateFolderSongsController::class);

            // Radio station routes
            Route::group(['prefix' => 'radio', 'middleware' => 'radio.enabled'], static function (): void {
                Route::apiResource('stations', RadioStationController::class);
                Route::get('stations/{radioStation}/now-playing', RadioStationNowPlayingController::class);
                Route::get('stations/{radioStation}/stream-url', FetchRadioStationStreamUrlController::class);
            });

            // AI assistant
            Route::post('ai/prompt', AiController::class)->middleware('throttle:10,1');

            // Theme routes
            Route::apiResource('themes', ThemeController::class)->except('show', 'update');

            // Embed routes
            Route::middleware('embeds.enabled')->group(static function (): void {
                Route::post('embeds/resolve', [EmbedController::class, 'resolveForEmbeddable']);
            });
        });

        // Object-storage (S3) routes
        Route::middleware('os.auth')
            ->prefix('os/s3')
            ->group(static function (): void {
                Route::post('song', [S3SongController::class, 'put'])->name('s3.song.put'); // we follow AWS's convention here.
                Route::delete('song', [S3SongController::class, 'remove'])->name('s3.song.remove'); // and here.
            });

        Route::get('demo/credits', FetchDemoCreditsController::class);
    });
