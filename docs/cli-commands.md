---
outline: [2, 3]
description: Reference for Koel's command line, including the server, the queue worker, scanning, watching, search indexing, storage setup, and scheduling.
---

# CLI Commands

Run Koel's commands with the `koel` binary, from Koel's folder:

```bash
./koel <command>
```

List all commands with `./koel list`. Get help on one with `./koel help <command>`.

:::warning Warning
Run commands as Koel's user, **never** as `root`. Only `koel:service:install` needs `sudo`.
:::

## Running Koel

### `serve`

Start Koel's web server.

```bash
./koel serve [--host=<address>] [--port=<port>]
```

| Name      | Description                                                    |
|-----------|----------------------------------------------------------------|
| `--host=` | Address to listen on. Defaults to `SERVER_HOST` (`127.0.0.1`). |
| `--port=` | Port to listen on. Defaults to `SERVER_PORT` (`8000`).         |

### `queue:work`

Run queued jobs. Needed only when `QUEUE_CONNECTION` is `database`, `redis`, or `sqs`.

```bash
./koel queue:work [options] [<connection>]
```

| Name                | Description                                               |
|---------------------|-----------------------------------------------------------|
| `--queue=`          | Comma-separated queues to work, in order.                 |
| `--concurrency=`    | Jobs to run at once. Defaults to 1.                       |
| `--sleep=`          | Seconds to wait when the queues are empty. Defaults to 3. |
| `--max-jobs=`       | Jobs to run before stopping.                              |
| `--max-time=`       | Seconds to run before stopping.                           |
| `--stop-when-empty` | Stop once the queues are empty.                           |

`queue:failed`, `queue:retry`, `queue:forget`, `queue:flush`, and `queue:clear` list, retry, and remove jobs.

### `schedule:run`

Run the scheduled tasks. See [Command Scheduling](#command-scheduling).

### `migrate`

Migrate the database. `koel:init` runs it automatically.

```bash
./koel migrate [options]
```

| Name      | Description                                                         |
|-----------|---------------------------------------------------------------------|
| `--force` | Skip the confirmation in production, and create a missing database. |

## Koel Commands

### `koel:admin:change-password`

Change a user's password.

```bash
./koel koel:admin:change-password [<email>]
```

| Name    | Description                                      |
|---------|--------------------------------------------------|
| `email` | The user's email. Defaults to the default admin. |

### `koel:admin:set-user-role`

Set a user's role.

```bash
./koel koel:admin:set-user-role <email>
```

| Name    | Description       |
|---------|-------------------|
| `email` | The user's email. |

### `koel:announce-update`

Tell open Koel tabs to offer a reload after an update. `koel:init` runs it automatically.

```bash
./koel koel:announce-update
```

### `koel:clean-up-duplicate-uploads`

Remove [duplicate uploads](./usage/music-discovery#upload-via-the-web-interface) left undecided on the Upload screen,
with their files.

```bash
./koel koel:clean-up-duplicate-uploads [--days=<days>]
```

| Name      | Description                                                   |
|-----------|---------------------------------------------------------------|
| `--days=` | Minimum age of the uploads to remove, in days. Defaults to 7. |

### `koel:clean-up-temp-files`

Remove temporary files, such as downloads and transcodes.

```bash
./koel koel:clean-up-temp-files [--age=<minutes>]
```

| Name     | Description                                                                 |
|----------|-----------------------------------------------------------------------------|
| `--age=` | Minimum age of the files to remove, in minutes. Defaults to 1440 (one day). |

### `koel:create-song-previews`

Create the missing 30-second song previews for [embeds](./usage/embedding) in Preview mode <PlusBadge />. Needs
[FFmpeg](./usage/ffmpeg).

```bash
./koel koel:create-song-previews
```

### `koel:doctor`

Check Koel's setup for problems. See [Troubleshooting](./troubleshooting#run-koel-doctor).

```bash
./koel koel:doctor
```

### `koel:extract-folders`

Build the folder tree for songs without one. Scans do this automatically.

```bash
./koel koel:extract-folders
```

### `koel:fetch-artwork`

Fetch missing artist images and album covers. Needs Spotify or MusicBrainz [set up](./service-integrations). Run
[`koel:fetch-mbids`](#koel-fetch-mbids) first for more covers.

```bash
./koel koel:fetch-artwork [--delay=<seconds>]
```

| Name       | Description                                      |
|------------|--------------------------------------------------|
| `--delay=` | Seconds to wait between requests. Defaults to 1. |

### `koel:fetch-mbids`

Fetch missing MusicBrainz identifiers of albums, artists, and songs. Can be stopped and rerun.

```bash
./koel koel:fetch-mbids
```

### `koel:fill-file-sizes`

Fill in missing song file sizes.

```bash
./koel koel:fill-file-sizes
```

### `koel:generate-small-covers`

Create missing small album covers.

```bash
./koel koel:generate-small-covers
```

### `koel:init`

Install or upgrade Koel: create `.env`, set up the database and the admin account, ask for the media folder, install
the [scheduler](#command-scheduling), and notify open tabs. Uses SQLite by default; see
[Use Another Database](./guide/getting-started#use-another-database).

```bash
./koel koel:init [--no-scheduler]
```

| Name             | Description                    |
|------------------|--------------------------------|
| `--no-scheduler` | Skip installing the scheduler. |
| `--no-assets`    | No effect.                     |

### `koel:license:activate`

Activate a [Koel Plus](./plus/what-is-koel-plus) license. See [Purchase & Activation](./plus/purchase-activation).

```bash
./koel koel:license:activate <key>
```

### `koel:license:deactivate`

Deactivate the [Koel Plus](./plus/what-is-koel-plus) license.

```bash
./koel koel:license:deactivate
```

### `koel:license:status`

Show the [Koel Plus](./plus/what-is-koel-plus) license status.

```bash
./koel koel:license:status
```

### `koel:migrate-go`

Move from v10, once. See [Upgrading from v10](./guide/upgrading-from-v10).

```bash
./koel koel:migrate-go
```

### `koel:podcasts:sync`

Fetch new episodes of every [podcast](./usage/podcasts).

```bash
./koel koel:podcasts:sync [--jobs=<number>]
```

| Name            | Description                              |
|-----------------|------------------------------------------|
| `-J`, `--jobs=` | Podcasts to sync at once. Defaults to 4. |

### `koel:prune`

Remove empty artists, albums, and genres.

```bash
./koel koel:prune [--dry-run]
```

| Name        | Description                      |
|-------------|----------------------------------|
| `--dry-run` | Only list what would be removed. |

### `koel:scan`

Scan the media folder for songs. Local storage only. See [Music Discovery](./usage/music-discovery).

```bash
./koel koel:scan [options]
```

| Name              | Description                                                                                                                                            |
|-------------------|--------------------------------------------------------------------------------------------------------------------------------------------------------|
| `-O`, `--owner=`  | ID of the user to own new songs. Defaults to the first admin.                                                                                          |
| `-P`, `--private` | Make new songs private to their owner.                                                                                                                 |
| `-I`, `--ignore=` | Comma-separated tags to leave alone: `title`, `title_sort`, `album`, `artist`, `albumartist`, `track`, `disc`, `year`, `genre`, `lyrics`, and `cover`. |
| `--only=`         | Comma-separated tags to scan, leaving the rest alone. Same tags as `--ignore`, and not combinable with it. Add `--force` to include unchanged files.   |
| `-F`, `--force`   | Rescan even unchanged files.                                                                                                                           |
| `-J`, `--jobs=`   | Files to read at once. Defaults to `SCAN_JOBS` (4).                                                                                                    |

### `koel:scheduler:install`

Add the [scheduler](#command-scheduling)'s line to the current user's crontab.

```bash
./koel koel:scheduler:install
```

### `koel:search:import`

Rebuild the search index. See [Instant Search](./usage/search).

```bash
./koel koel:search:import
```

With Algolia or Meilisearch, run `./koel search:index` first to create the indexes.

### `koel:service:install`

Set up and start Koel's [services](./guide/getting-started#running-koel-as-a-service) with systemd.

```bash
sudo ./koel koel:service:install
```

### `koel:storage`

Choose where Koel keeps the media.

```bash
./koel koel:storage
```

### `koel:storage:local`

Keep the media in a folder on the server.

```bash
./koel koel:storage:local
```

### `koel:storage:s3` <PlusBadge />

Keep the media on Amazon S3 or a compatible service, such as Cloudflare R2 or DigitalOcean Spaces.

```bash
./koel koel:storage:s3
```

### `koel:storage:dropbox` <PlusBadge />

Keep the media on Dropbox.

```bash
./koel koel:storage:dropbox
```

### `koel:storage:webdav` <PlusBadge />

Keep the media on a WebDAV server, such as Nextcloud or ownCloud.

```bash
./koel koel:storage:webdav
```

### `koel:subsonic:apikey`

Show a user's Subsonic API key. See [Subsonic Clients](./usage/subsonic).

```bash
./koel koel:subsonic:apikey <email>
```

### `koel:tags:collect`

Reread the given tags, `year` or `genre`, of every song.

```bash
./koel koel:tags:collect <tag>...
```

### `koel:watch`

Sync the library with the media folder as files change. Local storage only. Runs until stopped, so run it as a
[service](./guide/getting-started#running-koel-as-a-service).

```bash
./koel koel:watch [options]
```

| Name              | Description                                                   |
|-------------------|---------------------------------------------------------------|
| `-O`, `--owner=`  | ID of the user to own new songs. Defaults to the first admin. |
| `-P`, `--private` | Make new songs private to their owner.                        |

On Linux, large libraries may need a higher `fs.inotify.max_user_watches`.

## Command Scheduling

Koel runs some tasks on a schedule. Every day, it:

* removes empty artists, albums, and genres (`koel:prune`)
* removes old temporary files and duplicate uploads
* removes expired invitations
* scans the media folder (`koel:scan`), with local storage
* syncs podcasts (`koel:podcasts:sync`), unless podcasts are turned off

Every five minutes, it ends [Listen Together](./plus/listen-together) sessions idle for half an hour.

For this, cron runs `./koel schedule:run` every minute. `koel:init` adds this line to its user's crontab. 
The crontab can also be installed manually with:

```bash
./koel koel:scheduler:install
```

Or by editing the user's crontab directly:

```bash
* * * * * cd /path/to/koel && ./koel schedule:run >> /dev/null 2>&1
```

List the scheduled tasks with `./koel schedule:list`.
