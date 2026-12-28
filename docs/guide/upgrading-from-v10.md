---
description: Move a Koel v10 installation to Koel v11, which keeps your database, media and .env.
---

# Upgrading from v10

Koel v11 uses the database, media and `.env` of your Koel v10.

## Moving Over

Run every step as the user that runs v10, in v10's folder.

1. Update your Koel v10 to v10.0.0, and run `php artisan migrate` there.
2. Back up the database and `.env`.
3. Stop v10: its queue worker, PHP-FPM and any `inotifywait` script.
4. [Download](./getting-started#installation) the `koel` binary and put it in v10's folder.
5. Run `./koel koel:migrate-go`.
6. Run `./koel serve`, `./koel queue:work` and `./koel koel:watch` as services: see [Running Koel as a Service](./getting-started#running-koel-as-a-service).
7. Point your proxy at Koel, in place of v10's setup. See [Reverse Proxy](./getting-started#reverse-proxy).

Koel needs its own domain or subdomain, not a folder like `example.com/koel`. `php artisan <command>` becomes
`./koel <command>`.

## What's New

Koel v11 also brings new features, such as [Listen Together](../plus/listen-together) <PlusBadge />,
[playlist radio](../usage/radio#playlist-radio), [search](../usage/search) that forgives typos and finds lyrics, a
[folder watcher](../usage/music-discovery#watch-the-media-directory), and [live updates](../usage/remote-controller)
with nothing to set up. See the [release notes](https://github.com/koel/koel/releases) for the full list.
