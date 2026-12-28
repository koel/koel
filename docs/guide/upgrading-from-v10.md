---
description: Move a Koel v10 installation to Koel v11, which keeps your database, media and .env.
---

# Upgrading from v10

Koel v11 uses the database, media and `.env` of your Koel v10.

## Moving Over

Run every step as the user that runs v10, in v10's folder.

1. Update your Koel v10 to v10.0.0, and run `php artisan migrate` there.
2. Back up the database and `.env`.
3. Stop v10: its queue worker, PHP-FPM, any `inotifywait` script and its cron line.
4. [Download](./getting-started#installation) the `koel` binary and put it in v10's folder.
5. Run `./koel koel:init` to update the database and add the cron job.
6. Start `./koel serve`, `./koel queue:work` and `./koel koel:watch`. See
   [Running Koel as a Service](./getting-started#running-koel-as-a-service).
7. Run `./koel koel:doctor` and fix what it reports.
8. Point your proxy at Koel, in place of v10's setup. See [Reverse Proxy](./getting-started#reverse-proxy).

Koel needs its own domain or subdomain, not a folder like `example.com/koel`. Once it runs, you can delete v10's code.
`php artisan <command>` becomes `./koel <command>`.

## Only If…

- **You search with Algolia or Meilisearch:** run `./koel search:index` and `./koel koel:search:import`.
- **You keep songs on S3:** add a [lifecycle rule](../plus/cloud-storage-support) that deletes `pending/` after a day.
  With S3 and Lambda, songs still play, but new ones can't be added: switch to plain S3.
- **You set `IMAGE_STORAGE_DIR`:** keep that folder and `public/`.
- **You set `SFTP_PORT`:** it takes effect now. v10 always used port 22.
- **`AUDIO_ANALYSIS_QUEUE` names a queue:** run the worker with `--queue=default,<name>`.
- **You want SQLite to wait for the disk after each change**, as v10 did: add `?_synchronous=FULL` to `DATABASE_URL`.
- **You use Microsoft SQL Server:** Koel doesn't support it.
- **You used `/log-viewer`:** it's gone. Logs are in `storage/logs`.
- **You go back to v10:** restore the backup.

## What's New

Koel v11 also brings new features, such as [Listen Together](../plus/listen-together) <PlusBadge />,
[playlist radio](../usage/radio#playlist-radio), [search](../usage/search) that forgives typos and finds lyrics, a
[folder watcher](../usage/music-discovery#watch-the-media-directory), and [live updates](../usage/remote-controller)
with nothing to set up. See the [release notes](https://github.com/koel/koel/releases) for the full list.
