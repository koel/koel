---
description: Reference of Koel's .env settings for the server, database, storage, scanning, search, streaming, integrations, SSO, mail, the queue and more.
---

# Environment Variables

Koel reads its settings from the `.env` file in its folder. `koel:init` creates it for you. Restart Koel, the queue
worker and the folder watcher after you change it.

The **Default** column says what Koel uses when a variable isn't set. A new `.env` sets some of them to other values,
which are noted.

Coming from Koel v10? `./koel koel:doctor` tells you which settings changed.

## Application

| Variable | Description | Default |
|---|---|---|
| `APP_NAME` | The name of your Koel, used in emails. | `Laravel` (a new `.env`: `Koel`) |
| `APP_ENV` | `production` or `local`. | `production` |
| `APP_DEBUG` | Show error details in the browser. Only has an effect with `APP_ENV=local`. | `false` |
| `APP_KEY` | The key Koel encrypts secrets with. `koel:init` creates it. Never change it on a running Koel. | _(empty)_ |
| `APP_URL` | The address people use to reach Koel, e.g. `https://music.example.com`. Links in emails, such as password resets and invitations, point here. | `http://localhost` (a new `.env`: `http://localhost:8000`) |

## Server

| Variable | Description | Default |
|---|---|---|
| `SERVER_HOST` | The address `koel serve` listens on. Use `0.0.0.0` to accept connections from other machines. | `127.0.0.1` |
| `SERVER_PORT` | The port `koel serve` listens on. | `8000` |
| `SERVER_BODY_TIMEOUT` | How many seconds an upload may stall before Koel ends it. | `60` |
| `TRUSTED_HOSTS` | A comma-separated list of hostnames allowed to access Koel. Requests for any other hostname are refused. Prefix a hostname with `*.` to allow any of its subdomains. Leave empty to allow any hostname. Example: `localhost,192.168.0.1,yourdomain.com,*.yourdomain.com` | _(empty)_ |
| `TRUSTED_PROXIES` | A comma-separated list of IP addresses or ranges of the reverse proxies in front of Koel. Koel trusts `X-Forwarded-*` headers only from these. Set it if your proxy is on a public IP, such as Cloudflare. | `PRIVATE_SUBNETS` |
| `FORCE_HTTPS` | Make Koel use HTTPS URLs. Set to `true` if it doesn't detect HTTPS by itself. | `false` |

## Database

Koel uses SQLite unless you choose another database, and needs none of these for it. `koel:init` asks for them when it
can't connect to a MySQL, MariaDB or PostgreSQL server.

| Variable | Description | Default |
|---|---|---|
| `DB_CONNECTION` | The database: `mysql`, `mariadb`, `pgsql` (PostgreSQL) or `sqlite-persistent` (SQLite). | `sqlite-persistent`, or `mysql` when another setting below has a value |
| `DB_HOST` | The database server's host. | `127.0.0.1` |
| `DB_PORT` | The database server's port. | `3306` (MySQL, MariaDB), `5432` (PostgreSQL) |
| `DB_DATABASE` | The database's name, or for SQLite, the path to the database file. | `database/koel.sqlite` (SQLite), `forge` (the others) |
| `DB_USERNAME` | The database user. | `forge` |
| `DB_PASSWORD` | The database user's password. | _(empty)_ |
| `DB_SOCKET` | A Unix socket to connect to MySQL or MariaDB through, instead of `DB_HOST` and `DB_PORT`. | _(empty)_ |
| `DATABASE_URL` | The whole connection as one URL, instead of the `DB_*` values above. For SQLite, e.g. `sqlite:/path/to/koel.sqlite`. | _(empty)_ |
| `MYSQL_ATTR_SSL_CA` | The absolute path to the root CA bundle, to connect to MySQL or MariaDB over SSL. | _(empty)_ |

## Storage

| Variable | Description | Default |
|---|---|---|
| `STORAGE_DRIVER` | Where your media files are kept: `local`, `sftp` <PlusBadge />, `s3` <PlusBadge />, `dropbox` <PlusBadge /> or `webdav` <PlusBadge />. See [Cloud Storage Support](plus/cloud-storage-support). | `local` |
| `MEDIA_PATH` | The absolute path to your media folder, with `STORAGE_DRIVER=local`. Can also be changed in the web interface. | _(empty)_ |
| `ARTIFACTS_PATH` | The absolute path where Koel keeps transcoded files, podcast episodes, temporary downloads and the like. If empty, Koel uses the system's temporary folder. | _(empty)_ |

Koel keeps its logs, search index and images in the `storage/` folder next to the `koel` binary.

### S3 / S3-Compatible

Needed with `STORAGE_DRIVER=s3`. Remember to set your bucket's CORS policy to allow access from Koel's domain.

| Variable | Description | Default |
|---|---|---|
| `AWS_ACCESS_KEY_ID` | Your AWS (or S3-compatible service) access key ID. | _(empty)_ |
| `AWS_SECRET_ACCESS_KEY` | Your AWS secret access key. | _(empty)_ |
| `AWS_REGION` | The region of your bucket. Set to `auto` for Cloudflare R2. | `AWS_DEFAULT_REGION`, or `us-east-1` |
| `AWS_ENDPOINT` | The endpoint URL for S3-compatible services. | _(empty)_ |
| `AWS_BUCKET` | The name of your bucket. | _(empty)_ |
| `PRESIGNED_UPLOAD_MAX_SIZE` | The largest file in MB that can be uploaded. Files go straight to the bucket. | `2048` |

### Dropbox

Needed with `STORAGE_DRIVER=dropbox`. Run `./koel koel:storage:dropbox` to set them.

| Variable | Description | Default |
|---|---|---|
| `DROPBOX_APP_KEY` | Your Dropbox app key. | _(empty)_ |
| `DROPBOX_APP_SECRET` | Your Dropbox app secret. | _(empty)_ |
| `DROPBOX_REFRESH_TOKEN` | Your Dropbox refresh token. | _(empty)_ |

### SFTP

Needed with `STORAGE_DRIVER=sftp`.

| Variable | Description | Default |
|---|---|---|
| `SFTP_HOST` | The SFTP server's hostname. | _(empty)_ |
| `SFTP_PORT` | The SFTP server's port. | `22` |
| `SFTP_ROOT` | The absolute path on the SFTP server to keep media files in. It must exist and be writable by the SFTP user. | _(empty)_ |
| `SFTP_USERNAME` | The SFTP username. | _(empty)_ |
| `SFTP_PASSWORD` | The SFTP password. | _(empty)_ |
| `SFTP_PRIVATE_KEY` | The private key, to log in with a key instead of a password. | _(empty)_ |
| `SFTP_PASSPHRASE` | The passphrase of the private key. | _(empty)_ |

### WebDAV

Needed with `STORAGE_DRIVER=webdav`.

| Variable | Description | Default |
|---|---|---|
| `WEBDAV_BASE_URL` | The WebDAV base URL. For Nextcloud, this looks like `https://your-nextcloud.example/remote.php/dav/files/<username>/`. | _(empty)_ |
| `WEBDAV_USERNAME` | The WebDAV username. For Nextcloud, use a dedicated [app password](https://docs.nextcloud.com/server/latest/user_manual/en/session_management.html#managing-devices) rather than the account password. | _(empty)_ |
| `WEBDAV_PASSWORD` | The WebDAV password (or Nextcloud app password). | _(empty)_ |
| `WEBDAV_PATH_PREFIX` | An optional folder beneath the base URL where Koel keeps its media, with no leading or trailing slash. For example: `Music`. | _(empty)_ |

### Images

| Variable | Description | Default |
|---|---|---|
| `IMAGE_STORAGE_DRIVER` | Where artwork (album covers, artist images and avatars) is kept. Use `s3` to keep it on S3 or an S3-compatible service such as Cloudflare R2, with the `AWS_*` settings above. | `local` |
| `IMAGE_STORAGE_DIR` | With `local`, artwork is kept in `storage/app/public/images`. Another value keeps it in that folder under `public/`. With `s3`, the key prefix inside the bucket. | `storage/images` |
| `IMAGE_STORAGE_BUCKET` | A separate, public bucket for artwork, so media can stay private. | _(`AWS_BUCKET`)_ |
| `IMAGE_STORAGE_URL` | The public URL artwork is served from. Needed when the driver isn't `local`. No trailing slash. | _(empty)_ |
| `CDN_URL` | A CDN URL mapped to Koel's home URL, used to serve media files. No trailing slash. | _(empty)_ |

## Media Scanning

| Variable | Description | Default |
|---|---|---|
| `SCAN_JOBS` | How many files a scan reads at once. Set to `1` to read one at a time. `koel:scan --jobs` overrides it for one run. | `4` |
| `IGNORE_DOT_FILES` | Skip dot files and folders when scanning. Greatly improves performance if your media folder has folders like `.git` or `.cache`. | `true` |
| `SYNC_LOG_LEVEL` | What scan logs (in `storage/logs/`) contain: `all` or `error`. | `error` |
| `SCAN_LOG_MAX_FILES` | How many scan logs to keep in `storage/logs/`. A scan with nothing to report writes none. `0` keeps them all. | `30` |
| `ANALYZE_AUDIO_ON_SCAN` <PlusBadge /> | Analyze each song's loudness and waveform as soon as it's scanned or uploaded. The analysis runs as a queue job if a queue is set up. Needs FFmpeg. See [Volume Normalization & Waveforms](plus/volume-normalization). | `false` |
| `AUDIO_ANALYSIS_QUEUE` <PlusBadge /> | The queue for the audio analysis jobs. Set it (e.g. to `analysis`) and run your workers with `./koel queue:work --queue=default,analysis`, so uploads are always handled before the analysis. | _(empty: the default queue)_ |

## Search

See [Instant Search](usage/search).

| Variable | Description | Default |
|---|---|---|
| `SCOUT_DRIVER` | The search engine: `tntsearch` (Koel's own search index), `database`, `algolia` or `meilisearch`. | `tntsearch` |
| `SEARCH_INDEX_PATH` | Where Koel keeps its own search index. | `storage/search` |
| `SEARCH_PREFIX` | A prefix for the names of the search indexes. Run `./koel koel:search:import` after changing it. | _(empty)_ |
| `ALGOLIA_APP_ID` | Your Algolia app ID, with `SCOUT_DRIVER=algolia`. | _(empty)_ |
| `ALGOLIA_SECRET` | Your Algolia admin API key. | _(empty)_ |
| `MEILISEARCH_HOST` | The address of your Meilisearch server, with `SCOUT_DRIVER=meilisearch`. | _(empty)_ |
| `MEILISEARCH_KEY` | Your Meilisearch key. | _(empty)_ |

## Streaming & Transcoding

| Variable | Description | Default |
|---|---|---|
| `TRANSCODE_FLAC` | Transcode FLAC to AAC on the fly. Set to `false` to stream FLAC as it is. | `true` (a new `.env`: `false`) |
| `TRANSCODE_ON_SCAN` | Transcode songs that need it as soon as they're scanned or uploaded, instead of on their first play. Songs uploaded to cloud or remote storage are transcoded while the upload is processed; others use a queue job if a queue is set up. | `false` |
| `PREVIEWS_ON_SCAN` | Create a 30-second, lower-quality preview of each song as soon as it's scanned or uploaded. Embeds in Preview mode <PlusBadge /> play it instead of the full song. To create previews for songs already in your library, run [`koel:create-song-previews`](cli-commands#koel-create-song-previews). | `false` |
| `TRANSCODE_BIT_RATE` | The bit rate (in kbps) of transcoded audio. Higher values mean better quality but slower streaming. | `128` |
| `TRANSCODE_AAC_FAST` | Use FFmpeg's faster AAC coder. Set to `false` to use its default one. Has no effect when FFmpeg has the `libfdk_aac` encoder, which Koel then uses instead. | `true` |
| `FFMPEG_PATH` | The full path to the `ffmpeg` binary. Found by itself if left empty. See [FFmpeg](usage/ffmpeg). | _(found by itself)_ |
| `TRANSCODE_TIMEOUT` | The longest time in seconds that transcoding one file may take. Increase it for very large files. `0` turns the limit off. | `300` |

## Features

| Variable | Description | Default |
|---|---|---|
| `ALLOW_DOWNLOAD` | Allow downloading songs. | `true` |
| `BACKUP_ON_DELETE` | Keep a backup of a song when deleting it from the file system. | `true` |
| `MEDIA_BROWSER_ENABLED` | Turn on the [media browser](plus/media-browser) <PlusBadge />. | `false` |
| `CLEAN_URLS_ENABLED` | Use plain URLs like `/albums` instead of `/#/albums`. Old `/#/` links still work. | `true` |
| `EMBED_ENABLED` | Allow embedding songs, albums, artists and playlists on other sites. Set to `false` to hide the "Embed…" menu entries and turn off both creating and showing embeds. | `true` |
| `PODCASTS_ENABLED` | Turn podcasts on. Set to `false` to hide podcasts and stop serving them, in Koel and to Subsonic clients. Subscriptions and episodes are left alone. | `true` |
| `RADIO_ENABLED` | Turn radio stations on. Set to `false` to hide radio and stop serving it, in Koel and to Subsonic clients. Stations are left alone. | `true` |
| `AI_ENABLED` | Turn the [AI assistant](plus/ai-assistant) on. Set to `false` to hide the assistant and its settings and stop serving them. Saved AI settings are left alone. | `true` |
| `LYRICS_SERVICES` | The lyrics sites to link to when editing a song's lyrics, as a comma-separated list. Available: `genius`, `azlyrics`, `musixmatch`, `lrclib`. Leave empty to show no links. | `genius,azlyrics,musixmatch,lrclib` |
| `BROADCAST_CONNECTION` | Leave empty for live updates and the [remote controller](usage/remote-controller). Set to `discard` to turn them off. | _(empty)_ |

## Service Integrations

Also see [Service Integrations](service-integrations) for how to set them up.

| Variable | Description | Default |
|---|---|---|
| `USE_MUSICBRAINZ` | Use MusicBrainz for metadata. | `true` |
| `MUSICBRAINZ_USER_AGENT` | The user agent for MusicBrainz requests. Made from your URL and Koel's version if empty. | _(made by Koel)_ |
| `LASTFM_API_KEY` | Your Last.fm API key. Needed for artist and album info and scrobbling. | _(empty)_ |
| `LASTFM_API_SECRET` | Your Last.fm API secret. | _(empty)_ |
| `LISTENBRAINZ_API_ENDPOINT` | The ListenBrainz API root. Change this only if you run your own ListenBrainz server. | `https://api.listenbrainz.org` |
| `SPOTIFY_CLIENT_ID` | Your Spotify app's client ID. Used for artist and album images. | _(empty)_ |
| `SPOTIFY_CLIENT_SECRET` | Your Spotify app's client secret. | _(empty)_ |
| `USE_ITUNES` | Offer a link to a song's page in the iTunes Store. | `true` |
| `YOUTUBE_API_KEY` | Your YouTube API key. See [YouTube integration](service-integrations#youtube). | _(empty)_ |
| `TICKETMASTER_API_KEY` | Your Ticketmaster API key. See [Ticketmaster](plus/ticketmaster). | _(empty)_ |
| `TICKETMASTER_DEFAULT_COUNTRY_CODE` | The country code for Ticketmaster when the user's country can't be found. See [ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2). | `US` |
| `IPINFO_TOKEN` | Your IPinfo token, used to find the user's country for Ticketmaster. | _(empty)_ |
| `GRAVATAR_URL` | The Gravatar address used for users without an avatar. | `https://www.gravatar.com/avatar` |
| `GRAVATAR_DEFAULT` | The kind of image Gravatar shows for users it doesn't know. | `robohash` |

## SSO (Single Sign-On) <PlusBadge />

See [Single Sign-On](plus/sso).

| Variable | Description | Default |
|---|---|---|
| `SSO_GOOGLE_CLIENT_ID` | Your Google OAuth client ID. | _(empty)_ |
| `SSO_GOOGLE_CLIENT_SECRET` | Your Google OAuth client secret. | _(empty)_ |
| `SSO_GOOGLE_HOSTED_DOMAIN` | The Google Workspace domain users must belong to. | _(empty)_ |
| `SSO_OIDC_ISSUER` | The issuer URL of an OpenID Connect provider (Authentik, Authelia, Keycloak, Zitadel, …). Koel reads `<issuer>/.well-known/openid-configuration` to find the rest. | _(empty)_ |
| `SSO_OIDC_CLIENT_ID` | The OAuth client ID registered with the provider. | _(empty)_ |
| `SSO_OIDC_CLIENT_SECRET` | The OAuth client secret. | _(empty)_ |
| `SSO_OIDC_BUTTON_LABEL` | The label of the OpenID Connect login button. | `OpenID Connect` |
| `SSO_DEFAULT_ROLE` | The role given to a user on their first SSO login: `user` or `guest`. Applies to OpenID Connect, Google and proxy authentication. | `user` |

## Proxy Authentication <PlusBadge />

See [Proxy Authentication](plus/proxy-auth).

| Variable | Description | Default |
|---|---|---|
| `PROXY_AUTH_ENABLED` | Turn proxy authentication on. | `false` |
| `PROXY_AUTH_USER_HEADER` | The header with the user's unique identifier. | `remote-user` |
| `PROXY_AUTH_PREFERRED_NAME_HEADER` | The header with the user's display name. | `remote-preferred-name` |
| `PROXY_AUTH_ALLOW_LIST` | A comma-separated list of allowed proxy IPs or CIDRs. If empty, no requests are allowed. | _(empty)_ |

## Passkeys

See [Passkeys](usage/passkeys).

| Variable | Description | Default |
|---|---|---|
| `PASSKEYS_DOMAIN` | The domain passkeys belong to. They work on this domain and all of its subdomains. Set it if you open Koel at several subdomains: with `yourdomain.com`, a passkey made at `music.yourdomain.com` also works at `koel.yourdomain.com`. It must be the host of `APP_URL` or a parent domain of it. Changing it makes existing passkeys stop working. | _(the host of `APP_URL`)_ |

## AI Assistant

An admin turns the AI assistant on and adds the provider's API key under **Settings → AI Assistant**. See
[AI Assistant](./plus/ai-assistant#setup). `AI_ENABLED=false` (see [Features](#features)) turns it off altogether.

## Mail

See [Configure a Mailer](guide/getting-started#configure-a-mailer).

| Variable | Description | Default |
|---|---|---|
| `MAIL_MAILER` | `smtp`, `sendmail`, `ses` or `log`. With `log`, Koel hides the features that need mail. | `smtp` |
| `MAIL_FROM_ADDRESS` | The address emails come from. | `hello@example.com` |
| `MAIL_FROM_NAME` | The name emails come from. | `APP_NAME` |
| `MAIL_HOST` | The SMTP server. | `smtp.mailgun.org` |
| `MAIL_PORT` | The SMTP server's port. | `587` |
| `MAIL_USERNAME` | The SMTP username. | _(empty)_ |
| `MAIL_PASSWORD` | The SMTP password. | _(empty)_ |
| `MAIL_ENCRYPTION` | `ssl` (or `smtps`) for a TLS connection from the start. Otherwise, Koel uses STARTTLS when the server offers it. Port 465 always uses TLS from the start. | _(empty)_ |
| `MAIL_EHLO_DOMAIN` | The domain Koel gives the SMTP server when it says hello. | _(empty)_ |
| `MAIL_SENDMAIL_PATH` | The `sendmail` program, with `MAIL_MAILER=sendmail`. | `/usr/sbin/sendmail` |

With `MAIL_MAILER=ses`, Koel uses `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY` and `AWS_DEFAULT_REGION`.

## Queue, Cache and Redis

| Variable | Description | Default |
|---|---|---|
| `QUEUE_CONNECTION` | `sync` does slow work while the request waits. `database`, `redis` and `sqs` need a running `./koel queue:work`. | `database` (a new `.env`: `sync`) |
| `CACHE_DRIVER` | `file` (kept in the database, shared by the server, the worker and the commands), `redis` or `array` (kept in memory). | `file` |
| `REDIS_HOST` | The Redis server's host. | `127.0.0.1` |
| `REDIS_PORT` | The Redis server's port. | `6379` |
| `REDIS_USERNAME` | The Redis username. | _(empty)_ |
| `REDIS_PASSWORD` | The Redis password. | _(empty)_ |
| `REDIS_URL` | The whole Redis connection as one URL, instead of the `REDIS_*` values above. | _(empty)_ |
| `SQS_PREFIX` | With `QUEUE_CONNECTION=sqs`, the queue URL up to the queue's name, e.g. `https://sqs.us-east-1.amazonaws.com/your-account-id`. SQS uses `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY` and `AWS_DEFAULT_REGION`. | _(empty)_ |
| `SQS_QUEUE` | The SQS queue's name. | `default` |
| `SQS_SUFFIX` | Added to the queue's name. | _(empty)_ |

## Logging and Errors

| Variable | Description | Default |
|---|---|---|
| `LOG_CHANNEL` | Where Koel logs: `daily` (one file a day in `storage/logs`, such as `laravel-2026-12-14.log`), `stderr` or `stdout`. Several can be given, separated by commas. | `daily` |
| `LOG_LEVEL` | The lowest level that's logged: `debug`, `info`, `warning` or `error`. | `info` |
| `LOG_DAILY_DAYS` | How many days of log files to keep. `0` keeps them all. | `14` |
| `SENTRY_LARAVEL_DSN` | Report unexpected errors to [Sentry](https://sentry.io). Leave empty to turn reporting off. Passwords, tokens, email addresses and the request's data are left out. Events are tagged with `APP_ENV`. | _(empty)_ |
