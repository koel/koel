---
description: Move a Koel v10 installation to Koel v11, which keeps your database, media and .env.
---

# Upgrading from v10

Koel v11 uses the database, media and `.env` of your Koel v10.

## Moving Over

1. Update your Koel v10 to v10.0.0, and run `php artisan migrate` there.
2. Back up the database and `.env`.
3. Stop v10: let its queue worker finish its jobs, then stop it, PHP-FPM and any `inotifywait` script, and
   remove its `artisan schedule:run` cron line.
4. [Download](./getting-started#installation) the `koel` binary and put it in v10's folder. Keep `APP_KEY` as it is.
5. In that folder, as the user that will run Koel, run `./koel koel:init`. It updates the database and adds Koel's
   cron line.
6. Start `./koel serve` and `./koel queue:work`, and `./koel koel:watch` in place of the `inotifywait` script. See
   [Running Koel as a Service](./getting-started#running-koel-as-a-service).
7. Run `./koel koel:doctor` and fix what it reports. It also tells you about settings that changed.
8. Point your proxy at Koel, in place of v10's setup. See [Reverse Proxy](./getting-started#reverse-proxy).

Koel needs its own domain or subdomain: `example.com/koel` doesn't work. v10's code and `public/` can go now.
Commands keep their names: `php artisan koel:scan` becomes `./koel koel:scan`.

## Only If…

- **You search with Algolia or Meilisearch:** run `./koel search:index`, then `./koel koel:search:import`. Until then,
  searches give wrong results.
- **You keep songs on S3:** add a [lifecycle rule](../plus/cloud-storage-support) that deletes `pending/` after a day,
  if you don't have one. Songs on S3 with Lambda still play, but new ones can't be added that way: use S3 instead.
- **You set `IMAGE_STORAGE_DIR`:** keep that folder in `public/`.
- **You set `SFTP_PORT`:** Koel uses it now. v10 always used port 22.
- **`AUDIO_ANALYSIS_QUEUE` names a queue:** run the worker with `--queue=default,<name>`.
- **You use SQLite and want it to wait for the disk after each change**, as v10 did: set
  `DATABASE_URL=sqlite:/path/to/koel.sqlite?_synchronous=FULL`. Scans are slower then.
- **You use Microsoft SQL Server:** Koel doesn't support it.
- **You used the log viewer at `/log-viewer`:** it's gone. The log is in `storage/logs`.
- **You go back to v10:** restore the backup.

## What's New

Koel v11 also brings new features, such as [Listen Together](../plus/listen-together) <PlusBadge />,
[playlist radio](../usage/radio#playlist-radio), [search](../usage/search) that forgives typos and finds lyrics, a
[folder watcher](../usage/music-discovery#watch-the-media-directory), and [live updates](../usage/remote-controller)
with nothing to set up. See the [release notes](https://github.com/koel/koel/releases) for the full list.
