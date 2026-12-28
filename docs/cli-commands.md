---
outline: [2, 3]
description: Reference for Koel's command line, including the server, the queue worker, scanning, watching, search indexing, storage setup and scheduling.
---

# CLI Commands

Everything Koel does on the command line goes through the `koel` binary. Run it from Koel's folder:

```bash
./koel <command>
```

To see every command, run `./koel list`. To get help on one, run `./koel help <command>`.

:::warning Warning
Run commands as the same user that runs Koel, **never** as `root`. Otherwise, Koel might create files that it can't
change later, such as the search index or the log. Only `koel:service:install` needs `sudo`.
:::

## Running Koel

### `serve`

Start Koel's web server. It listens on `SERVER_HOST` and `SERVER_PORT`, `127.0.0.1:8000` by default.

```bash
./koel serve [--host=<address>] [--port=<port>]
```

| Name      | Description                                      |
|-----------|--------------------------------------------------|
| `--host=` | Listen on this address instead of `SERVER_HOST`. |
| `--port=` | Listen on this port instead of `SERVER_PORT`.    |

### `queue:work`

Run the jobs that wait in the queue. Needed only when `QUEUE_CONNECTION` is `database`, `redis` or `sqs`.

```bash
./koel queue:work [options] [<connection>]
```

| Name                | Description                                                                        |
|---------------------|------------------------------------------------------------------------------------|
| `--queue=`          | The queues to work, in order, such as `default,analysis`.                          |
| `--concurrency=`    | How many jobs to run at the same time. Defaults to 1.                              |
| `--sleep=`          | How many seconds to wait before checking again when there's no job. Defaults to 3. |
| `--max-jobs=`       | Stop after this many jobs.                                                         |
| `--max-time=`       | Stop after this many seconds.                                                      |
| `--stop-when-empty` | Stop once the queues are empty.                                                    |

`queue:failed`, `queue:retry`, `queue:forget`, `queue:flush` and `queue:clear` list, retry and remove jobs.

### `schedule:run`

Run the scheduled tasks that are due. Cron runs it every minute. See [Command Scheduling](#command-scheduling).

### `migrate`

Update the database's tables. `koel:init` runs it for you.

```bash
./koel migrate --force
```

## Koel Commands

### `koel:admin:change-password`

Change a user's password.

```bash
./koel koel:admin:change-password [<email>]
```

| Name    | Description                                            |
|---------|--------------------------------------------------------|
| `email` | The user's email. If empty, the default admin is used. |

### `koel:admin:set-user-role`

Set a user's role.

```bash
./koel koel:admin:set-user-role <email>
```

| Name    | Description       |
|---------|-------------------|
| `email` | The user's email. |

### `koel:announce-update`

Let open Koel tabs know that a new version is running, so they offer to reload. `koel:init` runs it for you.

```bash
./koel koel:announce-update
```

### `koel:clean-up-duplicate-uploads`

Remove duplicate uploads that nobody has dealt with, and their files.

```bash
./koel koel:clean-up-duplicate-uploads [--days=<days>]
```

| Name      | Description                                               |
|-----------|-----------------------------------------------------------|
| `--days=` | Remove the ones older than this many days. Defaults to 7. |

### `koel:clean-up-temp-files`

Remove temporary files, such as downloaded and transcoded files, older than a certain age.

```bash
./koel koel:clean-up-temp-files [--age=<minutes>]
```

| Name     | Description                                                             |
|----------|-------------------------------------------------------------------------|
| `--age=` | The age of the files to remove, in minutes. Defaults to 1440 (one day). |

### `koel:create-song-previews`

Create 30-second previews of songs that don't have one yet. Embeds in Preview mode <PlusBadge /> play these instead
of the full songs. Needs [FFmpeg](./usage/ffmpeg).

```bash
./koel koel:create-song-previews
```

### `koel:doctor`

Check Koel's setup: settings left from v10, folders, database, storage, search, FFmpeg, services, mail, the
scheduler, the queue worker, failed jobs and the license. See [Troubleshooting](./troubleshooting#run-koel-doctor).

```bash
./koel koel:doctor
```

### `koel:extract-folders`

Build the folder tree for songs that have none. Scans do this for you, so it's needed only once, for songs added
before folders existed.

```bash
./koel koel:extract-folders
```

### `koel:fetch-artwork`

Fetch missing artist images and album covers from the available sources. Set up Spotify or MusicBrainz in
[Service Integrations](./service-integrations) first.

Covers are found by MusicBrainz identifier, so run [`koel:fetch-mbids`](#koel-fetch-mbids) first to fill in the albums
that don't have one yet.

To avoid rate limits, Koel waits between requests, 1 second by default.

```bash
./koel koel:fetch-artwork [--delay=<seconds>]
```

### `koel:fetch-mbids`

Fetch missing MusicBrainz identifiers for albums, artists and songs. Koel reads these identifiers from your files when
it scans them, and looks up the rest when you open an album or an artist. This command looks up everything that's
still missing in one go, so songs you haven't browsed to also carry an identifier when Koel sends a listen to
ListenBrainz or answers a Subsonic client.

MusicBrainz accepts one request per second, so a large library takes a while. You can stop the command at any time
and run it again later: it only looks up what's still missing, and never replaces an identifier from your files.

```bash
./koel koel:fetch-mbids
```

### `koel:fill-file-sizes`

Fill in missing song file sizes, so **Storage used** on the Statistics screen is right. Nothing is downloaded.

```bash
./koel koel:fill-file-sizes
```

### `koel:generate-small-covers`

Create the small album covers that Koel shows in song lists, the queue and the footer, for albums that have none yet.
Koel makes these by itself whenever an album gets a new cover. Until they exist, Koel shows the full covers.

```bash
./koel koel:generate-small-covers
```

### `koel:init`

Install or upgrade Koel. It creates `.env`, sets up the database, creates the admin account, asks for the media
folder, installs the scheduler and lets open tabs know about the new version. A new Koel uses SQLite, unless you
[choose another database](./guide/getting-started#use-another-database).

```bash
./koel koel:init [--no-scheduler]
```

| Name             | Description                                                    |
|------------------|----------------------------------------------------------------|
| `--no-scheduler` | Don't install the scheduler.                                   |
| `--no-assets`    | Accepted for old install scripts. Koel comes with its web app. |

### `koel:license:activate`

Activate a Koel Plus license.

```bash
./koel koel:license:activate <key>
```

### `koel:license:deactivate`

Deactivate the current Koel Plus license.

```bash
./koel koel:license:deactivate
```

### `koel:license:status`

Check the current Koel Plus license.

```bash
./koel koel:license:status
```

### `koel:migrate-go`

Move from v10, once. See [Upgrading from v10](./guide/upgrading-from-v10).

```bash
./koel koel:migrate-go
```

### `koel:podcasts:sync`

Fetch new episodes of every podcast.

```bash
./koel koel:podcasts:sync [--jobs=<number>]
```

| Name            | Description                                       |
|-----------------|---------------------------------------------------|
| `-J`, `--jobs=` | How many podcasts to sync at once. Defaults to 4. |

### `koel:prune`

Remove empty artists, albums and genres. `koel:tidy` is its old name.

```bash
./koel koel:prune [--dry-run]
```

| Name        | Description                                      |
|-------------|--------------------------------------------------|
| `--dry-run` | List what would be removed, without removing it. |

### `koel:scan`

Scan the media folder for songs. Works with local storage only. See [Music Discovery](./usage/music-discovery).

```bash
./koel koel:scan [options]
./koel koel:sync [options] # Old name
```

| Name              | Description                                                                                                                                                              |
|-------------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `-O`, `--owner=`  | The ID of the user who should own the new songs. Defaults to the first admin.                                                                                            |
| `-P`, `--private` | Make the new songs private to their owner.                                                                                                                               |
| `-I`, `--ignore=` | The comma-separated tags to leave alone. Valid tags are `title`, `title_sort`, `album`, `artist`, `albumartist`, `track`, `disc`, `year`, `genre`, `lyrics` and `cover`. |
| `--only=`         | The comma-separated tags to scan, leaving all others alone. Takes the same tags as `--ignore`, and can't be used with it. Add `--force` to also scan unchanged files.    |
| `-F`, `--force`   | Scan files even when they haven't changed.                                                                                                                               |
| `-J`, `--jobs=`   | How many files to read at once. Defaults to `SCAN_JOBS`, which is 4.                                                                                                     |

### `koel:scheduler:install`

Add the [scheduler](#command-scheduling)'s line to the current user's crontab.

```bash
./koel koel:scheduler:install
```

### `koel:search:import`

Build the search index again, with every song, album, artist, podcast and radio station. See
[Instant Search](./usage/search).

```bash
./koel koel:search:import
```

With Algolia or Meilisearch, run `./koel search:index` once before it, to create the indexes.

### `koel:service:install`

Set up Koel's [services](./guide/getting-started#running-koel-as-a-service) with systemd, and start them.

```bash
sudo ./koel koel:service:install
```

### `koel:storage`

Set up where Koel keeps your media. It asks which storage to use, then runs one of the commands below.

```bash
./koel koel:storage
```

### `koel:storage:local`

Use a folder on the server for your media.

```bash
./koel koel:storage:local
```

### `koel:storage:s3` <PlusBadge />

Use Amazon S3 or a compatible service, such as Cloudflare R2 or DigitalOcean Spaces, for your media.

```bash
./koel koel:storage:s3
```

### `koel:storage:dropbox` <PlusBadge />

Use Dropbox for your media.

```bash
./koel koel:storage:dropbox
```

### `koel:storage:webdav` <PlusBadge />

Use WebDAV, such as Nextcloud, ownCloud or a plain WebDAV server, for your media.

```bash
./koel koel:storage:webdav
```

### `koel:subsonic:apikey`

Show a user's Subsonic API key. See [Subsonic Clients](./usage/subsonic).

```bash
./koel koel:subsonic:apikey <email>
```

### `koel:tags:collect`

Read the given tags of every song again. Valid tags are `year` and `genre`.

```bash
./koel koel:tags:collect <tag>...
```

### `koel:watch`

Watch the media folder and keep the library in step with it: new, changed, moved and deleted files are picked up
right away. Works with local storage only. It runs until you stop it, so run it as a
[service](./guide/getting-started#running-koel-as-a-service).

```bash
./koel koel:watch [options]
```

| Name              | Description                                                                   |
|-------------------|-------------------------------------------------------------------------------|
| `-O`, `--owner=`  | The ID of the user who should own the new songs. Defaults to the first admin. |
| `-P`, `--private` | Make the new songs private to their owner.                                    |

On Linux, watching a large library may need a higher `fs.inotify.max_user_watches`.

## Command Scheduling

Koel runs some tasks on a schedule. Every day, it:

* removes empty artists, albums and genres (`koel:prune`)
* removes old temporary files and duplicate uploads
* removes invited users whose invitation ran out
* scans the media folder (`koel:scan`), with local storage
* syncs podcasts (`koel:podcasts:sync`), unless podcasts are turned off

Every five minutes, it also ends [Listen Together](./plus/listen-together) sessions that have been idle for half an
hour.

For this, cron runs `./koel schedule:run` every minute. `koel:init` adds the line to the crontab of the user that
runs it. If you ran `koel:init` with `--no-scheduler`, add it with:

```bash
./koel koel:scheduler:install
```

Or add this line to the crontab yourself:

```bash
* * * * * cd /path/to/koel && ./koel schedule:run >> /dev/null 2>&1
```

To see the scheduled tasks, run `./koel schedule:list`.
