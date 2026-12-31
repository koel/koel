---
description: Setting up MusicBrainz, Last.fm, ListenBrainz, Spotify, and YouTube integrations for metadata, artwork, and scrobbling.
---

# Service Integrations

Koel works with MusicBrainz, Last.fm, ListenBrainz, Spotify, and YouTube.

:::tip Note
With Last.fm set up, Koel gets artist and album information from Last.fm; otherwise, from MusicBrainz/Wikipedia. It
prefers the Cover Art Archive for album covers and Wikidata for artist images. Spotify is used for images only when
those have none.
:::

## MusicBrainz (+Wikipedia)

Koel uses [MusicBrainz](https://musicbrainz.org/), with Wikipedia, for artist and album information, artist images, and
album covers. It's on by default. To turn it off, set `USE_MUSICBRAINZ` to `false` in `.env`.

Album covers come from the [Cover Art Archive](https://coverartarchive.org/), found by the album's MusicBrainz
identifier. Albums without one are skipped, so on an existing library run
[`koel:fetch-mbids`](./cli-commands.md#koel-fetch-mbids) before
[`koel:fetch-artwork`](./cli-commands.md#koel-fetch-artwork).

Artist images come from [Wikidata](https://www.wikidata.org/), found by the artist's MusicBrainz identifier.

An album with no release year in its tags gets the year MusicBrainz says it was first released. A year from the tags is
never replaced.

MusicBrainz [allows](https://musicbrainz.org/doc/MusicBrainz_API/Rate_Limiting) one request per second, and Koel keeps
to that across everything it runs at once. Koel keeps each lookup in the database, so each artist or album is looked up
only once, and `cache:clear` doesn't remove them. When MusicBrainz is busy, the information shows up on a later visit,
or in the background with a [queue worker](./guide/getting-started#running-koel-as-a-service).

`MUSICBRAINZ_USER_AGENT` sets the user agent Koel sends. It defaults to one made from `APP_NAME`, Koel's version, and
`APP_URL`.

## Last.fm

Last.fm provides artist and album information, and scrobbling. To set it up:

1. [Create a Last.fm API account](https://www.last.fm/api/account/create). Set **Callback URL** to
   `https://<koel-host>/api/lastfm/callback` (it isn't used).
2. Set `LASTFM_API_KEY` and `LASTFM_API_SECRET` in `.env` to its credentials. Koel then gets information from Last.fm.
3. For scrobbling, each user opens `https://<koel-host>/profile` and clicks **Connect** under **Last.fm Integration**,
   with their own Last.fm account.

Koel keeps the information it gets from Last.fm in the database for a month before asking again.

## ListenBrainz

[ListenBrainz](https://listenbrainz.org) is an open-source alternative to Last.fm, run by the MetaBrainz Foundation,
that releases listening history into the public domain. Koel can submit listens there, alone or with Last.fm.

Each user connects their own account, with no setup on the server:

1. Open `https://<koel-host>/profile` and find **ListenBrainz Integration**.
2. Paste the user token from the [ListenBrainz settings](https://listenbrainz.org/settings/) and click **Connect**.

For a self-hosted ListenBrainz server, set `LISTENBRAINZ_API_ENDPOINT` in `.env`.

## Spotify

:::warning Spotify API Access
Since early 2026, Spotify's Web API
[requires a Premium subscription](https://developer.spotify.com/blog/2026-02-06-update-on-developer-access-and-platform-security)
for new developer apps. Without one, use MusicBrainz and Last.fm for artwork and metadata.
:::

Spotify provides album covers and artist images. To set it up:

1. Register for a developer account and create an app in the [Spotify dashboard](https://developer.spotify.com/dashboard/).
2. Set `SPOTIFY_CLIENT_ID` and `SPOTIFY_CLIENT_SECRET` in `.env` to the app's credentials.

## YouTube

With YouTube, Koel shows videos related to the playing song in the sidebar. To set it up, get a YouTube API key:

1. [Create a new Google Project](https://console.developers.google.com/).
2. In the project's Dashboard, click **ENABLE API** and enable **YouTube Data API v3**.
3. In the project's Credentials, click **Create credentials** → **API Key** → **Server key**.

Enter the key under **Settings → Services → YouTube**, or set `YOUTUBE_API_KEY` in `.env`. The key in Settings wins.

:::tip Limitations
YouTube is always off on mobile, due to OS restrictions. The videos use YouTube's own controls: Koel's equalizer,
volume, seeker, play/pause buttons, and the like don't affect them.
:::
