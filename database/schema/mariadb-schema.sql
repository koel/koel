/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*M!100616 SET @OLD_NOTE_VERBOSITY=@@NOTE_VERBOSITY, NOTE_VERBOSITY=0 */;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `agent_conversation_messages` (
  `id` varchar(36) NOT NULL,
  `conversation_id` varchar(36) NOT NULL,
  `user_id` bigint(20) unsigned DEFAULT NULL,
  `agent` varchar(191) NOT NULL,
  `role` varchar(25) NOT NULL,
  `content` text NOT NULL,
  `attachments` text NOT NULL,
  `tool_calls` text NOT NULL,
  `tool_results` text NOT NULL,
  `usage` text NOT NULL,
  `meta` text NOT NULL,
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `conversation_index` (`conversation_id`,`user_id`,`updated_at`),
  KEY `agent_conversation_messages_user_id_index` (`user_id`),
  KEY `agent_conversation_messages_conversation_id_index` (`conversation_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `agent_conversation_messages` DISABLE KEYS */;
/*!40000 ALTER TABLE `agent_conversation_messages` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `agent_conversations` (
  `id` varchar(36) NOT NULL,
  `user_id` bigint(20) unsigned DEFAULT NULL,
  `title` varchar(191) NOT NULL,
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `agent_conversations_user_id_updated_at_index` (`user_id`,`updated_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `agent_conversations` DISABLE KEYS */;
/*!40000 ALTER TABLE `agent_conversations` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `albums` (
  `artist_id` varchar(26) DEFAULT NULL,
  `name` varchar(4064) NOT NULL,
  `cover` varchar(191) NOT NULL DEFAULT '',
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  `year` smallint(6) DEFAULT NULL,
  `id` varchar(26) NOT NULL,
  `user_id` int(10) unsigned DEFAULT NULL,
  `artist_name` varchar(191) DEFAULT NULL,
  `mbid` varchar(36) DEFAULT NULL,
  `description` text DEFAULT NULL,
  `small_cover` varchar(191) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `albums_public_id_unique` (`id`),
  KEY `albums_user_id_index` (`user_id`),
  KEY `albums_artist_name_index` (`artist_name`),
  KEY `albums_artist_id_foreign` (`artist_id`),
  KEY `albums_mbid_index` (`mbid`),
  FULLTEXT KEY `albums_name_fulltext` (`name`),
  CONSTRAINT `albums_artist_id_foreign` FOREIGN KEY (`artist_id`) REFERENCES `artists` (`id`) ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT `albums_user_id_foreign` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `albums` DISABLE KEYS */;
/*!40000 ALTER TABLE `albums` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `artists` (
  `name` varchar(4064) NOT NULL,
  `image` varchar(191) DEFAULT NULL,
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  `id` varchar(26) NOT NULL,
  `user_id` int(10) unsigned DEFAULT NULL,
  `mbid` varchar(36) DEFAULT NULL,
  `description` text DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `artists_public_id_unique` (`id`),
  KEY `artists_user_id_index` (`user_id`),
  KEY `artists_mbid_index` (`mbid`),
  CONSTRAINT `artists_user_id_foreign` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `artists` DISABLE KEYS */;
/*!40000 ALTER TABLE `artists` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `audits` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `user_type` varchar(191) DEFAULT NULL,
  `user_id` bigint(20) unsigned DEFAULT NULL,
  `event` varchar(191) NOT NULL,
  `auditable_type` varchar(191) NOT NULL,
  `auditable_id` varchar(191) NOT NULL,
  `old_values` text DEFAULT NULL,
  `new_values` text DEFAULT NULL,
  `url` text DEFAULT NULL,
  `ip_address` varchar(45) DEFAULT NULL,
  `user_agent` varchar(1023) DEFAULT NULL,
  `tags` varchar(191) DEFAULT NULL,
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `audits_auditable_type_auditable_id_index` (`auditable_type`,`auditable_id`),
  KEY `audits_user_id_user_type_index` (`user_id`,`user_type`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `audits` DISABLE KEYS */;
/*!40000 ALTER TABLE `audits` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `duplicate_uploads` (
  `id` uuid NOT NULL,
  `user_id` int(10) unsigned NOT NULL,
  `existing_song_id` varchar(191) DEFAULT NULL,
  `location` varchar(191) NOT NULL,
  `storage` varchar(191) NOT NULL,
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  `file_name` varchar(191) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `duplicate_uploads_user_id_foreign` (`user_id`),
  KEY `duplicate_uploads_existing_song_id_foreign` (`existing_song_id`),
  CONSTRAINT `duplicate_uploads_existing_song_id_foreign` FOREIGN KEY (`existing_song_id`) REFERENCES `songs` (`id`) ON DELETE SET NULL,
  CONSTRAINT `duplicate_uploads_user_id_foreign` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `duplicate_uploads` DISABLE KEYS */;
/*!40000 ALTER TABLE `duplicate_uploads` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `embeds` (
  `id` varchar(26) NOT NULL,
  `user_id` int(10) unsigned NOT NULL,
  `embeddable_id` varchar(36) DEFAULT NULL,
  `embeddable_type` varchar(191) NOT NULL,
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `embeds_user_id_foreign` (`user_id`),
  KEY `embeds_embeddable_id_index` (`embeddable_id`),
  CONSTRAINT `embeds_user_id_foreign` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `embeds` DISABLE KEYS */;
/*!40000 ALTER TABLE `embeds` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `encyclopedia_cache` (
  `key` varchar(191) NOT NULL,
  `value` mediumtext NOT NULL,
  `expiration` int(11) NOT NULL,
  PRIMARY KEY (`key`),
  KEY `encyclopedia_cache_expiration_index` (`expiration`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `encyclopedia_cache` DISABLE KEYS */;
/*!40000 ALTER TABLE `encyclopedia_cache` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `failed_jobs` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `uuid` varchar(191) NOT NULL,
  `connection` text NOT NULL,
  `queue` text NOT NULL,
  `payload` longtext NOT NULL,
  `exception` longtext NOT NULL,
  `failed_at` timestamp NOT NULL DEFAULT current_timestamp(),
  PRIMARY KEY (`id`),
  UNIQUE KEY `failed_jobs_uuid_unique` (`uuid`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `failed_jobs` DISABLE KEYS */;
/*!40000 ALTER TABLE `failed_jobs` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `favorites` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `user_id` int(10) unsigned NOT NULL,
  `favoriteable_id` varchar(36) NOT NULL,
  `favoriteable_type` varchar(191) NOT NULL DEFAULT 'playable',
  `created_at` timestamp NOT NULL DEFAULT current_timestamp(),
  `position` int(10) unsigned NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`),
  UNIQUE KEY `favorites_user_id_favoriteable_id_favoriteable_type_unique` (`user_id`,`favoriteable_id`,`favoriteable_type`),
  KEY `favorites_user_id_favoriteable_type_index` (`user_id`,`favoriteable_type`),
  KEY `favorites_position_index` (`position`),
  CONSTRAINT `favorites_user_id_foreign` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `favorites` DISABLE KEYS */;
/*!40000 ALTER TABLE `favorites` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `folders` (
  `id` varchar(36) NOT NULL,
  `parent_id` varchar(36) DEFAULT NULL,
  `path` text NOT NULL,
  `hash` varchar(32) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `folders_hash_unique` (`hash`),
  KEY `folders_parent_id_index` (`parent_id`),
  CONSTRAINT `folders_parent_id_foreign` FOREIGN KEY (`parent_id`) REFERENCES `folders` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `folders` DISABLE KEYS */;
/*!40000 ALTER TABLE `folders` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `genre_song` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `song_id` varchar(36) NOT NULL,
  `genre_id` bigint(20) unsigned NOT NULL,
  PRIMARY KEY (`id`),
  KEY `genre_song_song_id_index` (`song_id`),
  KEY `genre_song_genre_id_index` (`genre_id`),
  CONSTRAINT `genre_song_genre_id_foreign` FOREIGN KEY (`genre_id`) REFERENCES `genres` (`id`) ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT `genre_song_song_id_foreign` FOREIGN KEY (`song_id`) REFERENCES `songs` (`id`) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `genre_song` DISABLE KEYS */;
/*!40000 ALTER TABLE `genre_song` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `genres` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `public_id` varchar(26) NOT NULL,
  `name` varchar(191) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `genres_public_id_unique` (`public_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `genres` DISABLE KEYS */;
/*!40000 ALTER TABLE `genres` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `hidden_songs` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `user_id` int(10) unsigned NOT NULL,
  `song_id` varchar(36) NOT NULL,
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `hidden_songs_user_id_song_id_unique` (`user_id`,`song_id`),
  KEY `hidden_songs_song_id_foreign` (`song_id`),
  CONSTRAINT `hidden_songs_song_id_foreign` FOREIGN KEY (`song_id`) REFERENCES `songs` (`id`) ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT `hidden_songs_user_id_foreign` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `hidden_songs` DISABLE KEYS */;
/*!40000 ALTER TABLE `hidden_songs` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `interactions` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `user_id` int(10) unsigned NOT NULL,
  `song_id` varchar(36) NOT NULL,
  `play_count` int(11) NOT NULL DEFAULT 0,
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  `last_played_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `interactions_user_id_song_id_index` (`user_id`,`song_id`),
  KEY `interactions_song_id_user_id_last_played_at_index` (`song_id`,`user_id`,`last_played_at`),
  CONSTRAINT `interactions_song_id_foreign` FOREIGN KEY (`song_id`) REFERENCES `songs` (`id`) ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT `interactions_user_id_foreign` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `interactions` DISABLE KEYS */;
/*!40000 ALTER TABLE `interactions` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `jobs` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `queue` varchar(191) NOT NULL,
  `payload` longtext NOT NULL,
  `attempts` tinyint(3) unsigned NOT NULL,
  `reserved_at` int(10) unsigned DEFAULT NULL,
  `available_at` int(10) unsigned NOT NULL,
  `created_at` int(10) unsigned NOT NULL,
  PRIMARY KEY (`id`),
  KEY `jobs_queue_index` (`queue`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `jobs` DISABLE KEYS */;
/*!40000 ALTER TABLE `jobs` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `licenses` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `key` text NOT NULL,
  `hash` varchar(191) DEFAULT NULL,
  `instance` text DEFAULT NULL,
  `meta` text DEFAULT NULL,
  `expires_at` timestamp NULL DEFAULT NULL,
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `licenses_hash_unique` (`hash`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `licenses` DISABLE KEYS */;
/*!40000 ALTER TABLE `licenses` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `migrations` (
  `id` int(10) unsigned NOT NULL AUTO_INCREMENT,
  `migration` varchar(191) NOT NULL,
  `batch` int(11) NOT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `migrations` DISABLE KEYS */;
INSERT INTO `migrations` VALUES (1,'2014_10_12_000000_create_users_table',1);
INSERT INTO `migrations` VALUES (2,'2014_10_12_100000_create_password_resets_table',1);
INSERT INTO `migrations` VALUES (3,'2015_11_23_074600_create_artists_table',1);
INSERT INTO `migrations` VALUES (4,'2015_11_23_074709_create_albums_table',1);
INSERT INTO `migrations` VALUES (5,'2015_11_23_074713_create_songs_table',1);
INSERT INTO `migrations` VALUES (6,'2015_11_23_074723_create_playlists_table',1);
INSERT INTO `migrations` VALUES (7,'2015_11_23_074733_create_interactions_table',1);
INSERT INTO `migrations` VALUES (8,'2015_11_23_082854_create_playlist_song_table',1);
INSERT INTO `migrations` VALUES (9,'2015_11_25_033351_create_settings_table',1);
INSERT INTO `migrations` VALUES (10,'2015_12_18_072523_add_preferences_to_users_table',1);
INSERT INTO `migrations` VALUES (11,'2015_12_22_092542_add_image_to_artists_table',1);
INSERT INTO `migrations` VALUES (12,'2016_03_20_134512_add_track_into_songs',1);
INSERT INTO `migrations` VALUES (13,'2016_04_15_121215_add_is_complilation_into_albums',1);
INSERT INTO `migrations` VALUES (14,'2016_04_15_125237_add_contributing_artist_id_into_songs',1);
INSERT INTO `migrations` VALUES (15,'2016_04_16_082627_create_various_artists',1);
INSERT INTO `migrations` VALUES (16,'2016_06_16_134516_cascade_delete_user',1);
INSERT INTO `migrations` VALUES (17,'2016_07_09_054503_fix_artist_autoindex_value',1);
INSERT INTO `migrations` VALUES (18,'2017_04_21_092159_copy_artist_to_contributing_artist',1);
INSERT INTO `migrations` VALUES (19,'2017_04_22_161504_drop_is_complication_from_albums',1);
INSERT INTO `migrations` VALUES (20,'2017_04_29_025836_rename_contributing_artist_id',1);
INSERT INTO `migrations` VALUES (21,'2017_11_27_184010_add_disc_into_songs',1);
INSERT INTO `migrations` VALUES (22,'2018_11_03_182520_add_rules_into_playlists',1);
INSERT INTO `migrations` VALUES (23,'2019_12_14_000001_create_personal_access_tokens_table',1);
INSERT INTO `migrations` VALUES (24,'2021_06_04_153259_convert_user_preferences_from_array_to_json',1);
INSERT INTO `migrations` VALUES (25,'2021_12_06_164648_increase_string_columns_length',1);
INSERT INTO `migrations` VALUES (26,'2022_06_11_091750_add_indexes',1);
INSERT INTO `migrations` VALUES (27,'2022_07_05_085742_remove_default_album_covers',1);
INSERT INTO `migrations` VALUES (28,'2022_07_07_203511_convert_settings_to_json',1);
INSERT INTO `migrations` VALUES (29,'2022_08_01_093952_use_uuids_for_song_ids',1);
INSERT INTO `migrations` VALUES (30,'2022_08_04_092531_drop_contributing_artist_id',1);
INSERT INTO `migrations` VALUES (31,'2022_08_10_075423_support_playlist_folders',1);
INSERT INTO `migrations` VALUES (32,'2022_09_21_084050_more_tags',1);
INSERT INTO `migrations` VALUES (33,'2022_10_18_064917_add_index_to_postgresql',1);
INSERT INTO `migrations` VALUES (34,'2022_11_08_144634_add_last_played_at_into_interactions_table',1);
INSERT INTO `migrations` VALUES (35,'2023_04_17_114909_convert_playlist_rule_ids_to_uuid',1);
INSERT INTO `migrations` VALUES (36,'2023_08_20_122210_support_user_invitation',1);
INSERT INTO `migrations` VALUES (37,'2023_12_28_223335_create_queue_states_table',1);
INSERT INTO `migrations` VALUES (38,'2024_01_03_104241_support_multi_tenant',1);
INSERT INTO `migrations` VALUES (39,'2024_01_05_102651_add_license_support',1);
INSERT INTO `migrations` VALUES (40,'2024_01_12_101606_add_own_songs_only_into_playlists_table',1);
INSERT INTO `migrations` VALUES (41,'2024_01_16_215642_use_uuids_for_playlists',1);
INSERT INTO `migrations` VALUES (42,'2024_01_16_223123_add_playlist_collaborations_table',1);
INSERT INTO `migrations` VALUES (43,'2024_01_16_223632_add_timestamps_and_user_id_into_playlist_song_table',1);
INSERT INTO `migrations` VALUES (44,'2024_01_17_104332_create_playlist_collaboration_tokens_table',1);
INSERT INTO `migrations` VALUES (45,'2024_01_27_171649_add_position_into_playlists_table',1);
INSERT INTO `migrations` VALUES (46,'2024_02_05_171703_add_storage_into_songs_table',1);
INSERT INTO `migrations` VALUES (47,'2024_02_24_085736_add_playlist_cover',1);
INSERT INTO `migrations` VALUES (48,'2024_03_19_204549_add_user_avatar',1);
INSERT INTO `migrations` VALUES (49,'2024_03_26_094029_add_playlist_folder_playlist_table',1);
INSERT INTO `migrations` VALUES (50,'2024_03_28_132619_add_user_sso_provider',1);
INSERT INTO `migrations` VALUES (51,'2024_03_31_094353_add_sso_id_into_users_table',1);
INSERT INTO `migrations` VALUES (52,'2024_04_18_093120_upgrade_sanctum_from2_to3',1);
INSERT INTO `migrations` VALUES (53,'2024_05_08_094243_create_podcast_related_tables',1);
INSERT INTO `migrations` VALUES (54,'2024_07_14_180751_convert_json_columns_to_text',1);
INSERT INTO `migrations` VALUES (55,'2025_05_13_114436_add_release_year_to_albums',1);
INSERT INTO `migrations` VALUES (56,'2025_05_15_172148_create_audits_table',1);
INSERT INTO `migrations` VALUES (57,'2025_05_17_131024_add_folders_table',1);
INSERT INTO `migrations` VALUES (58,'2025_05_18_181238_change_auditable_id_type',1);
INSERT INTO `migrations` VALUES (59,'2025_05_28_125915_add_hash_to_folders_table',1);
INSERT INTO `migrations` VALUES (60,'2025_06_03_121538_modify_playlist-user_relationship',1);
INSERT INTO `migrations` VALUES (61,'2025_06_04_180008_add_public_id_column_into_users_table',1);
INSERT INTO `migrations` VALUES (62,'2025_06_07_160704_add_transcodes_table',1);
INSERT INTO `migrations` VALUES (63,'2025_06_12_150202_user-scope_artists_and_albums',1);
INSERT INTO `migrations` VALUES (64,'2025_06_16_141017_create_organizations_table',1);
INSERT INTO `migrations` VALUES (65,'2025_06_17_125054_add_mime_type_to_songs_table',1);
INSERT INTO `migrations` VALUES (66,'2025_06_25_103531_add_genres_table',1);
INSERT INTO `migrations` VALUES (67,'2025_07_02_085134_create_jobs_table',1);
INSERT INTO `migrations` VALUES (68,'2025_07_02_092423_create_failed_jobs_table',1);
INSERT INTO `migrations` VALUES (69,'2025_07_04_090408_denormalize_artist_albums',1);
INSERT INTO `migrations` VALUES (70,'2025_07_11_100738_remove_own_songs_only_setting',1);
INSERT INTO `migrations` VALUES (71,'2025_07_18_105237_favorites',1);
INSERT INTO `migrations` VALUES (72,'2025_07_20_165224_migrate_foreign_keys_to_ulid',1);
INSERT INTO `migrations` VALUES (73,'2025_07_20_165324_backfill_ulid_foreign_keys',1);
INSERT INTO `migrations` VALUES (74,'2025_07_20_165510_promote_public_ids',1);
INSERT INTO `migrations` VALUES (75,'2025_08_08_085019_support_radio_stations',1);
INSERT INTO `migrations` VALUES (76,'2025_08_27_144419_add_hash_to_songs_table',1);
INSERT INTO `migrations` VALUES (77,'2025_09_04_055648_add_description_to_playlists_table',1);
INSERT INTO `migrations` VALUES (78,'2025_09_12_133454_add_embeds_table',1);
INSERT INTO `migrations` VALUES (79,'2025_09_21_062502_create_permission_tables',1);
INSERT INTO `migrations` VALUES (80,'2025_09_21_063859_create_default_roles_and_permissions',1);
INSERT INTO `migrations` VALUES (81,'2025_09_23_025435_migrate_admins',1);
INSERT INTO `migrations` VALUES (82,'2025_10_06_195925_add_file_size_to_songs_and_transcodes',1);
INSERT INTO `migrations` VALUES (83,'2025_10_17_125814_add_themes_table',1);
INSERT INTO `migrations` VALUES (84,'2026_01_11_000001_create_agent_conversations_table',1);
INSERT INTO `migrations` VALUES (85,'2026_03_09_061438_add_fulltext_index_to_songs_lyrics',1);
INSERT INTO `migrations` VALUES (86,'2026_03_18_171005_create_duplicate_uploads_table',1);
INSERT INTO `migrations` VALUES (87,'2026_03_18_213444_add_position_to_favorites_table',1);
INSERT INTO `migrations` VALUES (88,'2026_04_02_132251_add_missing_indexes_for_query_performance',1);
INSERT INTO `migrations` VALUES (89,'2026_05_08_212314_add_guest_role',1);
INSERT INTO `migrations` VALUES (90,'2026_05_26_213550_tune_fulltext_search_indexes',1);
INSERT INTO `migrations` VALUES (91,'2026_05_27_200733_revert_fulltext_search_indexes',1);
INSERT INTO `migrations` VALUES (92,'2026_05_27_202352_add_subsonic_api_key_to_users',1);
INSERT INTO `migrations` VALUES (93,'2026_05_28_164312_create_ratings_table',1);
INSERT INTO `migrations` VALUES (94,'2026_05_29_165950_add_homepage_url_to_radio_stations',1);
INSERT INTO `migrations` VALUES (95,'2026_05_30_173004_encrypt_subsonic_api_key',1);
INSERT INTO `migrations` VALUES (96,'2026_05_31_152658_add_changed_by_to_queue_states',1);
INSERT INTO `migrations` VALUES (97,'2026_06_07_184743_add_two_factor_columns_to_users_table',1);
INSERT INTO `migrations` VALUES (98,'2026_06_11_171617_make_users_password_nullable',1);
INSERT INTO `migrations` VALUES (99,'2026_07_01_192707_add_composite_index_to_interactions_table',1);
INSERT INTO `migrations` VALUES (100,'2026_07_11_114156_add_parent_id_to_playlist_folders_table',1);
INSERT INTO `migrations` VALUES (101,'2026_09_11_170000_add_mbid_to_songs_albums_and_artists_tables',1);
INSERT INTO `migrations` VALUES (102,'2026_09_15_090000_encrypt_integration_tokens_in_user_preferences',1);
INSERT INTO `migrations` VALUES (103,'2026_09_19_120000_give_organizations_an_owner',1);
INSERT INTO `migrations` VALUES (104,'2026_09_24_171015_make_organization_slug_optional',1);
INSERT INTO `migrations` VALUES (105,'2026_09_27_100000_scope_settings_to_organizations',1);
INSERT INTO `migrations` VALUES (106,'2026_09_27_100100_move_ai_settings_into_the_default_organization',1);
INSERT INTO `migrations` VALUES (107,'2026_09_27_120000_move_branding_into_the_default_organization',1);
INSERT INTO `migrations` VALUES (108,'2026_09_30_100000_create_encyclopedia_cache_table',1);
INSERT INTO `migrations` VALUES (109,'2026_10_02_065658_create_song_analyses_table',1);
INSERT INTO `migrations` VALUES (110,'2026_10_08_203918_create_passkeys_table',1);
INSERT INTO `migrations` VALUES (111,'2026_10_09_152143_create_plays_table',1);
INSERT INTO `migrations` VALUES (112,'2026_10_10_093327_add_album_and_artist_indexes_to_postgresql',1);
INSERT INTO `migrations` VALUES (113,'2026_10_10_142907_add_description_to_artists_and_albums',1);
INSERT INTO `migrations` VALUES (114,'2026_10_11_141829_index_foreign_keys_on_postgresql',1);
INSERT INTO `migrations` VALUES (115,'2026_10_12_174025_add_created_at_index_to_songs_table',1);
INSERT INTO `migrations` VALUES (116,'2026_10_12_174834_index_foreign_keys_missing_an_index',1);
INSERT INTO `migrations` VALUES (117,'2026_10_13_000000_add_path_hash_to_songs_table',1);
INSERT INTO `migrations` VALUES (118,'2026_10_14_185744_add_sort_and_duplicate_check_indexes',1);
INSERT INTO `migrations` VALUES (119,'2026_10_14_193128_add_public_owner_index_to_songs_table',1);
INSERT INTO `migrations` VALUES (120,'2026_10_14_214416_add_artist_album_index_to_songs_table',1);
INSERT INTO `migrations` VALUES (121,'2026_10_14_220907_add_small_cover_to_albums_table',1);
INSERT INTO `migrations` VALUES (122,'2026_10_14_221210_add_case_insensitive_text_indexes_to_songs_table',1);
INSERT INTO `migrations` VALUES (123,'2026_10_14_223913_add_playlist_position_index_to_playlist_song_table',1);
INSERT INTO `migrations` VALUES (124,'2026_10_14_225323_add_sort_and_id_indexes_to_songs_table',1);
INSERT INTO `migrations` VALUES (125,'2026_10_14_225757_add_deletion_requested_at_to_users_table',1);
INSERT INTO `migrations` VALUES (126,'2026_10_14_231331_create_scanned_files_table',1);
INSERT INTO `migrations` VALUES (127,'2026_10_19_184949_scope_episode_guids_to_their_podcast',1);
INSERT INTO `migrations` VALUES (128,'2026_10_20_162958_add_file_name_to_duplicate_uploads_table',1);
INSERT INTO `migrations` VALUES (129,'2026_10_25_120000_align_scanned_files_path_hash_charset_with_songs',1);
INSERT INTO `migrations` VALUES (130,'2026_10_27_131333_add_is_preview_to_transcodes_table',1);
INSERT INTO `migrations` VALUES (131,'2026_10_29_232429_make_embeddable_id_nullable_on_embeds_table',1);
INSERT INTO `migrations` VALUES (132,'2026_11_01_134750_add_track_label_to_songs_table',1);
INSERT INTO `migrations` VALUES (133,'2026_11_22_170000_create_hidden_songs_table',1);
INSERT INTO `migrations` VALUES (134,'2026_11_26_200441_add_title_sort_to_songs_table',1);
/*!40000 ALTER TABLE `migrations` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `model_has_permissions` (
  `permission_id` bigint(20) unsigned NOT NULL,
  `model_type` varchar(191) NOT NULL,
  `model_id` bigint(20) unsigned NOT NULL,
  PRIMARY KEY (`permission_id`,`model_id`,`model_type`),
  KEY `model_has_permissions_model_id_model_type_index` (`model_id`,`model_type`),
  CONSTRAINT `model_has_permissions_permission_id_foreign` FOREIGN KEY (`permission_id`) REFERENCES `permissions` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `model_has_permissions` DISABLE KEYS */;
/*!40000 ALTER TABLE `model_has_permissions` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `model_has_roles` (
  `role_id` bigint(20) unsigned NOT NULL,
  `model_type` varchar(191) NOT NULL,
  `model_id` int(10) unsigned NOT NULL,
  PRIMARY KEY (`role_id`,`model_id`,`model_type`),
  KEY `model_has_roles_model_id_model_type_index` (`model_id`,`model_type`),
  CONSTRAINT `model_has_roles_role_id_foreign` FOREIGN KEY (`role_id`) REFERENCES `roles` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `model_has_roles` DISABLE KEYS */;
/*!40000 ALTER TABLE `model_has_roles` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `organizations` (
  `id` varchar(26) NOT NULL,
  `owner_id` int(10) unsigned DEFAULT NULL,
  `name` varchar(191) NOT NULL,
  `slug` varchar(191) DEFAULT NULL,
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `organizations_slug_unique` (`slug`),
  KEY `organizations_owner_id_index` (`owner_id`),
  CONSTRAINT `organizations_owner_id_foreign` FOREIGN KEY (`owner_id`) REFERENCES `users` (`id`) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `organizations` DISABLE KEYS */;
INSERT INTO `organizations` VALUES ('01m9bp4y86ddy31tp70r3xz8sd',NULL,'Koel','koel','2026-12-08 20:40:01','2026-12-08 20:40:01');
/*!40000 ALTER TABLE `organizations` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `passkeys` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `user_id` int(10) unsigned NOT NULL,
  `name` varchar(191) NOT NULL,
  `credential_id` varchar(191) NOT NULL,
  `credential` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL CHECK (json_valid(`credential`)),
  `last_used_at` timestamp NULL DEFAULT NULL,
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `passkeys_credential_id_unique` (`credential_id`),
  KEY `passkeys_user_id_index` (`user_id`),
  CONSTRAINT `passkeys_user_id_foreign` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `passkeys` DISABLE KEYS */;
/*!40000 ALTER TABLE `passkeys` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `password_resets` (
  `email` varchar(191) NOT NULL,
  `token` varchar(191) NOT NULL,
  `created_at` timestamp NOT NULL,
  KEY `password_resets_email_index` (`email`),
  KEY `password_resets_token_index` (`token`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `password_resets` DISABLE KEYS */;
/*!40000 ALTER TABLE `password_resets` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `permissions` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `name` varchar(191) NOT NULL,
  `guard_name` varchar(191) NOT NULL,
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `permissions_name_guard_name_unique` (`name`,`guard_name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `permissions` DISABLE KEYS */;
INSERT INTO `permissions` VALUES (1,'manage settings','api','2026-12-08 20:40:01','2026-12-08 20:40:01');
INSERT INTO `permissions` VALUES (2,'manage users','api','2026-12-08 20:40:01','2026-12-08 20:40:01');
INSERT INTO `permissions` VALUES (3,'manage songs','api','2026-12-08 20:40:01','2026-12-08 20:40:01');
INSERT INTO `permissions` VALUES (4,'manage radio stations','api','2026-12-08 20:40:01','2026-12-08 20:40:01');
INSERT INTO `permissions` VALUES (5,'manage podcasts','api','2026-12-08 20:40:01','2026-12-08 20:40:01');
/*!40000 ALTER TABLE `permissions` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `personal_access_tokens` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `tokenable_type` varchar(191) NOT NULL,
  `tokenable_id` bigint(20) unsigned NOT NULL,
  `name` varchar(191) NOT NULL,
  `token` varchar(64) NOT NULL,
  `abilities` text DEFAULT NULL,
  `last_used_at` timestamp NULL DEFAULT NULL,
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  `expires_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `personal_access_tokens_token_unique` (`token`),
  KEY `personal_access_tokens_tokenable_type_tokenable_id_index` (`tokenable_type`,`tokenable_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `personal_access_tokens` DISABLE KEYS */;
/*!40000 ALTER TABLE `personal_access_tokens` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `playlist_collaboration_tokens` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `playlist_id` varchar(36) NOT NULL,
  `token` varchar(36) NOT NULL,
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `playlist_collaboration_tokens_token_unique` (`token`),
  KEY `playlist_collaboration_tokens_playlist_id_foreign` (`playlist_id`),
  CONSTRAINT `playlist_collaboration_tokens_playlist_id_foreign` FOREIGN KEY (`playlist_id`) REFERENCES `playlists` (`id`) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `playlist_collaboration_tokens` DISABLE KEYS */;
/*!40000 ALTER TABLE `playlist_collaboration_tokens` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `playlist_folders` (
  `id` varchar(36) NOT NULL,
  `name` varchar(191) NOT NULL,
  `user_id` int(10) unsigned NOT NULL,
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  `parent_id` varchar(36) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `playlist_folders_user_id_foreign` (`user_id`),
  KEY `playlist_folders_parent_id_index` (`parent_id`),
  CONSTRAINT `playlist_folders_parent_id_foreign` FOREIGN KEY (`parent_id`) REFERENCES `playlist_folders` (`id`) ON DELETE SET NULL ON UPDATE CASCADE,
  CONSTRAINT `playlist_folders_user_id_foreign` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `playlist_folders` DISABLE KEYS */;
/*!40000 ALTER TABLE `playlist_folders` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `playlist_playlist_folder` (
  `folder_id` varchar(36) NOT NULL,
  `playlist_id` varchar(36) NOT NULL,
  UNIQUE KEY `playlist_playlist_folder_folder_id_playlist_id_unique` (`folder_id`,`playlist_id`),
  KEY `playlist_playlist_folder_playlist_id_foreign` (`playlist_id`),
  CONSTRAINT `playlist_playlist_folder_folder_id_foreign` FOREIGN KEY (`folder_id`) REFERENCES `playlist_folders` (`id`) ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT `playlist_playlist_folder_playlist_id_foreign` FOREIGN KEY (`playlist_id`) REFERENCES `playlists` (`id`) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `playlist_playlist_folder` DISABLE KEYS */;
/*!40000 ALTER TABLE `playlist_playlist_folder` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `playlist_song` (
  `id` int(10) unsigned NOT NULL AUTO_INCREMENT,
  `playlist_id` varchar(36) NOT NULL,
  `song_id` varchar(36) NOT NULL,
  `user_id` int(10) unsigned NOT NULL,
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  `position` int(10) unsigned NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`),
  KEY `playlist_song_song_id_foreign` (`song_id`),
  KEY `playlist_song_user_id_index` (`user_id`),
  KEY `playlist_song_position_index` (`position`),
  KEY `playlist_song_playlist_id_song_id_index` (`playlist_id`,`song_id`),
  KEY `playlist_song_playlist_id_position_index` (`playlist_id`,`position`),
  CONSTRAINT `playlist_song_playlist_id_foreign` FOREIGN KEY (`playlist_id`) REFERENCES `playlists` (`id`) ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT `playlist_song_song_id_foreign` FOREIGN KEY (`song_id`) REFERENCES `songs` (`id`) ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT `playlist_song_user_id_foreign` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `playlist_song` DISABLE KEYS */;
/*!40000 ALTER TABLE `playlist_song` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `playlist_user` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `user_id` int(10) unsigned NOT NULL,
  `playlist_id` varchar(36) NOT NULL,
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  `role` varchar(191) NOT NULL DEFAULT 'collaborator',
  `position` int(11) NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`),
  KEY `playlist_collaborators_user_id_foreign` (`user_id`),
  KEY `playlist_collaborators_playlist_id_foreign` (`playlist_id`),
  CONSTRAINT `playlist_collaborators_playlist_id_foreign` FOREIGN KEY (`playlist_id`) REFERENCES `playlists` (`id`) ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT `playlist_collaborators_user_id_foreign` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `playlist_user` DISABLE KEYS */;
/*!40000 ALTER TABLE `playlist_user` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `playlists` (
  `id` varchar(36) NOT NULL,
  `name` varchar(4064) NOT NULL,
  `description` text NOT NULL DEFAULT '',
  `rules` text DEFAULT NULL,
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  `cover` varchar(191) DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `playlists` DISABLE KEYS */;
/*!40000 ALTER TABLE `playlists` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `plays` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `user_id` int(10) unsigned NOT NULL,
  `song_id` varchar(36) NOT NULL,
  `played_at` timestamp NOT NULL,
  PRIMARY KEY (`id`),
  KEY `plays_user_id_played_at_index` (`user_id`,`played_at`),
  KEY `plays_song_id_foreign` (`song_id`),
  CONSTRAINT `plays_song_id_foreign` FOREIGN KEY (`song_id`) REFERENCES `songs` (`id`) ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT `plays_user_id_foreign` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `plays` DISABLE KEYS */;
/*!40000 ALTER TABLE `plays` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `podcast_user` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `user_id` int(10) unsigned NOT NULL,
  `podcast_id` varchar(36) NOT NULL,
  `state` text DEFAULT NULL,
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `podcast_user_podcast_id_foreign` (`podcast_id`),
  KEY `podcast_user_user_id_podcast_id_index` (`user_id`,`podcast_id`),
  CONSTRAINT `podcast_user_podcast_id_foreign` FOREIGN KEY (`podcast_id`) REFERENCES `podcasts` (`id`) ON DELETE CASCADE,
  CONSTRAINT `podcast_user_user_id_foreign` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `podcast_user` DISABLE KEYS */;
/*!40000 ALTER TABLE `podcast_user` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `podcasts` (
  `id` varchar(36) NOT NULL,
  `url` varchar(191) NOT NULL COMMENT 'The URL to the podcast feed',
  `link` varchar(191) NOT NULL COMMENT 'The link to the podcast website',
  `title` text NOT NULL,
  `image` text NOT NULL,
  `author` varchar(191) DEFAULT NULL,
  `description` text NOT NULL,
  `categories` text NOT NULL,
  `explicit` tinyint(1) NOT NULL,
  `language` varchar(191) NOT NULL,
  `metadata` text NOT NULL,
  `added_by` int(10) unsigned DEFAULT NULL,
  `last_synced_at` timestamp NOT NULL,
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `podcasts_url_unique` (`url`),
  KEY `podcasts_added_by_foreign` (`added_by`),
  CONSTRAINT `podcasts_added_by_foreign` FOREIGN KEY (`added_by`) REFERENCES `users` (`id`) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `podcasts` DISABLE KEYS */;
/*!40000 ALTER TABLE `podcasts` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `queue_states` (
  `id` int(10) unsigned NOT NULL AUTO_INCREMENT,
  `user_id` int(10) unsigned NOT NULL,
  `song_ids` text NOT NULL,
  `current_song_id` varchar(36) DEFAULT NULL,
  `playback_position` int(10) unsigned NOT NULL DEFAULT 0,
  `changed_by` varchar(191) DEFAULT NULL,
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `queue_states_user_id_foreign` (`user_id`),
  KEY `queue_states_current_song_id_foreign` (`current_song_id`),
  CONSTRAINT `queue_states_current_song_id_foreign` FOREIGN KEY (`current_song_id`) REFERENCES `songs` (`id`) ON DELETE SET NULL ON UPDATE CASCADE,
  CONSTRAINT `queue_states_user_id_foreign` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `queue_states` DISABLE KEYS */;
/*!40000 ALTER TABLE `queue_states` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `radio_stations` (
  `id` varchar(26) NOT NULL,
  `user_id` int(10) unsigned NOT NULL,
  `name` varchar(191) NOT NULL,
  `url` varchar(191) NOT NULL,
  `homepage_url` varchar(191) DEFAULT NULL,
  `logo` varchar(191) DEFAULT NULL,
  `description` text DEFAULT NULL,
  `is_public` tinyint(1) NOT NULL DEFAULT 0,
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `radio_stations_user_id_foreign` (`user_id`),
  CONSTRAINT `radio_stations_user_id_foreign` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `radio_stations` DISABLE KEYS */;
/*!40000 ALTER TABLE `radio_stations` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `ratings` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `user_id` int(10) unsigned NOT NULL,
  `rateable_id` varchar(36) NOT NULL,
  `rateable_type` varchar(191) NOT NULL,
  `rating` tinyint(3) unsigned NOT NULL,
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `ratings_user_id_rateable_id_rateable_type_unique` (`user_id`,`rateable_id`,`rateable_type`),
  KEY `ratings_user_id_rateable_type_index` (`user_id`,`rateable_type`),
  CONSTRAINT `ratings_user_id_foreign` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `ratings` DISABLE KEYS */;
/*!40000 ALTER TABLE `ratings` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `role_has_permissions` (
  `permission_id` bigint(20) unsigned NOT NULL,
  `role_id` bigint(20) unsigned NOT NULL,
  PRIMARY KEY (`permission_id`,`role_id`),
  KEY `role_has_permissions_role_id_foreign` (`role_id`),
  CONSTRAINT `role_has_permissions_permission_id_foreign` FOREIGN KEY (`permission_id`) REFERENCES `permissions` (`id`) ON DELETE CASCADE,
  CONSTRAINT `role_has_permissions_role_id_foreign` FOREIGN KEY (`role_id`) REFERENCES `roles` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `role_has_permissions` DISABLE KEYS */;
INSERT INTO `role_has_permissions` VALUES (1,1);
INSERT INTO `role_has_permissions` VALUES (2,1);
INSERT INTO `role_has_permissions` VALUES (3,1);
INSERT INTO `role_has_permissions` VALUES (4,1);
INSERT INTO `role_has_permissions` VALUES (5,1);
INSERT INTO `role_has_permissions` VALUES (2,2);
INSERT INTO `role_has_permissions` VALUES (3,2);
INSERT INTO `role_has_permissions` VALUES (4,2);
INSERT INTO `role_has_permissions` VALUES (5,2);
/*!40000 ALTER TABLE `role_has_permissions` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `roles` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `name` varchar(191) NOT NULL,
  `guard_name` varchar(191) NOT NULL,
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `roles_name_guard_name_unique` (`name`,`guard_name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `roles` DISABLE KEYS */;
INSERT INTO `roles` VALUES (1,'admin','api','2026-12-08 20:40:01','2026-12-08 20:40:01');
INSERT INTO `roles` VALUES (2,'manager','api','2026-12-08 20:40:01','2026-12-08 20:40:01');
INSERT INTO `roles` VALUES (3,'user','api','2026-12-08 20:40:01','2026-12-08 20:40:01');
INSERT INTO `roles` VALUES (4,'guest','api','2026-12-08 20:40:01','2026-12-08 20:40:01');
/*!40000 ALTER TABLE `roles` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `scanned_files` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `scan_id` varchar(36) CHARACTER SET ascii COLLATE ascii_general_ci NOT NULL,
  `path` text NOT NULL,
  `path_hash` varchar(32) NOT NULL,
  `type` varchar(16) NOT NULL,
  `error` text DEFAULT NULL,
  `created_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `scanned_files_scan_id_path_hash_index` (`scan_id`,`path_hash`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `scanned_files` DISABLE KEYS */;
/*!40000 ALTER TABLE `scanned_files` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `settings` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `organization_id` varchar(26) DEFAULT NULL,
  `key` varchar(191) NOT NULL,
  `value` text NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `settings_organization_id_key_unique` (`organization_id`,`key`),
  CONSTRAINT `settings_organization_id_foreign` FOREIGN KEY (`organization_id`) REFERENCES `organizations` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `settings` DISABLE KEYS */;
/*!40000 ALTER TABLE `settings` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `song_analyses` (
  `song_id` varchar(191) NOT NULL,
  `loudness` double NOT NULL,
  `true_peak` double NOT NULL,
  `waveform` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL CHECK (json_valid(`waveform`)),
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`song_id`),
  CONSTRAINT `song_analyses_song_id_foreign` FOREIGN KEY (`song_id`) REFERENCES `songs` (`id`) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `song_analyses` DISABLE KEYS */;
/*!40000 ALTER TABLE `song_analyses` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `songs` (
  `id` varchar(36) NOT NULL,
  `album_id` varchar(26) DEFAULT NULL,
  `title` varchar(4064) NOT NULL,
  `title_sort` varchar(191) NOT NULL DEFAULT '',
  `length` double NOT NULL,
  `track` int(11) DEFAULT NULL,
  `track_label` varchar(8) DEFAULT NULL,
  `disc` int(11) NOT NULL DEFAULT 1,
  `lyrics` text NOT NULL,
  `path` text NOT NULL,
  `hash` varchar(191) DEFAULT NULL,
  `mtime` int(11) NOT NULL,
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  `artist_id` varchar(26) DEFAULT NULL,
  `year` year(4) DEFAULT NULL,
  `owner_id` int(10) unsigned DEFAULT NULL,
  `is_public` tinyint(1) NOT NULL DEFAULT 0,
  `storage` varchar(191) DEFAULT NULL,
  `podcast_id` varchar(36) DEFAULT NULL,
  `episode_guid` varchar(191) DEFAULT NULL,
  `episode_metadata` text DEFAULT NULL,
  `folder_id` varchar(36) DEFAULT NULL,
  `mime_type` varchar(191) DEFAULT NULL,
  `artist_name` varchar(191) DEFAULT NULL,
  `album_name` varchar(191) DEFAULT NULL,
  `file_size` bigint(20) unsigned DEFAULT NULL,
  `mbid` varchar(36) DEFAULT NULL,
  `path_hash` varchar(32) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `songs_podcast_id_episode_guid_unique` (`podcast_id`,`episode_guid`),
  KEY `songs_track_disc_index` (`track`,`disc`),
  KEY `songs_is_public_index` (`is_public`),
  KEY `songs_storage_index` (`storage`),
  KEY `songs_folder_id_index` (`folder_id`),
  KEY `songs_artist_name_index` (`artist_name`),
  KEY `songs_album_name_index` (`album_name`),
  KEY `songs_mbid_index` (`mbid`),
  KEY `songs_created_at_index` (`created_at`),
  KEY `songs_path_hash_index` (`path_hash`),
  KEY `songs_year_index` (`year`),
  KEY `songs_length_index` (`length`),
  KEY `songs_owner_id_hash_index` (`owner_id`,`hash`),
  KEY `songs_album_id_is_public_owner_id_index` (`album_id`,`is_public`,`owner_id`),
  KEY `songs_artist_id_album_id_index` (`artist_id`,`album_id`),
  KEY `songs_title_sort_index` (`title_sort`),
  FULLTEXT KEY `songs_lyrics_fulltext` (`lyrics`),
  FULLTEXT KEY `songs_title_fulltext` (`title`),
  CONSTRAINT `songs_album_id_foreign` FOREIGN KEY (`album_id`) REFERENCES `albums` (`id`) ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT `songs_artist_id_foreign` FOREIGN KEY (`artist_id`) REFERENCES `artists` (`id`) ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT `songs_folder_id_foreign` FOREIGN KEY (`folder_id`) REFERENCES `folders` (`id`) ON DELETE SET NULL,
  CONSTRAINT `songs_owner_id_foreign` FOREIGN KEY (`owner_id`) REFERENCES `users` (`id`) ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT `songs_podcast_id_foreign` FOREIGN KEY (`podcast_id`) REFERENCES `podcasts` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `songs` DISABLE KEYS */;
/*!40000 ALTER TABLE `songs` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `themes` (
  `id` varchar(26) NOT NULL,
  `user_id` int(10) unsigned NOT NULL,
  `name` varchar(191) NOT NULL,
  `thumbnail` varchar(191) DEFAULT NULL,
  `properties` text NOT NULL,
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `themes_user_id_index` (`user_id`),
  CONSTRAINT `themes_user_id_foreign` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `themes` DISABLE KEYS */;
/*!40000 ALTER TABLE `themes` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `transcodes` (
  `id` varchar(36) NOT NULL,
  `song_id` varchar(191) NOT NULL,
  `bit_rate` int(11) NOT NULL,
  `location` text NOT NULL,
  `hash` varchar(32) NOT NULL,
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  `file_size` bigint(20) unsigned DEFAULT NULL,
  `is_preview` tinyint(1) NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`),
  UNIQUE KEY `transcodes_song_id_bit_rate_is_preview_unique` (`song_id`,`bit_rate`,`is_preview`),
  KEY `transcodes_song_id_index` (`song_id`),
  CONSTRAINT `transcodes_song_id_foreign` FOREIGN KEY (`song_id`) REFERENCES `songs` (`id`) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `transcodes` DISABLE KEYS */;
/*!40000 ALTER TABLE `transcodes` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `users` (
  `id` int(10) unsigned NOT NULL AUTO_INCREMENT,
  `organization_id` varchar(26) NOT NULL,
  `public_id` varchar(36) DEFAULT NULL,
  `name` varchar(191) NOT NULL,
  `email` varchar(191) NOT NULL,
  `password` varchar(60) DEFAULT NULL,
  `preferences` text DEFAULT NULL,
  `remember_token` varchar(100) DEFAULT NULL,
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  `invitation_token` varchar(36) DEFAULT NULL,
  `invited_at` timestamp NULL DEFAULT NULL,
  `invitation_accepted_at` timestamp NULL DEFAULT NULL,
  `invited_by_id` int(10) unsigned DEFAULT NULL,
  `avatar` varchar(191) DEFAULT NULL,
  `sso_provider` varchar(191) DEFAULT NULL,
  `sso_id` varchar(191) DEFAULT NULL,
  `subsonic_api_key` text DEFAULT NULL,
  `subsonic_api_key_hash` varchar(64) DEFAULT NULL,
  `two_factor_secret` text DEFAULT NULL,
  `two_factor_recovery_codes` text DEFAULT NULL,
  `two_factor_confirmed_at` timestamp NULL DEFAULT NULL,
  `deletion_requested_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `users_email_unique` (`email`),
  UNIQUE KEY `users_sso_provider_sso_id_unique` (`sso_provider`,`sso_id`),
  UNIQUE KEY `users_public_id_unique` (`public_id`),
  UNIQUE KEY `users_subsonic_api_key_hash_unique` (`subsonic_api_key_hash`),
  KEY `users_invited_by_id_foreign` (`invited_by_id`),
  KEY `users_invitation_token_index` (`invitation_token`),
  KEY `users_sso_id_index` (`sso_id`),
  KEY `users_organization_id_index` (`organization_id`),
  CONSTRAINT `users_invited_by_id_foreign` FOREIGN KEY (`invited_by_id`) REFERENCES `users` (`id`) ON DELETE SET NULL,
  CONSTRAINT `users_organization_id_foreign` FOREIGN KEY (`organization_id`) REFERENCES `organizations` (`id`) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

SET @OLD_AUTOCOMMIT=@@AUTOCOMMIT, @@AUTOCOMMIT=0;
/*!40000 ALTER TABLE `users` DISABLE KEYS */;
/*!40000 ALTER TABLE `users` ENABLE KEYS */;
COMMIT;
SET AUTOCOMMIT=@OLD_AUTOCOMMIT;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*M!100616 SET NOTE_VERBOSITY=@OLD_NOTE_VERBOSITY */;

