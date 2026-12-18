# Moving from PHP Koel

Koel in Go runs on PHP Koel's database, media and `.env`. This page lists what changes for you.

## Moving over

1. Update PHP Koel to v10.0.0 and run `php artisan migrate` there. Koel refuses an older database.
2. Back up the database and `.env`. Going back to PHP Koel means restoring this backup.
3. Let the PHP queue worker finish its jobs, then stop it, PHP-FPM and any `inotifywait` script. Jobs that still wait
   are dropped.
4. Remove PHP Koel's line (`php artisan schedule:run`) from the crontab. Koel doesn't do that for you.
5. Move PHP Koel's code, such as `app/`, `resources/` and `vendor/`, out of its folder. `.env`, `storage/` and `public/`
   stay, and so do your music and the SQLite database if you keep them there.
6. Put the `koel` binary in that folder. Keep `APP_KEY` as it is: passwords for other
   services, licenses and two-factor secrets are encrypted with it.
7. Check [`.env`](#env).
8. In that folder, as the user that will run Koel, run `./koel koel:init`. It updates the database and installs the
   new cron line.
9. Start the [services](#running-it), and run `./koel koel:doctor`.

Once Koel runs, PHP Koel's code can go, and `public/` too, unless you set `IMAGE_STORAGE_DIR` to your own folder.

Users stay logged in, and their API tokens, passkeys and two-factor logins keep working. Password reset links that PHP
Koel sent stop working, so ask for a new one.

## Running it

There is one program, `koel`. It needs no PHP, Composer, Node or web server. FFmpeg is still needed for transcoding.
Playlist radio needs an FFmpeg with the `libmp3lame` encoder, which most builds include.

- **Commands:** `php artisan <command>` becomes `koel <command>`, such as `koel koel:scan`.
- **Web server:** `koel serve` replaces PHP-FPM. It listens on `127.0.0.1:8000`. `SERVER_HOST` and `SERVER_PORT` change
  that.
- **Queue worker:** `koel queue:work`. Add `--queue=default,<name>` if `AUDIO_ANALYSIS_QUEUE` names a queue. Long jobs,
  such as transcoding, are cut off when the worker stops, so give it a long stop timeout. Not needed with
  `QUEUE_CONNECTION=sync`.
- **Scheduler:** cron runs `koel schedule:run` every minute. `koel koel:scheduler:install` adds the line.

  ```
  * * * * * cd /path/to/koel && ./koel schedule:run >> /dev/null 2>&1
  ```

- **Folder watcher:** `koel koel:watch` replaces the `inotifywait` script. On Linux, a large library may need a higher
  `fs.inotify.max_user_watches`.

**Run all of these as the same user**, in Koel's folder: the server, the worker, the watcher, cron and every command you
type. They share the search index, and files that one user creates can't be changed by another.

## Reverse proxy

A proxy, such as nginx, only has to pass everything on. Remove its `root`, its PHP and rewrite rules, and the
X-Sendfile or X-Accel-Redirect setup: Koel sends songs, images and its own files itself.

```nginx
location / {
    proxy_pass http://127.0.0.1:8000;
    proxy_http_version 1.1;
    proxy_set_header Host $http_host;
    proxy_set_header Connection "";
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
    client_max_body_size 0;
}
```

- Koel believes the `X-Forwarded-*` headers only from addresses in `TRUSTED_PROXIES`, which are private networks by
  default.
- Don't compress or buffer `/api/events`, which carries live updates, `/api/ai/prompt`, where the AI assistant's replies
  appear as they're written, and playlist radios (`/radio/…/stream.mp3`). Koel turns nginx's buffering off for them
  itself.
- Koel needs its own domain or subdomain. A folder, such as `example.com/koel`, isn't supported.

## Updating

Build the new binary and put it in place with `mv`, as Linux doesn't let you copy over a running program. Then run
`koel koel:init`, and restart the server, the worker and the watcher. Open tabs then offer to reload. If you don't use `koel:init`, run `koel migrate --force` and
`koel koel:announce-update`.

## Database

SQLite, MySQL, MariaDB and PostgreSQL work. Microsoft SQL Server doesn't. A new installation on MySQL, MariaDB or
PostgreSQL needs the database's own command, `mysql` or `psql`, to create the tables. SQLite and moving an existing
database don't.

These tables start over empty, because PHP and Go store their times differently: `cache`, `cache_locks`, the
encyclopedia cache, `jobs`, `failed_jobs` and `job_batches`. `broadcast_events` is new. SQLite always checks foreign
keys, so `DB_FOREIGN_KEYS=false` has no effect.

SQLite doesn't wait for the disk after each change anymore, which makes scans much faster. To have it wait, set
`DATABASE_URL=sqlite:/path/to/koel.sqlite?_synchronous=FULL`.

Koel doesn't record changes in the `audits` table anymore. The rows in it stay.

## Live updates and the remote control

Koel sends live updates to browsers itself. Pusher and Reverb aren't used anymore, so their settings can go.
`BROADCAST_CONNECTION=discard` turns live updates and the remote control off.

## Search

Koel can't read PHP Koel's TNTSearch index. With `SCOUT_DRIVER=tntsearch`, or none, it builds its own in
`storage/search` on the first start. `SEARCH_INDEX_PATH` puts it elsewhere. `koel koel:search:import` builds it again.
`database` works as before, and doesn't search lyrics. With `algolia` or `meilisearch`, run `koel search:index` and then
`koel koel:search:import` once after the move: until then, searches give wrong results.

## Images

Covers and avatars stay in `storage/app/public/images`, with the same URLs. The `public/storage` link isn't needed
anymore. Images that still are in `public/img/storage` are moved by `koel:init`. With an `IMAGE_STORAGE_DIR` of your own,
they stay in that folder under `public/`.

## `.env`

Names and defaults stay the same, except for these:

| Variable | Change |
| --- | --- |
| `APP_DEBUG` | Only has an effect with `APP_ENV=local`, so that visitors never see error details. They're in the log. |
| `CLEAN_URLS_ENABLED` | PHP Koel's `.env` sets it to `false`. Remove it, or set it to `true`, for `/albums` instead of `/#/albums`. Old links still work. |
| `QUEUE_CONNECTION` | `beanstalkd` isn't supported, and Koel doesn't start with it. Use `sync`, `database`, `redis` or `sqs`. |
| `CACHE_DRIVER` | `file` keeps the cache in the database, so that the server, the worker and the commands share it. |
| `LOG_CHANNEL` | `stack`, `single` and other channels of PHP Koel stop Koel from starting. Remove it to log to `storage/logs`, one file a day. |
| `MAIL_MAILER` | `mailgun` and `postmark` stop Koel from starting. Use `smtp` with the SMTP server, username and password that Mailgun or Postmark gives you. `ses` ignores `SES_KEY` and `SES_SECRET`: set `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY` and `AWS_DEFAULT_REGION` instead. |
| `STREAMING_METHOD` | Has no effect anymore. With `x-sendfile` or `x-accel-redirect`, songs now stream the normal way. |
| `APP_MAX_SCAN_TIME`, `MEMORY_LIMIT`, `IMAGE_DRIVER` | Have no effect anymore. |
| `DB_CHARSET`, `DB_COLLATION`, `DB_QUEUE_RETRY_AFTER`, `REDIS_QUEUE_RETRY_AFTER`, `REDIS_PREFIX`, `REDIS_CLUSTER`, `REDIS_TIMEOUT` | Have no effect anymore. |
| `SCOUT_PREFIX` | Has no effect anymore. Use `SEARCH_PREFIX` instead, and run `koel koel:search:import`. |
| `SCOUT_QUEUE`, `SCOUT_IDENTIFY`, `TNTSEARCH_*` | Have no effect anymore. |
| `MAIL_LOG_CHANNEL`, `LOG_SLACK_WEBHOOK_URL`, `AUDITING_ENABLED` | Have no effect anymore. |
| `LARAVEL_STORAGE_PATH` | Isn't supported. Koel uses `storage/` in the folder it runs in. |
| `PUSHER_*`, `REVERB_*` | Not used anymore. |
| `SFTP_PORT` | Takes effect now. PHP Koel always used port 22, so check the value if you set one. |
| `SERVER_HOST`, `SERVER_PORT`, `SEARCH_INDEX_PATH` | New, see above. |
| `SERVER_BODY_TIMEOUT` | New. How many seconds an upload may stall before Koel ends it. Defaults to 60. |
| `AI_ENABLED` | New. Set it to `false` to turn the AI assistant off and hide it and its settings. Defaults to `true`. |
| `PASSKEYS_DOMAIN` | New. The domain that passkeys belong to, for a Koel with several subdomains. Keep it empty to keep your passkeys: changing the domain makes existing ones unusable. |

## Cloud storage

- **S3:** browser uploads that never finish stay under `pending/` in your bucket. If you haven't done so for PHP Koel,
  add a [lifecycle rule](https://docs.koel.dev/plus/cloud-storage-support) that deletes them after a day.
- **S3 with Lambda**, which was deprecated: its songs still play, but nothing new can be added that way. Use the S3
  storage instead.

## What behaves differently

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
  invalid too. PHP Koel answered 422 then.
