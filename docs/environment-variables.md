---
description: Reference of Koel's .env settings for the server, database, storage, scanning, search, streaming, integrations, SSO, mail, the queue, and more.
---

# Environment Variables

Koel reads its settings from `.env` in its folder, which `koel:init` creates. After changing it, restart Koel, the
[queue worker](cli-commands#queue-work), and the [folder watcher](cli-commands#koel-watch).

**Default** is the value used when a variable isn't set. Where a new `.env` sets another value, it's noted.

Coming from Koel v10? [`./koel koel:doctor`](cli-commands#koel-doctor) lists the changed settings.

## Application

| Variable    | Description                                                                               | Default                                                    |
|-------------|-------------------------------------------------------------------------------------------|------------------------------------------------------------|
| `APP_NAME`  | Name of this Koel, used in emails.                                                        | `Laravel` (a new `.env`: `Koel`)                           |
| `APP_ENV`   | `production` or `local`.                                                                  | `production`                                               |
| `APP_DEBUG` | Show error details in the browser. Only with `APP_ENV=local`.                             | `false`                                                    |
| `APP_KEY`   | Key to encrypt secrets with. `koel:init` creates it. Never change it on a running Koel.   | _(empty)_                                                  |
| `APP_URL`   | Address Koel is reached at, e.g. `https://music.example.com`. Links in emails point here. | `http://localhost` (a new `.env`: `http://localhost:8000`) |

## Server

| Variable              | Description                                                                                                                                                                                 | Default           |
|-----------------------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|-------------------|
| `SERVER_HOST`         | Address `koel serve` listens on. `0.0.0.0` accepts connections from other machines.                                                                                                         | `127.0.0.1`       |
| `SERVER_PORT`         | Port `koel serve` listens on.                                                                                                                                                               | `8000`            |
| `SERVER_BODY_TIMEOUT` | Seconds an upload may stall before it's ended.                                                                                                                                              | `60`              |
| `TRUSTED_HOSTS`       | Comma-separated hostnames allowed to reach Koel, e.g. `localhost,192.168.0.1,example.com,*.example.com`. `*.` allows all subdomains. Empty allows any hostname.                             | _(empty)_         |
| `TRUSTED_PROXIES`     | Comma-separated IP addresses or ranges of the reverse proxies in front of Koel. `X-Forwarded-*` headers are trusted only from these. Needed for a proxy on a public IP, such as Cloudflare. | `PRIVATE_SUBNETS` |
| `FORCE_HTTPS`         | Use HTTPS URLs even when HTTPS isn't detected.                                                                                                                                              | `false`           |

## Database

SQLite, the default, needs none of these. For another database, `koel:init` asks for them when it can't connect.

| Variable            | Description                                                                                           | Default                                                      |
|---------------------|-------------------------------------------------------------------------------------------------------|--------------------------------------------------------------|
| `DB_CONNECTION`     | Database type: `mysql`, `mariadb`, `pgsql` (PostgreSQL), or `sqlite-persistent` (SQLite).             | `sqlite-persistent`, or `mysql` when another of these is set |
| `DB_HOST`           | Host of the database server.                                                                          | `127.0.0.1`                                                  |
| `DB_PORT`           | Port of the database server.                                                                          | `3306` (MySQL, MariaDB), `5432` (PostgreSQL)                 |
| `DB_DATABASE`       | Database name, or for SQLite, path to the database file.                                              | `koel`, or `database/koel.sqlite` for SQLite                 |
| `DB_USERNAME`       | Database user.                                                                                        | `koel`                                                       |
| `DB_PASSWORD`       | Password of the database user.                                                                        | _(empty)_                                                    |
| `DB_SOCKET`         | Unix socket to reach MySQL or MariaDB through, instead of `DB_HOST` and `DB_PORT`.                    | _(empty)_                                                    |
| `DATABASE_URL`      | Whole connection as one URL, instead of the `DB_*` values. For SQLite: `sqlite:/path/to/koel.sqlite`. | _(empty)_                                                    |
| `MYSQL_ATTR_SSL_CA` | Absolute path to the root CA bundle, for SSL connections to MySQL or MariaDB.                         | _(empty)_                                                    |

## Storage

| Variable         | Description                                                                                                                                                                              | Default   |
|------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|-----------|
| `STORAGE_DRIVER` | Storage for media files: `local`, `sftp` <PlusBadge />, `s3` <PlusBadge />, `dropbox` <PlusBadge />, or `webdav` <PlusBadge />. See [Cloud Storage Support](plus/cloud-storage-support). | `local`   |
| `MEDIA_PATH`     | Absolute path to the media folder, with `STORAGE_DRIVER=local`. Also editable in the web interface.                                                                                      | _(empty)_ |
| `ARTIFACTS_PATH` | Absolute path for transcoded files, [podcast](usage/podcasts) episodes, temporary downloads, and the like. Empty uses the system's temporary folder.                                     | _(empty)_ |

Koel keeps its logs, search index, and images in `storage/`, next to the `koel` binary.

### S3 / S3-Compatible

Needed with `STORAGE_DRIVER=s3`. Set the bucket's CORS policy to allow Koel's domain.

| Variable                    | Description                                               | Default                              |
|-----------------------------|-----------------------------------------------------------|--------------------------------------|
| `AWS_ACCESS_KEY_ID`         | Access key ID for AWS or the S3-compatible service.       | _(empty)_                            |
| `AWS_SECRET_ACCESS_KEY`     | Secret access key.                                        | _(empty)_                            |
| `AWS_REGION`                | Region of the bucket. `auto` for Cloudflare R2.           | `AWS_DEFAULT_REGION`, or `us-east-1` |
| `AWS_ENDPOINT`              | Endpoint URL of an S3-compatible service.                 | _(empty)_                            |
| `AWS_BUCKET`                | Name of the bucket.                                       | _(empty)_                            |
| `PRESIGNED_UPLOAD_MAX_SIZE` | Largest upload, in MB. Uploads go straight to the bucket. | `2048`                               |

### Dropbox

Needed with `STORAGE_DRIVER=dropbox`. `./koel koel:storage:dropbox` sets them.

| Variable                | Description            | Default   |
|-------------------------|------------------------|-----------|
| `DROPBOX_APP_KEY`       | Dropbox app key.       | _(empty)_ |
| `DROPBOX_APP_SECRET`    | Dropbox app secret.    | _(empty)_ |
| `DROPBOX_REFRESH_TOKEN` | Dropbox refresh token. | _(empty)_ |

### SFTP

Needed with `STORAGE_DRIVER=sftp`.

| Variable           | Description                                                                               | Default   |
|--------------------|-------------------------------------------------------------------------------------------|-----------|
| `SFTP_HOST`        | Hostname of the SFTP server.                                                              | _(empty)_ |
| `SFTP_PORT`        | Port of the SFTP server.                                                                  | `22`      |
| `SFTP_ROOT`        | Absolute path on the server for media files. Must exist and be writable by the SFTP user. | _(empty)_ |
| `SFTP_USERNAME`    | SFTP username.                                                                            | _(empty)_ |
| `SFTP_PASSWORD`    | SFTP password.                                                                            | _(empty)_ |
| `SFTP_PRIVATE_KEY` | Private key, to log in with instead of a password.                                        | _(empty)_ |
| `SFTP_PASSPHRASE`  | Passphrase of the private key.                                                            | _(empty)_ |

### WebDAV

Needed with `STORAGE_DRIVER=webdav`.

| Variable             | Description                                                                                                                                                                             | Default   |
|----------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|-----------|
| `WEBDAV_BASE_URL`    | WebDAV base URL. For Nextcloud: `https://your-nextcloud.example/remote.php/dav/files/<username>/`.                                                                                      | _(empty)_ |
| `WEBDAV_USERNAME`    | WebDAV username.                                                                                                                                                                        | _(empty)_ |
| `WEBDAV_PASSWORD`    | WebDAV password. For Nextcloud, a dedicated [app password](https://docs.nextcloud.com/server/latest/user_manual/en/session_management.html#managing-devices), not the account password. | _(empty)_ |
| `WEBDAV_PATH_PREFIX` | Folder under the base URL for media, with no leading or trailing slash, e.g. `Music`.                                                                                                   | _(empty)_ |

### Images

| Variable               | Description                                                                                                                                                                   | Default          |
|------------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|------------------|
| `IMAGE_STORAGE_DRIVER` | Storage for artwork (album covers, artist images, and avatars): `local`, or `s3` for S3 or an S3-compatible service such as Cloudflare R2, with the `AWS_*` settings above.   | `local`          |
| `IMAGE_STORAGE_DIR`    | Artwork folder. With `local`, artwork is kept in `storage/app/public/images`; another value keeps it in that folder under `public/`. With `s3`, the key prefix in the bucket. | `storage/images` |
| `IMAGE_STORAGE_BUCKET` | Separate, public bucket for artwork.                                                                                                                                          | _(`AWS_BUCKET`)_ |
| `IMAGE_STORAGE_URL`    | Public URL artwork is served from, with no trailing slash. Needed when the driver isn't `local`.                                                                              | _(empty)_        |
| `CDN_URL`              | CDN URL mapped to Koel's home URL, to serve media files from. No trailing slash.                                                                                              | _(empty)_        |

## Media Scanning

| Variable                              | Description                                                                                                                                                                                                                              | Default                      |
|---------------------------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|------------------------------|
| `SCAN_JOBS`                           | Files a scan reads at once. [`koel:scan --jobs`](cli-commands#koel-scan) overrides it for one run.                                                                                                                                       | `4`                          |
| `IGNORE_DOT_FILES`                    | Skip dot files and folders, such as `.git` or `.cache`, when scanning.                                                                                                                                                                   | `true`                       |
| `SYNC_LOG_LEVEL`                      | What scan logs in `storage/logs/` contain: `all` or `error`.                                                                                                                                                                             | `error`                      |
| `SCAN_LOG_MAX_FILES`                  | Scan logs to keep in `storage/logs/`. `0` keeps all. A scan with nothing to report writes none.                                                                                                                                          | `30`                         |
| `ANALYZE_AUDIO_ON_SCAN` <PlusBadge /> | Analyze each song's loudness and waveform once it's scanned or uploaded, as a queue job if a [queue](#queue-cache-and-redis) is set up. Needs [FFmpeg](usage/ffmpeg). See [Volume Normalization & Waveforms](plus/volume-normalization). | `false`                      |
| `AUDIO_ANALYSIS_QUEUE` <PlusBadge />  | Queue for audio analysis jobs. Set it (e.g. to `analysis`) and run `./koel queue:work --queue=default,analysis` to handle uploads first.                                                                                                 | _(empty: the default queue)_ |

## Search

See [Instant Search](usage/search).

| Variable            | Description                                                                                                          | Default          |
|---------------------|----------------------------------------------------------------------------------------------------------------------|------------------|
| `SCOUT_DRIVER`      | Search engine: `tntsearch` (Koel's own index), `database`, `algolia`, or `meilisearch`.                              | `tntsearch`      |
| `SEARCH_INDEX_PATH` | Folder for Koel's own search index.                                                                                  | `storage/search` |
| `SEARCH_PREFIX`     | Prefix for search index names. Run [`./koel koel:search:import`](cli-commands#koel-search-import) after changing it. | _(empty)_        |
| `ALGOLIA_APP_ID`    | Algolia app ID, with `SCOUT_DRIVER=algolia`.                                                                         | _(empty)_        |
| `ALGOLIA_SECRET`    | Algolia admin API key.                                                                                               | _(empty)_        |
| `MEILISEARCH_HOST`  | Address of the Meilisearch server, with `SCOUT_DRIVER=meilisearch`.                                                  | _(empty)_        |
| `MEILISEARCH_KEY`   | Meilisearch key.                                                                                                     | _(empty)_        |

## Streaming & Transcoding

| Variable             | Description                                                                                                                                                                                                                                                                                  | Default                        |
|----------------------|----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|--------------------------------|
| `TRANSCODE_FLAC`     | [Transcode FLAC](usage/streaming#flac-transcoding) to AAC on the fly.                                                                                                                                                                                                                        | `true` (a new `.env`: `false`) |
| `TRANSCODE_ON_SCAN`  | Transcode songs that need it once they're scanned or uploaded, instead of on first play. Uploads to cloud or remote storage are transcoded while processed; others use a queue job if a [queue](#queue-cache-and-redis) is set up.                                                           | `false`                        |
| `PREVIEWS_ON_SCAN`   | Create a 30-second, lower-quality preview of each song once it's scanned or uploaded. [Embeds](usage/embedding) in Preview mode <PlusBadge /> play it instead of the full song. For songs already in the library, run [`koel:create-song-previews`](cli-commands#koel-create-song-previews). | `false`                        |
| `TRANSCODE_BIT_RATE` | Bit rate of transcoded audio, in kbps.                                                                                                                                                                                                                                                       | `128`                          |
| `TRANSCODE_AAC_FAST` | Use FFmpeg's faster AAC coder instead of its default. Ignored when FFmpeg has `libfdk_aac`, which Koel then uses.                                                                                                                                                                            | `true`                         |
| `FFMPEG_PATH`        | Full path to the `ffmpeg` binary. See [FFmpeg](usage/ffmpeg).                                                                                                                                                                                                                                | _(found automatically)_        |
| `TRANSCODE_TIMEOUT`  | Longest time in seconds to transcode one file. `0` turns the limit off.                                                                                                                                                                                                                      | `300`                          |

## Features

| Variable                | Description                                                                                                                                                              | Default                             |
|-------------------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------|-------------------------------------|
| `ALLOW_DOWNLOAD`        | Allow downloading songs.                                                                                                                                                 | `true`                              |
| `BACKUP_ON_DELETE`      | Back up a song when deleting it from the file system.                                                                                                                    | `true`                              |
| `MEDIA_BROWSER_ENABLED` | Turn on the [media browser](plus/media-browser) <PlusBadge />.                                                                                                           | `false`                             |
| `CLEAN_URLS_ENABLED`    | Use plain URLs like `/albums` instead of `/#/albums`. Old `/#/` links still work.                                                                                        | `true`                              |
| `EMBED_ENABLED`         | Allow [embedding](usage/embedding) songs, albums, artists, and playlists on other sites. `false` also hides the "Embed…" menu entries and stops showing existing embeds. | `true`                              |
| `PODCASTS_ENABLED`      | Turn on [podcasts](usage/podcasts), in Koel and for [Subsonic clients](usage/subsonic). Turning them off keeps subscriptions and episodes.                               | `true`                              |
| `RADIO_ENABLED`         | Turn on [radio stations](usage/radio), in Koel and for Subsonic clients. Turning them off keeps the stations.                                                            | `true`                              |
| `AI_ENABLED`            | Turn on the [AI assistant](plus/ai-assistant) and its settings. Turning it off keeps saved AI settings.                                                                  | `true`                              |
| `LYRICS_SERVICES`       | Comma-separated lyrics sites to link to when editing a song's lyrics. Available: `genius`, `azlyrics`, `musixmatch`, and `lrclib`. Empty shows no links.                 | `genius,azlyrics,musixmatch,lrclib` |
| `BROADCAST_CONNECTION`  | Empty for live updates and the [remote controller](usage/remote-controller). `discard` turns them off.                                                                   | _(empty)_                           |

## Service Integrations

See [Service Integrations](service-integrations) to set them up.

| Variable                            | Description                                                                                                                              | Default                                    |
|-------------------------------------|------------------------------------------------------------------------------------------------------------------------------------------|--------------------------------------------|
| `USE_MUSICBRAINZ`                   | Use MusicBrainz for metadata.                                                                                                            | `true`                                     |
| `MUSICBRAINZ_USER_AGENT`            | User agent for MusicBrainz requests.                                                                                                     | _(made from `APP_URL` and Koel's version)_ |
| `LASTFM_API_KEY`                    | Last.fm API key, for artist and album info and scrobbling.                                                                               | _(empty)_                                  |
| `LASTFM_API_SECRET`                 | Last.fm API secret.                                                                                                                      | _(empty)_                                  |
| `LISTENBRAINZ_API_ENDPOINT`         | ListenBrainz API root. Change it only for a self-hosted ListenBrainz server.                                                             | `https://api.listenbrainz.org`             |
| `SPOTIFY_CLIENT_ID`                 | Spotify app client ID, for artist and album images.                                                                                      | _(empty)_                                  |
| `SPOTIFY_CLIENT_SECRET`             | Spotify app client secret.                                                                                                               | _(empty)_                                  |
| `USE_ITUNES`                        | Link to a song's page in the iTunes Store.                                                                                               | `true`                                     |
| `YOUTUBE_API_KEY`                   | YouTube API key. See [YouTube](service-integrations#youtube).                                                                            | _(empty)_                                  |
| `TICKETMASTER_API_KEY`              | Ticketmaster API key. See [Ticketmaster](plus/ticketmaster).                                                                             | _(empty)_                                  |
| `TICKETMASTER_DEFAULT_COUNTRY_CODE` | [ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2) country code for Ticketmaster when the user's country is unknown. | `US`                                       |
| `IPINFO_TOKEN`                      | IPinfo token, to find the user's country for Ticketmaster.                                                                               | _(empty)_                                  |
| `GRAVATAR_URL`                      | Gravatar address for users without an avatar.                                                                                            | `https://www.gravatar.com/avatar`          |
| `GRAVATAR_DEFAULT`                  | Kind of image Gravatar shows for users it doesn't know.                                                                                  | `robohash`                                 |

## SSO (Single Sign-On) <PlusBadge />

See [Single Sign-On](plus/sso).

| Variable                   | Description                                                                                                                                                 | Default          |
|----------------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------|------------------|
| `SSO_GOOGLE_CLIENT_ID`     | Google OAuth client ID.                                                                                                                                     | _(empty)_        |
| `SSO_GOOGLE_CLIENT_SECRET` | Google OAuth client secret.                                                                                                                                 | _(empty)_        |
| `SSO_GOOGLE_HOSTED_DOMAIN` | Google Workspace domain users must belong to.                                                                                                               | _(empty)_        |
| `SSO_OIDC_ISSUER`          | Issuer URL of an OpenID Connect provider (Authentik, Authelia, Keycloak, Zitadel, …). Koel reads the rest from `<issuer>/.well-known/openid-configuration`. | _(empty)_        |
| `SSO_OIDC_CLIENT_ID`       | OAuth client ID registered with the provider.                                                                                                               | _(empty)_        |
| `SSO_OIDC_CLIENT_SECRET`   | OAuth client secret.                                                                                                                                        | _(empty)_        |
| `SSO_OIDC_BUTTON_LABEL`    | Label of the OpenID Connect login button.                                                                                                                   | `OpenID Connect` |
| `SSO_DEFAULT_ROLE`         | Role given on a user's first SSO login: `user` or `guest`. Applies to OpenID Connect, Google, and [proxy authentication](#proxy-authentication).            | `user`           |

## Proxy Authentication <PlusBadge />

See [Proxy Authentication](plus/proxy-auth).

| Variable                           | Description                                                     | Default                 |
|------------------------------------|-----------------------------------------------------------------|-------------------------|
| `PROXY_AUTH_ENABLED`               | Turn on proxy authentication.                                   | `false`                 |
| `PROXY_AUTH_USER_HEADER`           | Header with the user's unique identifier.                       | `remote-user`           |
| `PROXY_AUTH_PREFERRED_NAME_HEADER` | Header with the user's display name.                            | `remote-preferred-name` |
| `PROXY_AUTH_ALLOW_LIST`            | Comma-separated proxy IPs or CIDRs to allow. Empty allows none. | _(empty)_               |

## Passkeys

See [Passkeys](usage/passkeys).

| Variable          | Description                                                                                                                                                                                                                                                  | Default                   |
|-------------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|---------------------------|
| `PASSKEYS_DOMAIN` | Domain passkeys belong to. They work on it and all its subdomains: with `example.com`, a passkey made at `music.example.com` also works at `koel.example.com`. Must be the host of `APP_URL` or a parent domain of it. Changing it breaks existing passkeys. | _(the host of `APP_URL`)_ |

## AI Assistant

Admins turn on the [AI assistant](./plus/ai-assistant#setup) and add the provider's API key under
**Settings → AI Assistant**. [`AI_ENABLED=false`](#features) turns it off entirely.

## Mail

See [Configure a Mailer](guide/getting-started#configure-a-mailer).

| Variable             | Description                                                                                                                                | Default              |
|----------------------|--------------------------------------------------------------------------------------------------------------------------------------------|----------------------|
| `MAIL_MAILER`        | Mailer: `smtp`, `sendmail`, `ses`, or `log`. With `log`, features that need mail are hidden.                                               | `smtp`               |
| `MAIL_FROM_ADDRESS`  | Address emails come from.                                                                                                                  | `hello@example.com`  |
| `MAIL_FROM_NAME`     | Name emails come from.                                                                                                                     | `APP_NAME`           |
| `MAIL_HOST`          | SMTP server.                                                                                                                               | `smtp.mailgun.org`   |
| `MAIL_PORT`          | Port of the SMTP server.                                                                                                                   | `587`                |
| `MAIL_USERNAME`      | SMTP username.                                                                                                                             | _(empty)_            |
| `MAIL_PASSWORD`      | SMTP password.                                                                                                                             | _(empty)_            |
| `MAIL_ENCRYPTION`    | `ssl` (or `smtps`) for TLS from the start. Otherwise, STARTTLS is used when the server offers it. Port 465 always uses TLS from the start. | _(empty)_            |
| `MAIL_EHLO_DOMAIN`   | Domain Koel gives the SMTP server when it says hello.                                                                                      | _(empty)_            |
| `MAIL_SENDMAIL_PATH` | Path to the `sendmail` program, with `MAIL_MAILER=sendmail`.                                                                               | `/usr/sbin/sendmail` |

With `MAIL_MAILER=ses`, Koel uses `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, and `AWS_DEFAULT_REGION`.

## Queue, Cache, and Redis

| Variable           | Description                                                                                                                                                                                                 | Default                           |
|--------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|-----------------------------------|
| `QUEUE_CONNECTION` | `sync` runs slow work while the request waits. `database`, `redis`, and `sqs` need a running [`./koel queue:work`](cli-commands#queue-work).                                                                | `database` (a new `.env`: `sync`) |
| `CACHE_DRIVER`     | `file` (in the database, shared by the server, the worker, and the commands), `redis`, or `array` (in memory).                                                                                              | `file`                            |
| `REDIS_HOST`       | Host of the Redis server.                                                                                                                                                                                   | `127.0.0.1`                       |
| `REDIS_PORT`       | Port of the Redis server.                                                                                                                                                                                   | `6379`                            |
| `REDIS_USERNAME`   | Redis username.                                                                                                                                                                                             | _(empty)_                         |
| `REDIS_PASSWORD`   | Redis password.                                                                                                                                                                                             | _(empty)_                         |
| `REDIS_URL`        | Whole Redis connection as one URL, instead of the `REDIS_*` values.                                                                                                                                         | _(empty)_                         |
| `SQS_PREFIX`       | Queue URL up to the queue's name, with `QUEUE_CONNECTION=sqs`, e.g. `https://sqs.us-east-1.amazonaws.com/your-account-id`. SQS uses `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, and `AWS_DEFAULT_REGION`. | _(empty)_                         |
| `SQS_QUEUE`        | Name of the SQS queue.                                                                                                                                                                                      | `default`                         |
| `SQS_SUFFIX`       | Suffix added to the queue's name.                                                                                                                                                                           | _(empty)_                         |

## Logging and Errors

| Variable             | Description                                                                                                                                                                                     | Default   |
|----------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|-----------|
| `LOG_CHANNEL`        | Comma-separated log destinations: `daily` (one file a day in `storage/logs`, such as `laravel-2026-12-14.log`), `stderr`, or `stdout`.                                                          | `daily`   |
| `LOG_LEVEL`          | Lowest level logged: `debug`, `info`, `warning`, or `error`.                                                                                                                                    | `info`    |
| `LOG_DAILY_DAYS`     | Days of log files to keep. `0` keeps all.                                                                                                                                                       | `14`      |
| `SENTRY_LARAVEL_DSN` | [Sentry](https://sentry.io) DSN to report unexpected errors to. Empty turns reporting off. Passwords, tokens, email addresses, and request data are left out. Events are tagged with `APP_ENV`. | _(empty)_ |
