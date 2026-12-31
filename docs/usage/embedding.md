---
description: Embedding songs, playlists, albums, artists, and favorites on other sites, with layout and theme options.
---

# Embedding

Songs, playlists (smart ones included), albums, and artists can be embedded on other sites. Right-click one and select
"Embed…" to open the Create Embed dialog. For favorites, click "More Actions" (⋯) on the Favorites screen and select
"Embed…". [`EMBED_ENABLED=false`](../environment-variables#features) turns embeds off.

<img alt="Create Embed dialog" src="../assets/img/interface/create-embed-dialog.avif" style="width: 100%; max-width: 650px;"/>

Pick a layout: the banner and the tracklist, or the banner only. With [Koel Plus](/plus/what-is-koel-plus)
<PlusBadge />, also pick a theme and turn on Preview mode, which plays a 30-second sample instead of the full song.

<img alt="Create Embed dialog in Koel Plus" src="../assets/img/interface/create-embed-dialog-plus.avif" style="width: 100%; max-width: 650px;"/>

Click "Copy Code" and paste the code anywhere, such as a blog post. Visitors play the songs without logging in.

:::tip Previews <PlusBadge />
Preview mode sends the full song and stops after 30 seconds. To send only a 30-second clip, set `PREVIEWS_ON_SCAN=true`
in `.env`: Koel then makes a clip of each song as it's scanned or uploaded. For songs already in the library, run
[`koel:create-song-previews`](../cli-commands#koel-create-song-previews) once. Clips are made in the background, and a
song without one yet is sent in full.
:::

:::warning Legal Notice
Embedded songs are public, so make sure you have the rights to distribute them. Koel is not responsible for any
copyright issues.
:::

:::info Embeds and other pages
Koel lets other sites frame its embeds, and no other page. If a reverse proxy in front of Koel adds its own
`X-Frame-Options` header, make sure it leaves `/embed/` out.
:::
