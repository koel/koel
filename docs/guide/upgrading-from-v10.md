---
description: Move a Koel v10 installation to Koel v11, keeping its database, media, and .env.
---

# Upgrading from v10

Koel v11 is a complete rewrite of Koel v10 in Go. It's a lot faster and supports more features previously unavailable
due to language restrictions. Your data, media, and generated assets (like album covers and artist images) are 
completely safe. However, a backup of everything is never a bad idea.

## Moving Over

Run every step below as the user that runs v10, in v10's folder.

1. Back up everything!
2. Update Koel to the latest v10.x, and run `php artisan migrate --force` for the latest database schema.
3. Stop v10: its queue worker, PHP-FPM, and any `inotifywait` script.
4. [Download](./getting-started#installation) the `koel` binary and put it in the same folder.
5. Run `./koel koel:migrate-go`.
6. Run `sudo ./koel koel:service:install`.
7. Point the proxy at Koel, in place of v10's setup. See [Reverse Proxy](./getting-started#reverse-proxy).

That's it!

## What's New

Koel v11 brings [Listen Together](../plus/listen-together) <PlusBadge />,
[playlist radio](../usage/radio#playlist-radio), [built-in full-text search](../usage/search), a
[folder watcher](../usage/music-discovery#watch-the-media-directory), and live updates
with nothing to set up, among others. See the [release notes](https://github.com/koel/koel/releases) for the full list.
