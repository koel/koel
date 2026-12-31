---
description: Connecting Subsonic-compatible apps to your Koel library with your personal API key.
---

# Subsonic Clients

Koel speaks the [Subsonic / OpenSubsonic API](https://opensubsonic.netlify.app/), so any Subsonic-compatible app can
stream from a Koel library.

<CaptionedImage :src="feishin" alt="Feishin playing music from a Koel library">Feishin streaming a Koel library over the Subsonic API</CaptionedImage>

## Get Your API Key

1. Open [Settings](./profile-preferences#subsonic-api-key).
2. Switch to the **Subsonic** tab.
3. Reveal or copy the key.

Each account gets a key when it's created. It stays the same until regenerated.

## Connect a Client

In the Subsonic client, set the server URL to Koel's URL, the same one used in the browser, and enter:

* **Username**: the Koel email address
* **Password** (or **API key**, if the client offers it): the Subsonic API key, **not** the Koel password

## Compatible Clients

Any Subsonic or OpenSubsonic client works, such as:

* [Feishin](https://github.com/jeffvli/feishin): macOS, Windows, Linux
* [Amperfy](https://github.com/BLeeEZ/amperfy): macOS, iOS, iPadOS
* [Symfonium](https://symfonium.app/): Android
* [Tempo](https://github.com/CappielloAntonio/tempo): Android
* [substreamer](https://substreamer.org/): iOS, Android, Web
* [play:Sub](https://michaelsapps.dk/playsubapp/): iOS

## AudioMuse-AI

[AudioMuse-AI](https://github.com/NeptuneHub/AudioMuse-AI) makes playlists from how songs sound. To connect it:

1. In AudioMuse-AI's setup, pick **OpenSubsonic** as the media server.
2. Enter Koel's URL.
3. Enter the Koel email as the user and the Subsonic API key as the password. With the API key option, enter just the
   key.

Its playlists show up in Koel.

::: tip
AudioMuse-AI's connection test may warn that no file paths are returned. Koel doesn't share file paths with Subsonic
clients.
:::

## Regenerate Your Key

In the same Subsonic tab, click **Regenerate Key** and confirm.

::: warning
The old key stops working right away. Update every client that uses it.
:::

## What Koel Supports

Browsing, streaming, search, playlists, favorites, ratings, internet radio stations, podcasts, lyrics, and play-queue
sync. Sharing, bookmarks, and chat aren't supported.

* Emptying a playlist's comment in a Subsonic app empties its description in Koel.
* Repeated wrong sign-ins from Subsonic clients are limited.
* Responses are compressed for apps that accept it.

<script lang="ts" setup>
import feishin from '../assets/img/interface/feishin.avif'
</script>
