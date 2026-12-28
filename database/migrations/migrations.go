package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_06_000001_rebuild_cache_table", Run: requirePHPMigrations(rebuildCacheTable)},
	{Name: "2026_12_06_000002_rebuild_cache_locks_table", Run: rebuildCacheLocksTable},
	{Name: "2026_12_06_000003_rebuild_encyclopedia_cache_table", Run: rebuildEncyclopediaCacheTable},
	{Name: "2026_12_08_000001_store_cache_expirations_as_datetimes", Run: storeCacheExpirationsAsDatetimes},
	{Name: "2026_12_09_000001_rebuild_queue_tables", Run: rebuildQueueTables},
	{Name: "2026_12_10_000001_create_broadcast_events_table", Run: createBroadcastEventsTable},
	{Name: "2026_12_11_000001_create_playlist_radios_table", Run: createPlaylistRadiosTable},
	{Name: "2026_12_12_000001_create_listening_sessions_tables", Run: createListeningSessionsTables},
	{Name: "2026_12_12_190653_add_limit_and_order_to_playlists_table", Run: addLimitAndOrderToPlaylistsTable},
	{Name: "2026_12_13_000001_add_organization_id_to_broadcast_events_table", Run: addOrganizationIDToBroadcastEventsTable},
	{Name: "2026_12_14_000001_add_genre_and_artist_to_playlist_radios_table", Run: addGenreAndArtistToPlaylistRadiosTable},
	{Name: "2026_12_16_000001_use_one_collation_for_all_tables", Run: useOneCollationForAllTables},
	{Name: "2026_12_16_000002_add_library_owner_to_playlist_radios_table", Run: addLibraryOwnerToPlaylistRadiosTable},
	{Name: "2026_12_17_000001_add_song_and_genre_index_to_genre_song_table", Run: addSongAndGenreIndexToGenreSongTable},
	{Name: "2026_12_20_000001_add_code_to_listening_sessions_table", Run: addCodeToListeningSessionsTable},
	{Name: "2026_12_28_164503_add_last_validated_at_to_licenses_table", Run: addLastValidatedAtToLicensesTable},
	{Name: "2026_12_28_210000_create_tags_tables", Run: createTagsTables},
	{Name: "2026_12_28_220000_create_podcast_and_radio_station_tag_tables", Run: createPodcastAndRadioStationTagTables},
}
