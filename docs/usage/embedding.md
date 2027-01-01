---
description: Embedding songs, playlists, albums, artists, and favorites on other sites, with layout and theme options.
---

# Embedding

Koel supports embedding songs, playlists (including smart playlists), albums, and artists. To create a new embed,
right-click on the song/playlist/album/artist to bring up the context menu and select "Embed…". The Create Embed dialog
will appear.

You can embed your favorites too: on the Favorites screen, open the menu and select "Embed…".

If you'd rather not have embeds at all, set [`EMBED_ENABLED=false`](../environment-variables#features) to turn them off.

<img alt="Create Embed dialog" src="../assets/img/interface/create-embed-dialog.avif" style="width: 100%; max-width: 652px;"/>

Here you can pick the layout of the embed: either showing both the banner and the tracklist or showing only the banner.
Users with a [Koel Plus](/plus/what-is-koel-plus) <PlusBadge /> license can additionally choose a theme and toggle the
Preview mode, which plays a 30-second sample instead of the full song.

<img alt="Create Embed dialog in Koel Plus" src="../assets/img/interface/create-embed-dialog-plus.avif" style="width: 100%; max-width: 652px;"/>

Once you're happy with the embed, click the "Copy Code" button to copy the embed code to your clipboard. Now you can
paste it anywhere you want, e.g., in a blog post, and visitors will see the embed and be able to play the included
song(s) without having to log in.

:::tip Previews <PlusBadge />
By default, Preview mode still sends the full song and stops playback after 30 seconds. To send only a 30-second clip,
set `PREVIEWS_ON_SCAN=true` in your `.env` file. Koel then makes a clip of each song as it's scanned or uploaded. For
songs already in your library, run [`koel:create-song-previews`](../cli-commands#koel-create-song-previews) once.
Clips are made in the background, and a song without one yet is sent in full.
:::

:::warning Legal Notice
Embedded songs are available publicly by nature, so make sure you have the rights to distribute them.
Koel is not responsible for any copyright issues.
:::

:::info Embeds and other pages
Koel lets other sites frame its embeds, and no other page. If a reverse proxy in front of Koel adds its own
`X-Frame-Options` header, make sure it leaves `/embed/` out, or your embeds won't show up anywhere. If you're not
familiar with the concept, read more about it
[here](https://developer.mozilla.org/en-US/docs/Web/HTTP/Headers/X-Frame-Options).
:::
