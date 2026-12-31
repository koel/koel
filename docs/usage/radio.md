---
description: Adding and streaming internet radio stations in Koel, and playing playlists, favorites, genres, artists, and the whole library as radio stations of your own.
---

# Radio

Click "Radio" in the sidebar to open the "Radio Stations" screen. It lists the stations you added and those other
users made public. Favorite any station, and edit or delete your own.

![Radio Stations screen](../assets/img/interface/radio-stations.avif)

::: info Information
A station's URL must be a radio stream, with a content type of `audio/*`. Koel rejects other URLs.
:::

## Streaming Radio Stations

Click the play button to start a station. Volume, the equalizer, and the [visualizer](./visualizers) work as for songs.
The differences:

* Stations don't use the queue, so there are no next, previous, repeat, or shuffle controls.
* Radio streams can't be seeked.
* Stations can't be added to playlists.
* Controls that don't apply, such as the side sheet (artist, albums, lyrics, etc.), are hidden.
* With [ICY metadata](https://liquidsoap.readthedocs.io/en/stable/content/icy_metadata.html), the footer shows the
  current song.
* Koel doesn't remember a playing station. On reopening, it goes back to the queued songs (or podcast episodes). The
  same goes for the [mobile apps](../mobile-apps.md), which don't support radio stations yet.

## Playlist Radio

A playlist can also play as a radio station, with a link that VLC, car stereos, and radio apps can tune in to, with no
login.

To start a station, click the radio button next to **Play** on a playlist's screen, or choose **Share → Broadcast as
Radio** from its menu. Koel copies the station's link. While the station is on air, a light runs around the button's
border. Click it again to copy the link once more or to stop the station. Stopping it cuts off the link.

These can play as a station too, from the same button or the screen's menu:

* **Favorites**, from the Favorites screen. Liked and unliked songs join or leave the station on its next loop.
* **A genre or an artist**, from its screen. Each user has their own station for it, with the songs they can see and
  haven't [hidden](./web-interface#hiding-songs).
* **The whole library**, from the All Songs screen. Each user has one, with every song they can see and haven't
  hidden. New songs join it on its next loop.

A station works like a real radio:

* Everyone hears the same song at the same moment, and players show what's on.
* Each loop plays the songs in a new shuffled order and picks up changes, such as to a
  [smart playlist](./playlists).
* It uses no CPU while nobody listens.

Playlist radio needs [FFmpeg](./ffmpeg) with the `libmp3lame` encoder, which most builds include. Behind a reverse
proxy, don't buffer or compress the stations' links (`/radio/…/stream.mp3`).
