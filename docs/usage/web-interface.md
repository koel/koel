---
description: Guide to browsing, searching, playing, editing, tagging, downloading, and sharing music through Koel's web interface.
---

# Using the Web Interface

<UISubjectToChangeNote />

Koel’s web interface is designed to be as simple and intuitive as possible, drawing inspiration from the best music
players out there. Here’s a quick rundown of what you can do with it.

## Browsing and Searching for Music

The navigation bar on the left side of the screen is where you can find all the main features of Koel.
You can browse your music library by songs…

![All Songs screen](../assets/img/interface/all-songs.avif)

artists…

![Artists screen](../assets/img/interface/artists.avif)

albums…

![Albums screen](../assets/img/interface/albums.avif)

or genres:

![Genres screen](../assets/img/interface/genres.avif)

To find an artist or album quickly, use the search box on the
Artists or Albums screen. The list then shows the best matches across your whole library.

You can click on any artist, album, or genre name to see all the songs that belong to it.
On the artist and album screens, you can also find other albums and songs by the same artist as well as extra metadata
like the artist or album's information when [configured](../service-integrations).

In list view, the Artists, Albums, and Radio screens let you select items the same way as songs: click, hold
<kbd>Shift</kbd> or <kbd>Ctrl/Cmd</kbd> while clicking, or use <kbd>↑</kbd>/<kbd>↓</kbd> and <kbd>Cmd/Ctrl</kbd>+<kbd>a</kbd>.
Right-click a selection of artists or albums to play, shuffle, download (if allowed), or favorite them all at once.
For radio stations, you can favorite them all at once.

On any screen with a song list (a "song-list screen") you can:

* Sort the list by clicking on the column headers
* Filter the list by typing in the filter box (marked with <InterfaceIcon :src="filterIcon" alt="Filter" />)
* Select a song by clicking on it. To select multiple songs, hold down <kbd>Shift</kbd> or <kbd>Ctrl/Cmd</kbd> while
  clicking.
* Drag and drop one or more songs to reorder them when applicable
* Drag and drop one or more songs to applicable menu items to the left to perform actions like adding to a playlist,
  queueing, or marking them as favorite
* Right-click on a song, or tap a row's "…" button, to bring up a context menu with options to play, queue, mark as
  favorite, add to a playlist or the queue (**Add To**), and more

To search globally for songs, artists, and albums, see [Instant Search](./search).

## Streaming Music

Play a song by double-clicking on it or pressing <kbd>Enter</kbd> on either a song list row or a song card.
Queue a song (or multiple songs) by right-clicking and choose one of the Queue options, or by dragging and dropping it
into the Queue icon <InterfaceIcon :src="queueIcon" /> in the footer.

You can use the dedicated button (with the <InterfaceIcon :src="shuffleIcon" alt="Shuffle" /> icon) to shuffle the
current list or the selected songs.
To play in order instead of shuffling, hold down <kbd>Alt/Option</kbd> while clicking the button.

When a song is playing, you can control playback using the buttons at the bottom of the screen as well as
rewind/fast-forward the song by clicking and dragging the progress bar. Hover over the progress bar to see the current
position, the time under your cursor, and the song's total length.

![Footer controls](../assets/img/interface/footer.avif)

From the same area, you can also:

* click the rotating cover art to navigate to the Queue screen and scroll to the currently playing song
* <InterfaceIcon :src="heartIcon" alt="Heart" /> like/unlike the current song
* <InterfaceIcon :src="repeatIcon" alt="Repeat" /> switch between repeat modes
* <InterfaceIcon :src="queueIcon" alt="Queue" /> toggle the Queue screen
* <InterfaceIcon :src="boltIcon" alt="Bolt" /> show the [visualizer](./visualizers)
* <InterfaceIcon :src="audioLinesIcon" alt="Equalizer" /> show the equalizer
* <InterfaceIcon :src="volumeIcon" alt="Volume" /> control the volume
* <InterfaceIcon :src="airplayIcon" alt="AirPlay" /> play on an AirPlay device (Safari only). The equalizer and crossfade don't apply there. On a Mac, pick the device as your sound output in Control Center to keep them.
* change the playback speed with the speed button (e.g. 1.0×). Music and podcasts each keep their own speed.
* <InterfaceIcon :src="pictureInPictureIcon" alt="Mini player" /> open the mini player (Chrome and Edge only)
* <InterfaceIcon :src="expandIcon" alt="Expand" /> toggle full-screen mode

Right-clicking the footer area brings up the context menu for the currently playing song.

## Editing Songs

As a user with the `manage songs` permission, or as the song's owner <PlusBadge />, you can edit a song's metadata by right-clicking on it and
choosing "Edit…".
A dialog will appear, allowing you to change the song's title, artist, album, genres, lyrics, and more.

<img loading="lazy" src="../assets/img/interface/edit-song.webp" alt="Edit song" style="width: 480px">

You can also edit multiple songs at once, in which case the changes will be applied to all of them.

## Downloading Songs

If `ALLOW_DOWNLOAD` is set to `true` (the default value) in your `.env` file, you can download a song by right-clicking
on it and choosing "Download."

You can also download several songs, all songs from an album, all songs by an artist, or a whole playlist as a zip file
via the "Download" buttons found on according screens or context menus.

## Hiding Songs <PlusBadge />

To keep a song from playing on its own, right-click it and choose "Hide." You can hide several songs at once.
A hidden song stays in your library, dimmed in album, artist, and playlist lists, and still plays when you start it yourself.
It is left out of shuffles, "Play All," similar song suggestions, and smart playlists.

To bring a song back, right-click it and choose "Unhide," or unhide it in Settings → Hidden Songs.

## Tagging

Tags are your own labels for songs, albums, artists, podcasts, and radio stations, like "Road Trip" or "Rainy Day."
Only you can see your tags.

To tag something, right-click it and choose "Tags…". Type a tag and press Enter, or pick one of your existing tags.
Click × on a tag to remove it. With several items selected, the dialog shows the tags they all share, and your changes
apply to all of them.

Click "Tags" in the navigation bar to see all your tags, then click one to see what you tagged with it. Right-click a tag
to rename or delete it. Renaming a tag to the name of another of your tags merges the two. A tag with nothing left
on it is deleted.

Searching for a tag's name also finds what you tagged with it. You can also use tags in [smart playlists](./playlists).

## Deleting Songs

As a user with the `manage songs` permission, or as the song's owner <PlusBadge />, you can delete a song by
right-clicking on it and choosing "Delete from Filesystem."
You'll be prompted to confirm the deletion, and once confirmed, the song will be removed from the database and the
filesystem.

:::danger Backup on Delete
By default, Koel keeps a backup of the song before deleting it. With cloud or remote storage, if making the backup
fails, Koel deletes the song anyway, so don't rely on this as your only backup.
You can disable this behavior by setting `BACKUP_ON_DELETE` to `false` in your `.env` file, but be aware that this will
make it impossible to recover a song once it's deleted.
:::

## Share and Embed a Song

Share a song by right-clicking on it and choosing _Share → Copy URL_.
This will copy a URL to the clipboard that can then be shared with anyone with a Koel account.

You can also embed a song for public sharing by right-clicking on it and choosing _Share → Embed…_.
See [Embedding](./embedding) for more details.

## Keyboard Shortcuts

Koel has a number of keyboard shortcuts to make it easier to navigate and control playback.
Press <kbd>?</kbd> anywhere to see them all.
Note that these shortcuts are only triggered when the focus is not on an input field (including the volume control and
the music track)
or a textarea.

* <kbd>h</kbd> shows the Home screen
* <kbd>,</kbd> opens Settings
* <kbd>q</kbd> toggles the Queue screen
* <kbd>f</kbd> puts the focus into the search box and opens the [instant search](search.md) screen
* <kbd>Enter</kbd> plays a song. If multiple songs are being selected, <kbd>Enter</kbd> adds them to the bottom of the
  queue, <kbd>Shift</kbd>+<kbd>Enter</kbd> queues them to top. Adding a <kbd>Cmd</kbd> or <kbd>Ctrl</kbd> into the combo
  plays the first selected song right away.
* <kbd>Space</kbd> toggles playback
* <kbd>j</kbd> plays the next song in queue
* <kbd>k</kbd> plays the previous song in queue
* <kbd>l</kbd> marks/unmarks the current song as favorite
* <kbd>r</kbd> circles through repeat modes (no repeat, repeat all, repeat one)
* <kbd>→</kbd> seeks forward 10 seconds
* <kbd>←</kbd> seeks backward 10 seconds
* <kbd>0</kbd>–<kbd>9</kbd> jumps to 0%–90% of the current song
* <kbd>↑</kbd>/<kbd>↓</kbd> turn the volume up/down by 10% (unless a list is focused)
* <kbd>m</kbd> mutes/unmutes
* <kbd>e</kbd> opens the equalizer
* <kbd>v</kbd> toggles the visualizer
* <kbd>Shift</kbd>+<kbd>f</kbd> toggles fullscreen
* <kbd>/</kbd> toggles the AI Assistant, if it's enabled
* <kbd>?</kbd> shows the list of keyboard shortcuts
* <kbd>Cmd/Ctrl</kbd>+<kbd>a</kbd> selects all songs in the current song-list screen when the list is focused
* <kbd>Delete</kbd> removes selected song(s) from the current queue/playlist
* <kbd>↑</kbd>/<kbd>↓</kbd> navigate up/down in a focused list; add <kbd>Shift</kbd> to extend the selection
* <kbd>Backspace</kbd> or <kbd>Alt</kbd>+<kbd>↑</kbd> opens the parent folder in the Media Browser

With a browser that supports [MediaSession](https://developer.mozilla.org/en-US/docs/Web/API/MediaSession) — basically,
all modern browsers — you can control Koel using hardware media keys without even having Koel _or the browser_ focused.

<script lang="ts" setup>
import airplayIcon from '../assets/icons/airplay.svg'
import audioLinesIcon from '../assets/icons/audio-lines.svg'
import boltIcon from '../assets/icons/bolt.svg'
import expandIcon from '../assets/icons/expand.svg'
import filterIcon from '../assets/icons/filter.svg'
import heartIcon from '../assets/icons/heart.svg'
import pictureInPictureIcon from '../assets/icons/picture-in-picture.svg'
import plusIcon from '../assets/icons/plus-circle.svg'
import queueIcon from '../assets/icons/queue.svg'
import repeatIcon from '../assets/icons/repeat.svg'
import shuffleIcon from '../assets/icons/shuffle.svg'
import slidersIcon from '../assets/icons/sliders.svg'
import volumeIcon from '../assets/icons/volume.svg'
</script>
