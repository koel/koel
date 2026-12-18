---
description: Embedding tracks, playlists, albums, artists, and favorites via iframe with layout and theme options.
---

# Embedding

Koel supports embedding tracks, playlists (including smart playlists), albums, and artists. To create a new embed,
right-click on the track/playlist/album/artist to bring up the context menu and select "Embed…". The Create Embed dialog
will appear. `EMBED_ENABLED=false` in `.env` turns embeds off.

You can embed your favorites too: on the Favorites screen, click the "More Actions" (⋯) button and select "Embed…".

<img alt="Create Embed dialog" src="../assets/img/interface/create-embed-dialog.avif" style="width: 100%; max-width: 650px;"/>

Here you can pick the layout of the embed: either showing both the banner and the tracklist or showing only the banner.
Users with a [Koel Plus](/plus/what-is-koel-plus) <PlusBadge /> license can additionally choose a theme and toggle the
Preview mode, which plays a 30-second sample instead of the full track.

<img alt="Create Embed dialog in Koel Plus" src="../assets/img/interface/create-embed-dialog-plus.avif" style="width: 100%; max-width: 650px;"/>

Once you're happy with the embed, click the "Copy Code" button to copy the embed code to your clipboard. Now you can
paste it anywhere you want, e.g., in a blog post, and visitors will see the embed and be able to play the included
track(s) without having to log in.

:::tip Previews <PlusBadge />
By default, Preview mode still sends the full song and stops playback after 30 seconds. To send only a 30-second clip,
set `PREVIEWS_ON_SCAN=true` in your `.env` file. Koel then makes a clip of each song as it's scanned or uploaded. For
songs already in your library, run [`koel:create-song-previews`](../cli-commands#koel-create-song-previews) once.
The clips are made in the background, and a song whose clip isn't ready yet is still sent in full.
:::

:::warning Legal Notice
Embedded tracks are available publicly by nature, so make sure you have the rights to distribute them.
Koel is not responsible for any copyright issues.
:::

:::info Embeds and other pages
Koel lets other sites show its embeds in a frame, and keeps them from framing any other page. If a reverse proxy in
front of Koel adds its own `X-Frame-Options` header, make sure it leaves `/embed/` out.
:::
