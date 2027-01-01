---
outline: [ 2, 2 ]
description: Common Koel issues and their fixes, where to find the log, the doctor command, reinstalling, and where to get help.
---

# Troubleshooting

While Koel strives to be as user-friendly and bug-free as possible, things can still go wrong.
Don't panic! This page will guide you through the process of troubleshooting your issues.

## First Steps

When a wild error appears, the very first step is to check the log in `storage/logs`. More often than not, it has a
lot of details and hints on what went wrong. This is so important that it's worth repeating:

:::danger Always check the log
If you get an error, the first step is to take a look at the log in `storage/logs`.
:::

Next, look at the browser console for any JavaScript errors. While you're at it, check the network tab for any failed
requests and try disabling the network cache.

### Run Koel Doctor

Koel comes with a `doctor` command that checks your setup for common issues. Run it in Koel's folder, **as the user
that runs Koel**:

```bash
./koel koel:doctor
```

It checks your environment and configuration (folder permissions, storage, the database, and the like) and gives you a
report. If you're still stuck, check below for a couple of common issues and their fixes.

## Common Issues

::: details Koel is stuck at the loading screen after a fresh installation
If Koel doesn't get past the loading screen, but there's no error in the console, there might be a cache issue. Try
clearing your browser's cache. A neat trick is to open DevTools, go to the Network tab, tick **Disable cache**, and
reload Koel with DevTools open.
:::

::: details You run into a permission issue
Make sure the user that runs Koel can _recursively_ read and write Koel's `storage` folder, and read your media folder.
Also, remember to run every command as that same user, **never** as `root`, as these commands might create files Koel
must have access to.
:::

::: details You get an "Unknown error" when scanning from the web interface
Try scanning from the command line with `./koel koel:scan`. Most of the time, you'll get a more detailed message
that's easier to debug. See also: [Music Discovery](usage/music-discovery).
:::

::: details Live updates, the remote controller, or Listen Together don't work behind a reverse proxy
Make sure the proxy doesn't buffer or compress `/api/events`. For nginx, set `proxy_http_version 1.1;` and `gzip off;`
for that path. See [Reverse Proxy](guide/getting-started#reverse-proxy), [Remote Controller](usage/remote-controller),
and [Listen Together](plus/listen-together).
:::

::: details You get a `Multiple licenses found` warning when running `koel:license:status`
[Koel Plus](plus/what-is-koel-plus) only needs one license key, and warns when it finds more than one in the database.
Most of the time this shouldn't cause any problem, but if you're running into issues, run
`./koel koel:license:deactivate` first, then empty the `licenses` table and activate your license key again.
:::

::: details You've moved Koel to another server and get a Koel Plus license error
This usually happens because [Koel Plus](plus/what-is-koel-plus) supports only one installation per license key. To fix
it, [deactivate](plus/purchase-activation.md#deactivation) the license on the old installation, or email me for support.
:::

::: details Passkeys fail with "can't be added from this address" or "can't be used from this address"
[Passkeys](usage/passkeys) are tied to the domain in your `APP_URL`. They work at that domain and its subdomains, on any
port. Set `APP_URL` to the domain people open Koel at (e.g. `APP_URL=https://music.example.com`), then restart Koel. If
Koel is opened at several subdomains, set [`PASSKEYS_DOMAIN`](environment-variables.md#passkeys). Behind a reverse
proxy, make sure [`TRUSTED_PROXIES`](environment-variables.md#server) covers the proxy. Passkeys also don't work when
Koel is opened by IP address (like `192.168.1.10`). Use a host name instead.
:::

## Reinstalling Koel

In the worst case scenario, you can always reinstall Koel. Although Koel doesn't provide a built-in way to reinstall
itself, you can do so manually by following the [upgrade steps](guide/getting-started#upgrade) with the same version.
`.env`, `database/`, and `storage/` are kept.

## Ask for Help

If you're still stuck, the [issue page](https://github.com/koel/koel/issues) on GitHub is a good place to ask for help.
Remember to be civil and patient.
