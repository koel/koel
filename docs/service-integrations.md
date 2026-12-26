---
description: Setting up MusicBrainz, Last.fm, ListenBrainz, Sonosphere, Spotify, and YouTube integrations for metadata, artwork, and scrobbling.
---

# Service Integrations

To further enhance your music experience, Koel supports several 3rd-party service integrations: MusicBrainz, Last.fm,
ListenBrainz, Sonosphere, Spotify, and YouTube.

:::tip Note
With Last.fm set up, Koel gets artist and album information from Last.fm; otherwise, from MusicBrainz/Wikipedia. It
prefers the Cover Art Archive for album covers and Wikidata for artist images. Spotify is used for images only when
those have none.
:::

## MusicBrainz (+Wikipedia)

[MusicBrainz](https://musicbrainz.org/) is a community-maintained open music encyclopedia that collects music metadata
and makes it available to the public. Koel uses MusicBrainz (with cross-reference to Wikipedia) to retrieve artist and
album information, and to find artist images and album covers.

Album covers come from the [Cover Art Archive](https://coverartarchive.org/), which MusicBrainz runs together with the
Internet Archive. Koel finds the cover by the album's MusicBrainz identifier and prefers it over Spotify. Albums without
an identifier are skipped, so on an existing library run
[`koel:fetch-mbids`](./cli-commands.md#koel-fetch-mbids) before
[`koel:fetch-artwork`](./cli-commands.md#koel-fetch-artwork).

Artist images come from [Wikidata](https://www.wikidata.org/), found by the artist's MusicBrainz identifier, and are
also preferred over Spotify.

If an album has no release year in its tags, Koel fills it in with the year the album was first released, according to
MusicBrainz. A year from your tags is never replaced.

You don't have anything to do to enable this integration, as it is enabled by default. However, you can disable it by
explicitly setting `USE_MUSICBRAINZ` to `false` in `.env`.

Do note that MusicBrainz [rate-limits](https://musicbrainz.org/doc/MusicBrainz_API/Rate_Limiting) its API to one
request per second. Koel keeps to that across everything it runs at once (web requests, queue workers and commands),
and keeps what it retrieves in the database, so each artist or album is looked up only once and `cache:clear` does not
throw the lookups away. When MusicBrainz is busy, the information shows up on a later visit, or in the background if
you run a [queue worker](https://laravel.com/docs/queues#running-the-queue-worker). Koel also uses a conformed user agent, which you can customize via the
`MUSICBRAINZ_USER_AGENT` variable in `.env`. The default user agent is `Koel/<current-version> (<app-url>)`.

## Last.fm

Connecting Koel to Last.fm will instruct Koel to retrieve artist and album information from Last.fm as well as support
scrobbling. To enable the connection:

1. [Create a Last.fm API account](https://www.last.fm/api/account/create). In the **Callback URL** field, fill in `https://<your-koel-host>/api/lastfm/callback` (though this is not used).
2. Populate the two variables `LASTFM_API_KEY` and `LASTFM_API_SECRET` in `.env` with the credentials grabbed from step 1. This enables Koel to retrieve media information from Last.fm.
3. To enable scrobbling, go to `https://<your-koel-host>/#/profile` and click the **Connect** button under Last.fm Integration. This connection is per-user, i.e. each user can connect their own Last.fm account.

Koel keeps the artist and album information it gets from Last.fm in the database for a month before asking again.

## ListenBrainz

[ListenBrainz](https://listenbrainz.org) is an open-source alternative to Last.fm, run by the MetaBrainz Foundation.
Your listening history is released into the public domain instead of being locked away. Koel can submit your listens
there, on its own or alongside Last.fm.

No server-side setup is needed — each user connects their own account:

1. Go to `https://<your-koel-host>/#/profile` and find **ListenBrainz Integration**.
2. Paste the user token from your [ListenBrainz settings](https://listenbrainz.org/settings/) and click **Connect**.

If you run your own ListenBrainz server, point Koel at it with the `LISTENBRAINZ_API_ENDPOINT` variable in `.env`.

## Sonosphere

[Sonosphere](https://sonosphere.fm) is a scrobbling service and music community. Koel can submit your listens there,
on its own or alongside Last.fm and ListenBrainz.

No server-side setup is needed — each user connects their own account:

1. Go to `https://<your-koel-host>/#/profile` and find **Sonosphere Integration**.
2. Create a ListenBrainz token under [Settings > Applications](https://sonosphere.fm/settings/applications), paste it
   into Koel, and click **Connect**.

## Spotify

:::warning Spotify API Access
As of early 2026, Spotify's Web API [requires a Premium subscription](https://developer.spotify.com/blog/2026-02-06-update-on-developer-access-and-platform-security) for new developer apps. If you don't have one, you can still use MusicBrainz and Last.fm for artwork and metadata.
:::

Integration with Spotify allows Koel to fetch more metadata like album arts and artist images. To enable the integration:

1. Register for a developer account and create an app in [Spotify dashboard](https://developer.spotify.com/dashboard/)
2. Populate `SPOTIFY_CLIENT_ID` and `SPOTIFY_CLIENT_SECRET` in `.env` with the credentials from step 1.

## YouTube

With YouTube integration, whenever a song is played, Koel will search YouTube for related videos and display them in
the sidebar for you to watch without leaving Koel. All you need is a YouTube API key:

1. [Create a new Google Project](https://console.developers.google.com/)
2. From the project's Dashboard, click “ENABLE API” and make sure “YouTube Data API v3” is enabled
3. From the project's Credentials, click Create credentials → API Key → Server key

Then enter the key under Settings → Services → YouTube, or set it as `YOUTUBE_API_KEY` in `.env`. A key entered in
Settings takes precedence.

:::tip Limitations
YouTube integration is always disabled on mobile due to OS restrictions. Also, you interact with the videos via YouTube
controls. Koel's equalizer, volume, seeker, play/pause buttons, etc., doesn't have an effect on the videos.
:::
