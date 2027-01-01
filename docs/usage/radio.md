---
description: Adding and streaming internet radio stations in Koel, and playing playlists, favorites, genres, artists, and the whole library as radio stations of your own.
---

# Radio

You can also add and listen to radio stations with Koel.
The Radio Stations screen lists the available radio stations: those you have added and those made public by other
users. You can mark radio stations as favorites, and edit or delete the stations you own.

![Radio Stations screen](../assets/img/interface/radio-stations.avif)

::: info Information
When adding or editing a radio station, Koel checks the URL to make sure it's a valid radio stream, i.e., it must have
a content type of `audio/*`. Koel rejects the URL if that's not the case.
:::

## Streaming Radio Stations

Streaming radio stations is not much different from streaming songs: you basically click the play button to start
listening. Most of the interface elements you are familiar with, such as volume control, equalizer, and
[visualizer](./visualizers), work the same way. However, there are a couple of differences:

* Radio stations do not use a queue, and therefore there are no next or previous buttons. Repeat and shuffle modes are
  also not available.
* You cannot rewind, fast-forward, or seek a radio stream.
* You cannot add radio stations to playlists.
* Inapplicable interface elements such as the side sheet (artist, albums, lyrics, etc.) are hidden.
* If the radio stream supports [ICY metadata](https://liquidsoap.readthedocs.io/en/stable/content/icy_metadata.html),
  Koel displays the currently playing song name in the player.
* As of now, Koel doesn't keep the "state" of radio stations. This means when you open Koel again, it reverts to the
  queued songs (or podcast episodes). This limitation applies to both the web interface and the
  [mobile apps](../mobile-apps.md) (which don't support radio stations yet).

## Playlist Radio

Your playlists can be radio stations too! A playlist station gets a link that VLC, car stereos, and radio apps can tune
in to, with no login needed.

To start a station, use <InterfaceIcon :src="radioIcon" /> **Broadcast as Radio** on a playlist's screen, or choose
**Share → Broadcast as Radio** from its menu. Koel copies the station's link for you. While the station is on air, use
<InterfaceIcon :src="radioIcon" /> **On Air** to copy the link once more or to stop the station. Stopping it cuts off
the link.

You can also play these as a station, from their screens:

* **Favorites**, from the Favorites screen. Songs you like or unlike join or leave the station on its next loop.
* **A genre or an artist**, from its screen. Each user has their own station for it, with the songs they can see and
  haven't [hidden](./web-interface#hiding-songs).
* **The whole library**, from the All Songs screen. Each user has one, with every song they can see and haven't
  hidden. New songs join it on its next loop.

A station works just like a real radio:

* Everyone hears the same song at the same moment, and players show what's on.
* Each loop plays the songs in a new shuffled order and picks up changes, such as to a
  [smart playlist](./playlists).
* It uses no CPU while nobody listens.

Playlist radio needs [FFmpeg](./ffmpeg) with the `libmp3lame` encoder, which most builds include. If you run Koel
behind a reverse proxy, make sure the proxy doesn't buffer or compress the stations' links (`/radio/…/stream.mp3`).

<script lang="ts" setup>
import radioIcon from '../assets/icons/radio.svg'
</script>
