---
outline: [ 2, 2 ]
description: Common Koel issues and solutions, debugging steps, log locations, and how to get help.
---

# Troubleshooting

While Koel strives to be as user-friendly and bug-free as possible, things can still go wrong.
Don't panic! This page will guide you through the process of troubleshooting your issues.

## First Steps

When a wild error appears, the very first step you should take is to check the log in `storage/logs`, in files like
`laravel-2026-12-14.log`. More often than not, it gives you a lot of details and hints on what went wrong.
This is so important that it is worth repeating:

:::danger Always check the log
If you receive an error, the first step is to take a look at the log in `storage/logs`.
:::

Next, look at the browser console for any JavaScript errors.
While you're at it, check the network tab for any failed requests and try disabling the network cache.

### Run Koel Doctor

Koel comes with a `doctor` command that checks your setup for common issues. Run it from Koel's folder, **as the
user that runs Koel**:

```bash
./koel koel:doctor
```

It checks settings left from v10, folders and their permissions, the database, the storage, search, FFmpeg, the
services you set up, mail, the scheduler, the queue worker and recently failed jobs, and gives you a report.

If you're still stuck, check below for a couple of common issues and their solutions.

## Common Issues

::: details Koel is stuck at the loading screen after a fresh installation
If Koel isn't getting past the loading screen, but there's no error in the console, there might be a cache issue.
Try clearing your browser's cache. A neat trick is to open the DevTools panel, go to the Network tab, tick the
"Disable cache" checkbox, and refresh Koel with DevTools open.
:::

::: details You run into a permission issue
Make sure the user that runs Koel can _recursively_ read and write Koel's `storage` folder, and read your media
folder. Also, run every command as that same user, **never** as `root`, as commands might create files that Koel must
be able to change later.
:::

::: details You receive an "Unknown error" when scanning using the web interface
Try scanning from the command line with `./koel koel:scan`. Most of the time, you should receive a more detailed,
easier to debug, message.
See also: [Music Discovery](usage/music-discovery).
:::

::: details Live updates, the remote controller or Listen Together don't work behind a reverse proxy
Make sure your proxy doesn't buffer or compress `/api/events`. For nginx, that means `proxy_http_version 1.1;` and
`gzip off;` for that path. See [Reverse Proxy](guide/getting-started#reverse-proxy).
:::

::: details You receive a `Multiple licenses found` warning when running `koel:license:status` command
Koel Plus only requires one license key. If it detects more than one key in the database, the warning will be issued.
Most of the time this shouldn't cause any problem, but if you're experiencing issues, run
`./koel koel:license:deactivate` first, then empty the `licenses` table and activate your license key again.
:::

::: details You've reinstalled or moved Koel to another server and receive a Koel Plus license error
This typically comes from the fact that Koel Plus supports only one installation per license key. To fix the issue,
you can either [deactivate](plus/purchase-activation.md#deactivation) the license on the old installation first, or email me for support.
:::

::: details Passkeys fail with "can't be added from this address" or "can't be used from this address"
Passkeys are tied to the domain in your `APP_URL`. They work at that domain and its subdomains, on any port. Set
`APP_URL` to the domain people open Koel at (e.g. `APP_URL=https://music.example.com`), then restart Koel. If you open Koel at several subdomains, set
[`PASSKEYS_DOMAIN`](environment-variables.md#passkeys). Behind a reverse proxy, make sure
[`TRUSTED_PROXIES`](environment-variables.md#server) covers the proxy.
Passkeys also don't work when Koel is opened by IP address (like `192.168.1.10`). Use a host name instead.
:::

## Reinstalling Koel

In the worst case scenario, you can always reinstall Koel. Although Koel doesn't provide a built-in way to reinstall
itself, you can do so manually by following these steps:

1. Stop Koel's server, worker and watcher, then back up your database
2. Have you backed up your database yet?
3. No, seriously, make sure you have a backup of your database
4. <PlusBadge /> [Deactivate](plus/purchase-activation.md#deactivation) your Koel Plus license
5. Back up `.env` and your images folder: `storage/app/public/images`, or `public/<IMAGE_STORAGE_DIR>` if you set one.
   This is where your album art, artist images, user avatars, etc. are stored.
6. Delete or empty Koel's folder
7. Follow the [installation guide](guide/getting-started#installation) up to and including `koel:init`, but don't start
   Koel yet. Until your data is back, the fresh install has the default admin account.
8. Restore your database, `.env` and images folder. If Koel's folder changed, update your service files to match.
   Then start Koel
9. <PlusBadge /> [Reactivate](plus/purchase-activation.md#activation) your Koel Plus license

By now you should have a fresh Koel installation with all your data intact and hopefully without the issue you were
facing.

## Ask for Help

If you're still stuck, the [issue page](https://github.com/koel/koel/issues) on GitHub is a good place to ask for help.
Remember to be civil and patient.
