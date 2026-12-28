---
description: Install Koel from its single binary, configure it, run it as a service behind a reverse proxy, and upgrade or downgrade it.
---

# Getting Started

Koel is one program, `koel`. It carries the web app and its own web server with it, so there's nothing else to
install.

## Requirements

* Linux or macOS, on x86-64 (`amd64`) or ARM (`arm64`)
* [FFmpeg](../usage/ffmpeg), for transcoding and a few other features. Optional, but recommended.
* A recent version of Chrome, Firefox, Safari or Edge to use Koel

## Installation

1. Download the archive for your platform from the [Releases page](https://github.com/koel/koel/releases), for example
   `koel-v11.0.0-linux-amd64.tar.gz`. There are archives for `linux-amd64`, `linux-arm64`, `darwin-amd64` and
   `darwin-arm64` (macOS).
2. Extract it and go into its folder:

   ```bash
   tar -xzf koel-v11.0.0-linux-amd64.tar.gz
   cd koel-v11.0.0-linux-amd64
   ```

3. Run the installer:

   ```bash
   ./koel koel:init
   ```

   It creates the `.env` file and an SQLite database, creates an admin account, asks for your
   [media folder](../usage/music-discovery), and installs the [scheduler](../cli-commands#command-scheduling).
4. Start Koel:

   ```bash
   ./koel serve
   ```

Now open http://localhost:8000 and log in with the email `admin@koel.dev` and the password `KoelIsCool`. Change the
password right away.

::: warning On macOS
macOS may block a downloaded `koel` the first time you run it. If that happens, run this once in Koel's folder:

```bash
xattr -dr com.apple.quarantine .
```
:::

::: tip Keep Koel in its folder
Koel keeps its `.env` file, its `database/` folder and its `storage/` folder in the folder you run it in. Always run
`./koel` from there.
:::

### Use Another Database

Koel keeps its data in a SQLite file, `database/koel.sqlite` by default. To use another file, set `DB_DATABASE` to its
path in `.env`.

To use MySQL, MariaDB or PostgreSQL instead, install its command line tool (`mysql` or `psql`), which Koel uses to create
the tables. Create an empty database and a user for Koel, then set `DB_CONNECTION` when you run the installer in step 3.
It asks for the rest:

```bash
DB_CONNECTION=mysql ./koel koel:init # or mariadb, or pgsql
```

This is for new installations. It doesn't move the data of an existing one.

Keep the SQLite file on a local disk, as [the mode Koel uses it in](https://www.sqlite.org/wal.html) needs one.
Your music can be on one.

## Configuration

Koel's settings are in the `.env` file in Koel's folder. `koel:init` creates it with sensible values. Restart Koel
after you change it. Every setting is listed under [Environment Variables](../environment-variables).

Set `APP_URL` to the address people use to open Koel, such as `https://music.example.com`. Links in emails point there.

`koel serve` listens on `127.0.0.1:8000`. To change that, set `SERVER_HOST` and `SERVER_PORT`, or start it with
`./koel serve --host 0.0.0.0 --port 8080`.

### Configure a Mailer

Koel works without a mailer, but "Forgot password" and user invitations need one. Set `MAIL_MAILER` to `smtp`,
`sendmail` or `ses`, and fill in the `MAIL_*` settings for it. With `MAIL_MAILER=log`, Koel knows there's no mailer and
hides the features that need one.

## Running Koel as a Service

A Koel server runs these parts, all from Koel's folder:

| What | Command | Needed |
|---|---|---|
| Web server | `./koel serve` | Always |
| Scheduler | `./koel schedule:run`, every minute from cron | Always. `koel:init` adds the cron line. |
| Queue worker | `./koel queue:work` | Only when `QUEUE_CONNECTION` is `database`, `redis` or `sqs`. With `sync`, there's no worker. |
| Folder watcher | `./koel koel:watch` | Optional, with local storage. Adds, updates and removes songs as your media folder changes. |

::: warning Use one user for everything
Run the server, the worker, the watcher, cron and every command you type as the same user, never as `root`. They share
files, such as the search index, and files that one user creates can't always be changed by another.
:::

Run `sudo ./koel koel:service:install` to set them up with systemd.

To have Koel start on boot and restart on failure, use `systemd`. Put Koel somewhere stable, such as `/opt/koel`,
before you run `koel:init`: the cron line it adds points at Koel's folder. If you move the folder later, update every path that
points at the old one: remove the old cron line with `crontab -e` and run `./koel koel:scheduler:install` in the new
place, fix any paths in `.env` (such as the SQLite file) and your media path if it was inside the folder, update your
service files below, then run `sudo systemctl daemon-reload` and restart the services.

Create `/etc/systemd/system/koel.service`, with `User` set to the user that ran `koel:init`:

```ini
[Unit]
Description=Koel
After=network.target

[Service]
User=koel
WorkingDirectory=/opt/koel
ExecStart=/opt/koel/koel serve
Restart=on-failure

[Install]
WantedBy=multi-user.target
```

For a queue worker, create `koel-queue.service` the same way, with `ExecStart=/opt/koel/koel queue:work`. Long jobs,
such as transcoding, are cut off when the worker stops, so give it time to finish them, for example with
`TimeoutStopSec=10min`. For the folder watcher, create `koel-watch.service` with
`ExecStart=/opt/koel/koel koel:watch`.

Then start them:

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now koel koel-queue koel-watch
```

On Linux, watching a large library may need a higher `fs.inotify.max_user_watches`.

## Reverse Proxy

To serve Koel over HTTPS, or on port 80 or 443, put a reverse proxy such as nginx or Caddy in front of it. The proxy
only has to pass everything on to Koel. For nginx:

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

* Koel trusts the `X-Forwarded-*` headers only from the addresses in
  [`TRUSTED_PROXIES`](../environment-variables#server), which are private networks by default. Set it if your
  proxy is on a public address.
* Don't compress or buffer `/api/events` (live updates), `/api/ai/prompt` (the AI assistant's replies) and playlist
  radios (`/radio/…/stream.mp3`).
* Koel needs its own domain or subdomain. A folder, such as `example.com/koel`, isn't supported.

## Upgrade

:::danger Back up your database
Always back up your database before upgrading. With SQLite, stop Koel and pause its cron entry first. Then copy
`database/koel.sqlite`, or the file you set as `DB_DATABASE`, together with the files next to it that have the same name
plus `-wal` and `-shm`, if they are there.
:::

1. Download and extract the new archive.
2. Move the new `koel` over the old one with `mv`. Linux doesn't let you copy over a program that's running.
3. In Koel's folder, run `./koel koel:init`. It updates the database.
4. Restart the server, the queue worker and the folder watcher.

Open tabs then offer to reload. Read the [release notes](https://github.com/koel/koel/releases) for anything else a
version needs.

Coming from Koel v10? See [Upgrading from v10](./upgrading-from-v10).

## Downgrade

Koel has no built-in way to downgrade. To go back, restore the database backup you made before upgrading, and put the
old `koel` back in place.
