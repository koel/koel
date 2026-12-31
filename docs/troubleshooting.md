---
outline: [ 2, 2 ]
description: Common Koel issues and their fixes, where to find the log, the doctor command, reinstalling, and where to get help.
---

# Troubleshooting

## First Steps

:::danger Always check the log
On any error, first check the log in `storage/logs`, in files like `laravel-2026-12-14.log`.
:::

Next, check the browser console for JavaScript errors, and the network tab for failed requests. Try disabling the
network cache.

### Run Koel Doctor

Check Koel's setup for common problems by running this in Koel's folder, **as the user that runs Koel**:

```bash
./koel koel:doctor
```

## Common Issues

::: details Koel is stuck at the loading screen after a fresh installation
With no error in the console, clear the browser's cache: open DevTools, tick **Disable cache** in the Network tab, and
reload Koel with DevTools open.
:::

::: details Permission errors
The user that runs Koel must _recursively_ read and write Koel's `storage` folder, and read the media folder. Run every
command as that same user, **never** as `root`, since commands may create files that Koel must change later.
:::

::: details "Unknown error" when scanning from the web interface
Scan from the command line with `./koel koel:scan` for a more detailed message. See
[Music Discovery](usage/music-discovery).
:::

::: details Live updates, the remote controller, or Listen Together don't work behind a reverse proxy
The proxy must not buffer or compress `/api/events`. For nginx, set `proxy_http_version 1.1;` and `gzip off;` for that
path. See [Reverse Proxy](guide/getting-started#reverse-proxy), [Remote Controller](usage/remote-controller), and
[Listen Together](plus/listen-together).
:::

::: details `Multiple licenses found` warning from `koel:license:status`
[Koel Plus](plus/what-is-koel-plus) needs only one license key, and warns when the database has more. This rarely
causes problems. If it does, run `./koel koel:license:deactivate`, empty the `licenses` table, and activate the key
again.
:::

::: details Koel Plus license error after reinstalling or moving Koel
A [Koel Plus](plus/what-is-koel-plus) license key works on one installation only.
[Deactivate](plus/purchase-activation.md#deactivation) it on the old installation first, or email me for support.
:::

::: details Passkeys fail with "can't be added from this address" or "can't be used from this address"
[Passkeys](usage/passkeys) are tied to the domain in `APP_URL`, and work at that domain and its subdomains, on any
port. Set `APP_URL` to the domain people open Koel at (e.g. `APP_URL=https://music.example.com`), then restart Koel.
For several subdomains, set [`PASSKEYS_DOMAIN`](environment-variables.md#passkeys). Behind a reverse proxy,
[`TRUSTED_PROXIES`](environment-variables.md#server) must cover the proxy. Passkeys don't work when Koel is opened by
IP address (like `192.168.1.10`); use a host name.
:::

## Reinstalling Koel

Koel has no built-in way to reinstall itself. To do it by hand:

1. Stop Koel's server, worker, and watcher, then back up the database
2. <PlusBadge /> [Deactivate](plus/purchase-activation.md#deactivation) the Koel Plus license
3. Back up `.env` and the images folder, which holds album art, artist images, user avatars, and more:
   `storage/app/public/images`, or `public/<IMAGE_STORAGE_DIR>` if set
4. Delete or empty Koel's folder
5. Follow the [installation guide](guide/getting-started#installation) up to and including `koel:init`, but don't start
   Koel yet. Until the data is back, the fresh install has the default admin account.
6. Restore the database, `.env`, and the images folder. If Koel's folder changed, update the service files to match.
   Then start Koel
7. <PlusBadge /> [Reactivate](plus/purchase-activation.md#activation) the Koel Plus license

## Ask for Help

Ask on the [issue page](https://github.com/koel/koel/issues) on GitHub.
