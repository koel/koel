---
description: Move a Koel v10 installation to Koel v11, which keeps your database, media and .env, and see what changes for you.
---

# Upgrading from v10

Koel v11 runs on the database, media and `.env` of your Koel v10. This page lists the steps and what changes for you.

## Moving Over

1. Update your Koel v10 to v10.0.0, and run `php artisan migrate` there. Koel v11 refuses an older database.
2. Let v10's queue worker finish its jobs, then stop it, PHP-FPM and any `inotifywait` script. Jobs that are still
   waiting are dropped.
3. Remove v10's line (`php artisan schedule:run`) from the crontab. Koel doesn't do that for you.
4. Back up the database, `.env` and `public/img/storage`, where old versions kept images. Koel v11 moves those
   images, so going back to v10 means restoring this backup.
5. Move v10's code, such as `app/`, `resources/` and `vendor/`, out of its folder. Keep `.env`, `storage/` and
   `public/`, and your music and SQLite database if they're in there.
6. [Download](./getting-started#installation) the `koel` binary and put it in that folder. Keep `APP_KEY` as it is:
   passwords for other services, licenses and two-factor secrets are encrypted with it.
7. Check your [`.env`](#env).
8. In that folder, as the user that will run Koel, run `./koel koel:init`. It updates the database and installs the
   new cron line.
9. Start the [services](./getting-started#running-koel-as-a-service), and run `./koel koel:doctor`.

Once Koel runs, the old code can go. `public/` can go too, unless you set `IMAGE_STORAGE_DIR` to your own folder, or
`koel:init` warned that some images in `public/img/storage` couldn't be moved.

Users stay logged in, and their API tokens, passkeys and two-factor logins keep working. Password reset links sent by
v10 stop working, so ask for a new one.

## Running It

There's one program, `koel`. It needs no PHP, Composer, Node.js or web server. FFmpeg is still needed for
transcoding.

- **Commands:** `php artisan <command>` becomes `./koel <command>`, such as `./koel koel:scan`.
- **Web server:** `./koel serve` replaces PHP-FPM. It listens on `127.0.0.1:8000`. `SERVER_HOST` and `SERVER_PORT`
  change that.
- **Queue worker:** `./koel queue:work`. Add `--queue=default,<name>` if `AUDIO_ANALYSIS_QUEUE` names a queue. Not
  needed with `QUEUE_CONNECTION=sync`.
- **Scheduler:** cron runs `./koel schedule:run` every minute. `koel:init` adds the line.
- **Folder watcher:** `./koel koel:watch` replaces the `inotifywait` script.

Run all of these as the same user, in Koel's folder. See [Running Koel as a Service](./getting-started#running-koel-as-a-service).

## Reverse Proxy

Your proxy now only has to pass everything on to Koel. Remove its `root`, its PHP and rewrite rules, and the X-Sendfile
or X-Accel-Redirect setup: Koel sends songs and images itself. See [Reverse Proxy](./getting-started#reverse-proxy)
for an nginx example.

Koel needs its own domain or subdomain. A folder, such as `example.com/koel`, isn't supported.

## Database

SQLite, MySQL, MariaDB and PostgreSQL work. Microsoft SQL Server doesn't.

These tables start over empty: `cache`, `cache_locks`, the encyclopedia cache, `jobs`, `failed_jobs` and
`job_batches`. SQLite always checks foreign keys, so `DB_FOREIGN_KEYS=false` has no effect.

SQLite doesn't wait for the disk after each change anymore, which makes scans much faster. To have it wait, set
`DATABASE_URL=sqlite:/path/to/koel.sqlite?_synchronous=FULL`.

Koel doesn't record changes in the `audits` table anymore. The rows in it stay.

## Live Updates and the Remote Controller

Koel sends live updates to browsers itself. Pusher and Reverb aren't used anymore, so their settings can go.
`BROADCAST_CONNECTION=discard` turns live updates and the remote controller off.

## Search

Koel can't read v10's TNTSearch index. With `SCOUT_DRIVER=tntsearch`, or none, it builds its own in `storage/search`
on the first start. `SEARCH_INDEX_PATH` puts it elsewhere, and `./koel koel:search:import` builds it again.
`database` works as before, but doesn't search lyrics. With `algolia` or `meilisearch`, run `./koel search:index` and
then `./koel koel:search:import` once after the move. Until then, searches give wrong results.

## Images

Covers and avatars stay in `storage/app/public/images`, with the same URLs. The `public/storage` link isn't needed
anymore. Images still in `public/img/storage` are moved by `koel:init`. With your own `IMAGE_STORAGE_DIR`, they stay
in that folder under `public/`.

## `.env`

Names and defaults stay the same, except for these:

| Variable | Change |
| --- | --- |
| `APP_DEBUG` | Only has an effect with `APP_ENV=local`, so visitors never see error details. They're in the log. |
| `CLEAN_URLS_ENABLED` | v10's `.env` sets it to `false`. Remove it, or set it to `true`, for `/albums` instead of `/#/albums`. Old links still work. |
| `QUEUE_CONNECTION` | `beanstalkd` isn't supported, and Koel doesn't start with it. Use `sync`, `database`, `redis` or `sqs`. |
| `CACHE_DRIVER` | `file` keeps the cache in the database, so the server, the worker and the commands share it. |
| `LOG_CHANNEL` | `stack`, `single` and other v10 channels stop Koel from starting. Remove it to log to `storage/logs`, one file a day. |
| `MAIL_MAILER` | `mailgun` and `postmark` stop Koel from starting. Use `smtp` with the SMTP server, username and password that Mailgun or Postmark gives you. `ses` ignores `SES_KEY` and `SES_SECRET`: set `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY` and `AWS_DEFAULT_REGION` instead. |
| `STREAMING_METHOD` | Has no effect anymore. With `x-sendfile` or `x-accel-redirect`, songs now stream the normal way. |
| `APP_MAX_SCAN_TIME`, `MEMORY_LIMIT`, `IMAGE_DRIVER` | Have no effect anymore. |
| `DB_CHARSET`, `DB_COLLATION`, `DB_QUEUE_RETRY_AFTER`, `REDIS_QUEUE_RETRY_AFTER`, `REDIS_PREFIX`, `REDIS_CLUSTER`, `REDIS_TIMEOUT` | Have no effect anymore. |
| `SCOUT_PREFIX` | Has no effect anymore. Use `SEARCH_PREFIX` instead, and run `./koel koel:search:import`. |
| `SCOUT_QUEUE`, `SCOUT_IDENTIFY`, `TNTSEARCH_*` | Have no effect anymore. |
| `MAIL_LOG_CHANNEL`, `LOG_SLACK_WEBHOOK_URL`, `AUDITING_ENABLED` | Have no effect anymore. |
| `LARAVEL_STORAGE_PATH` | Isn't supported. Koel uses `storage/` in the folder it runs in. |
| `PUSHER_*`, `REVERB_*` | Not used anymore. |
| `SFTP_PORT` | Takes effect now. v10 always used port 22, so check the value if you set one. |
| `SERVER_HOST`, `SERVER_PORT` | New. The address and port `koel serve` listens on. Default to `127.0.0.1` and `8000`. |
| `SEARCH_INDEX_PATH` | New. Where Koel keeps its own search index. Defaults to `storage/search`. |
| `SERVER_BODY_TIMEOUT` | New. How many seconds an upload may stall before Koel ends it. Defaults to 60. |
| `AI_ENABLED` | New. Set it to `false` to turn the AI assistant off and hide it and its settings. Defaults to `true`. |
| `PASSKEYS_DOMAIN` | New. The domain that passkeys belong to, for a Koel with several subdomains. Keep it empty to keep your passkeys: changing the domain makes existing ones unusable. |

See [Environment Variables](../environment-variables) for every setting.

## Cloud Storage

- **S3:** browser uploads that never finish stay under `pending/` in your bucket. Add a
  [lifecycle rule](../plus/cloud-storage-support) that deletes them after a day, if you don't have one yet.
- **S3 with Lambda**, which was deprecated: its songs still play, but nothing new can be added that way. Use the S3
  storage instead.

## What Behaves Differently

- Uploads are refused while the media folder is missing, or empty although the library has songs in it, as a drive that
  isn't mounted looks like that.
- Images wider or taller than 10,000 pixels are refused.
- The log viewer at `/log-viewer` is gone. The log is in `storage/logs`, in files like `laravel-2026-12-14.log`.
- Creating an embed needs a login, and an embed with options that can't be read is refused.
- Repeated wrong sign-ins of Subsonic clients are limited.
- A radio station's homepage must be a web address.
- Deleting a podcast also deletes its downloaded episodes.
- With `SENTRY_LARAVEL_DSN`, Sentry gets the errors without the request's address, headers and form data. The other
  `SENTRY_*` variables have no effect.
- The AI assistant can't search the web with Gemini. With OpenAI and Anthropic, it still can.
- The AI assistant adds a radio station or podcast only from an address you typed in the chat, and asks which playlist
  you mean before it renames or deletes one of several with a similar name.

For API clients:

- Invalid query parameters are mostly answered with 400 instead of 422.
- Some requests without permission, such as creating a user or uploading a song, get 403 even when their input is
  invalid too. v10 answered 422 then.

## What's New

Koel v11 also brings new features, such as [Listen Together](../plus/listen-together) <PlusBadge />,
[playlist radio](../usage/radio#playlist-radio), [search](../usage/search) that forgives typos and finds lyrics, a
[folder watcher](../usage/music-discovery#watch-the-media-directory), and [live updates](../usage/remote-controller)
with nothing to set up. See the [release notes](https://github.com/koel/koel/releases) for the full list.
