---
description: Using Koel's remote controller to control a desktop instance from a phone.
---

# Remote Controller

Koel has a built-in remote controller that lets you control a desktop instance from another device, such as your
phone.

You can access the remote controller by visiting `https://<your-koel-domain>/remote`.

:::tip
You can pin the remote controller to your phone's home screen for quick access.
:::

The remote controller will scan for an active Koel instance. If found, it will connect to it and allow you to control
the playback as well as like/unlike the current song and adjust the volume.

<img loading="lazy" src="../assets/img/remote.webp" alt="Remote controller" class="rounded-3xl" style="width: 375px" />

If you run Koel behind a reverse proxy, make sure the proxy doesn't buffer or compress `/api/events`. See
[Reverse Proxy](../guide/getting-started#reverse-proxy).
