---
description: Using Koel's remote controller to control a desktop instance from a phone, with live updates that need no setup.
---

# Remote Controller

Koel's remote controller controls a desktop instance from another device, such as a phone.

## Configuration

The remote controller needs no setup. Behind a reverse proxy, make sure the proxy doesn't buffer or compress
`/api/events`. See [Reverse Proxy](../guide/getting-started#reverse-proxy).

To turn live updates and the remote controller off, set `BROADCAST_CONNECTION=discard` in `.env`.

## Usage

Open `https://<your-koel-domain>/remote`.

:::tip
Pin it to the phone's home screen for quick access.
:::

The remote controller looks for an active Koel instance and connects to it. It controls playback and volume, and likes
or unlikes the current song.

<img loading="lazy" src="../assets/img/remote.webp" alt="Remote controller" class="rounded-3xl" style="width: 375px" />
