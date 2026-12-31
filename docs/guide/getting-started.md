---
description: Install Koel from its single binary, configure it, run it as a service behind a reverse proxy, and upgrade or downgrade it.
---

# Getting Started

Koel is one program, `koel`, with the web app and its own web server built in. There's nothing else to install.

## Requirements

* Linux or macOS, on x86-64 (`amd64`) or ARM (`arm64`)
* Optionally, [FFmpeg](../usage/ffmpeg), for transcoding and a few other features
* A recent Chrome, Firefox, Safari, or Edge

## Installation

1. Download the archive for the platform from the [Releases page](https://github.com/koel/koel/releases): `linux-amd64`,
   `linux-arm64`, `darwin-amd64`, or `darwin-arm64` (macOS), such as `koel-v11.0.0-linux-amd64.tar.gz`.
2. Extract it and go into its folder:

   ```bash
   tar -xzf koel-v11.0.0-linux-amd64.tar.gz
   cd koel-v11.0.0-linux-amd64
   ```

3. Run the installer, which creates the `.env` file, an SQLite database, and an admin account, asks for the
   [media folder](../usage/music-discovery), and installs the [scheduler](../cli-commands#command-scheduling):

   ```bash
   ./koel koel:init
   ```

4. Start Koel:

   ```bash
   ./koel serve
   ```

Open http://localhost:8000 and log in with `admin@koel.dev` and `KoelIsCool`. Change the password right away.

::: warning On macOS
If macOS blocks the downloaded `koel`, run this once in Koel's folder:

```bash
xattr -dr com.apple.quarantine .
```
:::

::: tip Keep Koel in its folder
Koel keeps its `.env` file and its `database/` and `storage/` folders in the folder it runs in. Always run `./koel` from
there.
:::

### Use Another Database

To use MySQL, MariaDB, or PostgreSQL instead of SQLite, run this and fill in the credentials:

```bash
DB_CONNECTION=mysql ./koel koel:init # or mariadb, or pgsql
```

## Configuration

Koel's settings are in the `.env` file in Koel's folder, listed under [Environment Variables](../environment-variables).
Restart Koel after changing it.

Set `APP_URL` to the address people open Koel at, such as `https://music.example.com`. Links in emails point there.

`koel serve` listens on `127.0.0.1:8000`. To change that, set `SERVER_HOST` and `SERVER_PORT`, or run
`./koel serve --host 0.0.0.0 --port 8080`.

### Configure a Mailer

"Forgot password" and user invitations need a mailer. Set `MAIL_MAILER` to `smtp`, `sendmail`, or `ses`, and fill in its
`MAIL_*` settings. With `MAIL_MAILER=log`, Koel hides the features that need a mailer.

## Running Koel as a Service

A Koel server runs these parts, all from Koel's folder:

| What           | Command                                       | Needed                                                                |
|----------------|-----------------------------------------------|-----------------------------------------------------------------------|
| Web server     | `./koel serve`                                | Always                                                                |
| Scheduler      | `./koel schedule:run`, every minute from cron | Always. `koel:init` adds the cron line.                               |
| Queue worker   | `./koel queue:work`                           | Only when `QUEUE_CONNECTION` is `database`, `redis`, or `sqs`.        |
| Folder watcher | `./koel koel:watch`                           | Optional, with local storage. Syncs the library as the media changes. |

::: warning Use one user for everything
Run the server, the worker, the watcher, cron, and every command as the same user, never as `root`. Files one user
creates, such as the search index, can't always be changed by another.
:::

Set them up with systemd by running `sudo ./koel koel:service:install`.

To set them up by hand, put Koel somewhere stable, such as `/opt/koel`, before running `koel:init`, since the cron line
points at Koel's folder. Then create `/etc/systemd/system/koel.service`, with `User` set to the user that ran
`koel:init`:

```ini
[Unit]
Description=Koel
After=network.target

[Service]
User=koel
WorkingDirectory=/opt/koel
ExecStart=/opt/koel/koel serve
Restart=always

[Install]
WantedBy=multi-user.target
```

Create `koel-queue.service` the same way, with `ExecStart=/opt/koel/koel queue:work`. Stopping the worker cuts off long
jobs, such as transcoding, so give it time to finish them, for example with `TimeoutStopSec=10min`. Create
`koel-watch.service` with `ExecStart=/opt/koel/koel koel:watch`.

Then start them:

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now koel koel-queue koel-watch
```

On Linux, watching a large library may need a higher `fs.inotify.max_user_watches`.

To move Koel's folder later:

1. Remove the old cron line with `crontab -e`, and run `./koel koel:scheduler:install` in the new folder.
2. Fix the paths in `.env`, such as the SQLite file, and the media path if it was inside the folder.
3. Update the service files, run `sudo systemctl daemon-reload`, and restart the services.

## Reverse Proxy

To serve Koel over HTTPS, or on port 80 or 443, put a reverse proxy such as nginx or Caddy in front of it, passing
everything on to Koel. For nginx:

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

* Koel trusts the `X-Forwarded-*` headers only from [`TRUSTED_PROXIES`](../environment-variables#server), private
  networks by default. Set it for a proxy on a public address.
* Don't compress or buffer `/api/events` ([live updates](../usage/remote-controller)), `/api/ai/prompt`
  ([AI assistant](../plus/ai-assistant)), and [playlist radios](../usage/radio#playlist-radio)
  (`/radio/…/stream.mp3`).
* Koel needs its own domain or subdomain. A folder, such as `example.com/koel`, isn't supported.

## Upgrade

:::danger Back up the database
Always back up the database before upgrading. With SQLite, stop Koel, pause its cron entry, and copy the `database/`
folder.
:::

1. Download and extract the new archive.
2. Move the new `koel` over the old one with `mv`. Linux can't copy over a running program.
3. In Koel's folder, run `./koel koel:init` to update the database.
4. Restart the server, the queue worker, and the folder watcher.

Open tabs then offer to reload. Check the [release notes](https://github.com/koel/koel/releases) for extra steps.

From Koel v10, see [Upgrading from v10](./upgrading-from-v10).

## Downgrade

Restore the database backup made before upgrading, and put the old `koel` back.
