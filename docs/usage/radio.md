---
description: Adding and streaming internet radio stations in Koel, and playing playlists, favorites, genres, artists and the whole library as radio stations of your own.
---

# Radio

You can also add and listen to radio stations with Koel.
To manage radio stations, click on the "Radio" link from the sidebar to go to the "Radio Stations" page.
Here you will find the list of available radio stations — those you have added and those made public by other users.
You can mark radio stations as favorites and edit or delete the stations you own.

![Radio Stations screen](../assets/img/interface/radio-stations.avif)

::: info Information
When adding or editing a radio station, Koel checks the URL to ensure it is a valid radio stream,
i.e., it must have a content type of `audio/*`. An error will be thrown if it's not the case.
:::

## Streaming Radio Stations

Streaming radio stations is not much different from streaming songs: You basically click the play button to start listening.
Most of the interface elements you are familiar with, such as volume control, equalizer, and visualizer, work the same way.
However, there are a couple of differences:

* Radio stations do not use a queue, and therefore there are no next or previous buttons. Repeat and shuffle modes are also not available.
* You cannot rewind, fast-forward, or seek a radio stream.
* You cannot add radio stations to playlists.
* Inapplicable interface elements such as the side sheet (artist, albums, lyrics, etc.) will be hidden.
* If the radio stream supports [ICY metadata](https://liquidsoap.readthedocs.io/en/stable/content/icy_metadata.html), Koel will display the currently playing song name in the footer.
* As of current, Koel doesn't maintain the "state" of radio stations. This means when you open Koel again, it will revert to the queued songs (or podcast episodes).
  This limitation applies to both the web interface and the [mobile apps](../mobile-apps.md) (which don't support radio stations yet).

## Playlist Radio

Koel can also be a radio station itself: a playlist can play as one, with a link that VLC, car stereos and radio apps
can tune in to, with no login.

To start a station, click the radio button next to **Play** on a playlist's screen, or choose **Share → Broadcast as
Radio** from its menu. Koel copies the station's link. While the station is on air, a light runs around the button's
border. Click it again to copy the link once more or to stop the station. Stopping it cuts off the link.

Besides playlists, these can play as a station too, from the same button or the screen's menu:

* **Favorites**, from the Favorites screen. Songs you like or unlike join or leave the station on its next loop.
* **A genre or an artist**, from its screen. Each user has their own station for it, with the songs they can see and
  haven't hidden.
* **The whole library**, from the All Songs screen. Each user has one, with every song they can see and haven't
  hidden. New songs join it on its next loop.

A station works like a real radio:

* Everyone hears the same song at the same moment, and players show what's on.
* On each loop, the songs play in a new shuffled order, and changes, such as to a smart playlist, are picked up.
* It uses no CPU while nobody listens.

Playlist radio needs [FFmpeg](./ffmpeg) with the `libmp3lame` encoder, which most builds include. Behind a reverse
proxy, don't buffer or compress the stations' links (`/radio/…/stream.mp3`).
