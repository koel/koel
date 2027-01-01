---
description: Install Koel from its single binary, configure it, run it as a service behind a reverse proxy, and upgrade or downgrade it.
---

# Getting Started

:::tip Tip
Coming from Koel v10? See [Upgrading from v10](./upgrading-from-v10).
:::

Koel is one program, `koel`, with the client application and its own web server built in. There's nothing to install: 
just download it and run it.

## Requirements

* Linux or macOS, on x86-64 (`amd64`) or ARM (`arm64`)
* Optionally but highly recommended, [FFmpeg](../usage/ffmpeg), for transcoding and a few other features
* A modern browser.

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

4. Start Koel, and its queue worker in another terminal:

   ```bash
   ./koel serve
   ./koel queue:work
   ```

You should now be able to visit http://localhost:8000 in your browser and start using Koel. Log in with
`admin@koel.dev` and `KoelIsCool`, and change the password right away.

::: warning On macOS
If macOS blocks the downloaded `koel`, run this once in Koel's folder:

```bash
xattr -dr com.apple.quarantine .
```
:::

::: tip Keep Koel in its folder
Koel keeps its `.env` file and its `database/` and `storage/` folders in the folder it runs in, so always run `./koel`
from there.
:::

### Use Another Database

By default, Koel creates and uses an SQLite database, but it also supports MySQL, MariaDB, or PostgreSQL. 
To use one of those, run this from the command line and fill in the credentials when asked:

```bash
DB_CONNECTION=mysql ./koel koel:init # or mariadb, or pgsql
```

## Configuration

Koel's configuration is stored in the `.env` file in Koel's folder, which `koel:init` creates and fills with sensible
values. You can always modify the values to suit your environment – just restart Koel afterward. For a full list of the
configuration options, refer to [Environment Variables](../environment-variables).

Set `APP_URL` to the address people open Koel at, such as `https://koel.yourdomain.com`.

`koel serve` listens on `127.0.0.1:8000`. To change that, set `SERVER_HOST` and `SERVER_PORT` in `.env`, or run
`./koel serve --host 0.0.0.0 --port 8080`.

### Configure a Mailer

Though Koel can work without a mailer, certain features like "forgot password" and user invitations require one to be
set up. Set `MAIL_MAILER` to `smtp`, `sendmail`, or `ses`, and fill in its `MAIL_*` settings. If you don't need these
features, simply set `MAIL_MAILER` to `log` or `array` and leave the rest empty, and Koel will know to hide them.

## Running Koel as a Service

A Koel server runs these parts, all from Koel's folder:

| What           | Command                                       | Needed                                                                |
|----------------|-----------------------------------------------|-----------------------------------------------------------------------|
| Web server     | `./koel serve`                                | Always                                                                |
| Scheduler      | `./koel schedule:run`, every minute from cron | Always. `koel:init` adds the cron line.                               |
| Queue worker   | `./koel queue:work`                           | Always, unless `QUEUE_CONNECTION` is `sync` or `discard`.             |
| Folder watcher | `./koel koel:watch`                           | Optional, with local storage. Syncs the library as the media changes. |

::: warning Use one user for everything
Run the server, the worker, the watcher, cron, and every command as the same user, never as `root`. Files one user
creates, such as the search index, can't always be changed by another.
:::

The easiest way to set them up with systemd is to let Koel do it for you:

```bash
sudo ./koel koel:service:install
```

If you'd rather set them up by hand, put Koel somewhere stable, such as `/opt/koel`, before running `koel:init`, since
the cron line points at Koel's folder. Then create `/etc/systemd/system/koel.service`, with `User` set to the user that
ran `koel:init`:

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
* Don't compress or buffer `/api/events` (live updates), `/api/ai/prompt`
  ([AI assistant](../plus/ai-assistant)), and [playlist radios](../usage/radio#playlist-radio)
  (`/radio/…/stream.mp3`).
* Koel needs its own domain or subdomain. A folder, such as `example.com/koel`, isn't supported.

## Upgrade

:::danger Back up your database
Remember to always back up your database before upgrading. With SQLite, stop Koel, pause its cron entry, and back up the
`database/` folder.
:::

Since Koel is a single binary, upgrading it is as simple as:

1. Download and extract the new archive.
2. Move the new `koel` over the old one with `mv`. Linux can't copy over a running program.
3. In Koel's folder, run `./koel koel:init` to update the database.
4. Restart the server, the queue worker, and the folder watcher.

Open tabs then offer to reload.

Coming from Koel v10? See [Upgrading from v10](./upgrading-from-v10).

:::tip Always read release notes
Always read the [release notes](https://github.com/koel/koel/releases) for specific guides as well as other important
changes you might be missing.
:::

## Downgrade

Koel does not provide a built-in downgrade mechanism. In the unlikely event that you need to downgrade, restore the 
database backup you made before upgrading, and put the old `koel` back.
