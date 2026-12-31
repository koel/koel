---
description: Creating standard and smart playlists, organizing with nested folders, and managing collaborative playlists in Koel.
---

# Creating and Managing Playlists

Click the <InterfaceIcon :src="plusIcon" alt="Add" /> button next to "Playlists" in the navigation bar, and choose:

* "New Playlist…" for a standard playlist
* "New Smart Playlist…" for a smart playlist
* "New Folder…" for a playlist folder

A **standard playlist** or **playlist folder** needs only a name. Then:

* Drag songs into a standard playlist to add them.
* Drag playlists into or out of folders.

## Organizing Playlist Folders

To create a folder inside another, open the parent folder's context menu and choose **Add** > **New Folder…**.

Drag a folder onto another folder to move it there, or to the root of the Playlists list to move it to the top level.

To rename or move a folder without dragging, open its context menu, choose **Edit…**, change the name or the
**Parent Folder**, and save. **Root** is the top level.

To remove a folder, open its context menu, choose **Delete**, and confirm.

::: info Deleting a folder
Deleting a folder keeps its contents. Playlists directly inside it become unfiled, and its subfolders move to the top
level with their contents unchanged.
:::

A **smart playlist** holds the songs that match its criteria, and updates itself. With these criteria:

<img loading="lazy" src="../assets/img/new-smart-playlist.avif" alt="Smart playlist" style="max-width: 560px" />

the playlist includes:

* all songs by Marrow Tide, and
* songs by Lumen Harbor that the current user played more than 10 times

and picks up to 25 of them at random.

Criteria can be combined in any way.

**Rating**, **Favorite**, **Playlist**, and **Tag** are personal: they match the user's own ratings, favorites,
playlists they own or collaborate on, and [tags](./web-interface#tagging). Unrated songs count as zero stars, so
"Rating is less than 3" includes them. "Tag is" includes a song when the tag is on the song, its album, or its artist.

To limit the playlist, tick **Limit to** below the criteria, enter a number of songs, minutes, or hours, and pick how
songs are **selected by**: random, title, most or least played, most recently added, most or least recently played, or
highest rated. This decides which songs make the cut and their order. Limited playlists are selected at random by
default, and a random playlist reshuffles every time it's opened.

For example, "Rating is greater than 3", limited to 2 hours and selected at random, gives a fresh two hours of the
best-rated songs each time.

## Collaboration <PlusBadge />

With [Koel Plus](../plus/what-is-koel-plus), users can collaborate on playlists. See
[Collaboration](../plus/collaboration.md).

<script lang="ts" setup>
import plusIcon from '../assets/icons/plus-circle.svg'
</script>
