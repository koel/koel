---
description: How Koel fetches artist and album art from Spotify, Last.fm, and MusicBrainz, plus custom images, descriptions, and merging duplicate artists or albums.
---

# Artist, Album, and Playlist Arts

With [integrations](../service-integrations) set up, Koel fetches artist images and album arts from Spotify, Last.fm, or
MusicBrainz/Wikipedia when a song plays. To fetch the missing ones at once, run
[`koel:fetch-artwork`](../cli-commands.md#koel-fetch-artwork).

To upload a custom image, open the artist's, album's, or playlist's edit form. Images over 10,000 pixels wide or tall
are refused.

An artist or album without an image gets the Koel bird logo. A playlist gets a stack of its songs' covers.

## Descriptions

With an integration set up, an artist's or album's Information tab shows a description found online. To write one,
open the edit form and switch to the Description tab. It replaces the online text until changed. Leave it empty to use
the online text.

## Merging Duplicates

Renaming an artist or album to an existing name asks whether to merge the two. On yes, songs, albums, favorites, and
ratings move to the existing one, which keeps its own image or cover, and the renamed one is removed. Albums with the
same name under two merged artists are merged too.
