---
description: Guide to browsing, searching, playing, editing, tagging, downloading, and sharing music through Koel's web interface.
---

# Using the Web Interface

<UISubjectToChangeNote />

## Browsing and Searching for Music

The navigation bar on the left holds Koel's main screens. Browse the library by songs…

![All Songs screen](../assets/img/interface/all-songs.avif)

artists…

![Artists screen](../assets/img/interface/artists.avif)

albums…

![Albums screen](../assets/img/interface/albums.avif)

or genres:

![Genres screen](../assets/img/interface/genres.avif)

The search box on the Artists and Albums screens finds the best matches across the whole library.

Click an artist, album, or genre to see its songs. Artist and album screens also show other albums and songs by the
same artist, and extra information when [configured](../service-integrations).

In list view, select artists, albums, and radio stations the same way as songs: click, hold <kbd>Shift</kbd> or
<kbd>Ctrl/Cmd</kbd> while clicking, or use <kbd>↑</kbd>/<kbd>↓</kbd> and <kbd>Cmd/Ctrl</kbd>+<kbd>a</kbd>.
Right-click selected artists or albums to play, shuffle, download (if allowed), or favorite them all. Selected radio
stations can be favorited all at once.

On any screen with a song list (a "song-list screen"):

* Click a column header to sort.
* Type in the filter box (<InterfaceIcon :src="filterIcon" alt="Filter" />) to filter.
* Click a song to select it. Hold <kbd>Shift</kbd> or <kbd>Ctrl/Cmd</kbd> to select several.
* Drag songs to reorder them, where the list allows it.
* Drag songs onto a menu item on the left to add them to a playlist, queue them, or favorite them.
* Right-click a song, or tap a row's "…" button, to play, queue, favorite, add to a playlist or the queue
  (**Add To**), and more.

For searching songs, artists, and albums everywhere, see [Instant Search](./search).

## Streaming Music

Double-click a song, or press <kbd>Enter</kbd> on a row or a song card, to play it.
To queue songs, right-click and choose a Queue option, or drag them onto the Queue icon
<InterfaceIcon :src="queueIcon" /> in the footer.

The <InterfaceIcon :src="shuffleIcon" alt="Shuffle" /> button shuffles the current list or the selected songs.
Hold <kbd>Alt/Option</kbd> while clicking it to play in order.

Control playback with the buttons at the bottom of the screen, and drag the progress bar to seek. Hovering over the
progress bar shows the current position, the time under the cursor, and the song's length.

![Footer controls](../assets/img/interface/footer.avif)

The footer also has:

* the rotating cover art: opens the Queue screen at the current song
* <InterfaceIcon :src="heartIcon" alt="Heart" /> like/unlike the current song
* <InterfaceIcon :src="repeatIcon" alt="Repeat" /> repeat modes
* <InterfaceIcon :src="queueIcon" alt="Queue" /> the Queue screen
* <InterfaceIcon :src="boltIcon" alt="Bolt" /> the [visualizer](./visualizers)
* <InterfaceIcon :src="audioLinesIcon" alt="Equalizer" /> the equalizer
* <InterfaceIcon :src="volumeIcon" alt="Volume" /> volume
* <InterfaceIcon :src="airplayIcon" alt="AirPlay" /> AirPlay (Safari only). The equalizer and crossfade don't apply
  there. On a Mac, pick the device as the sound output in Control Center to keep them.
* the speed button (e.g. 1.0×): playback speed. Music and [podcasts](./podcasts) each keep their own speed.
* <InterfaceIcon :src="pictureInPictureIcon" alt="Mini player" /> the mini player (Chrome and Edge only)
* <InterfaceIcon :src="expandIcon" alt="Expand" /> full-screen mode

Right-click the footer for the current song's context menu.

## Editing Songs

With the `manage songs` permission, or as the song's owner <PlusBadge />, right-click a song and choose "Edit…" to
change its title, artist, album, genres, lyrics, and more.

<img loading="lazy" src="../assets/img/interface/edit-song.webp" alt="Edit song" style="width: 480px">

With several songs selected, the changes apply to all of them.

## Downloading Songs

When `ALLOW_DOWNLOAD` is `true` (the default) in `.env`, right-click a song and choose "Download."

Several songs, an album, an artist, or a playlist download as a zip file, from the "Download" buttons and context menus
on their screens.

## Hiding Songs <PlusBadge />

To keep a song from playing on its own, right-click it and choose "Hide." Several songs can be hidden at once.
A hidden song stays in the library, dimmed in album, artist, and playlist lists, and still plays when started directly.
It is left out of shuffles, "Play All," similar song suggestions, and [smart playlists](./playlists).

To bring a song back, right-click it and choose "Unhide," or unhide it in Settings → Hidden Songs.

## Tagging

Tags are personal labels for songs, albums, artists, podcasts, and radio stations, like "Road Trip" or "Rainy Day."
Only their owner sees them.

To tag something, right-click it and choose "Tags…". Type a tag and press Enter, or pick an existing one.
Click × on a tag to remove it. With several items selected, the dialog shows the tags they share, and changes apply to
all of them.

Click "Tags" in the navigation bar to see all tags. Right-click a tag to rename or delete it. Renaming a tag to the name
of another tag merges the two.

Searching for a tag's name also finds what's tagged with it. Tags also work in [smart playlists](./playlists).

## Deleting Songs

With the `manage songs` permission, or as the song's owner <PlusBadge />, right-click a song and choose "Delete from
Filesystem." After confirmation, the song is removed from the database and the filesystem.

:::danger Backup on Delete
By default, Koel backs up a song before deleting it. With cloud or remote storage, Koel deletes the song even if the
backup fails, so don't rely on it as the only backup.
Set `BACKUP_ON_DELETE` to `false` in `.env` to turn it off. Deleted songs then can't be recovered.
:::

## Share and Embed a Song

Right-click a song and choose _Share → Copy URL_ to copy a link for anyone with a Koel account.

To share a song publicly, choose _Share → Embed…_. See [Embedding](./embedding).

## Keyboard Shortcuts

Press <kbd>?</kbd> anywhere to see all shortcuts. They don't work while an input field (including the volume control
and the progress bar) or a textarea has the focus.

* <kbd>h</kbd> shows the Home screen
* <kbd>,</kbd> opens Settings
* <kbd>q</kbd> toggles the Queue screen
* <kbd>f</kbd> focuses the search box and opens [instant search](search.md)
* <kbd>Enter</kbd> plays a song. With several songs selected, <kbd>Enter</kbd> adds them to the bottom of the
  queue, and <kbd>Shift</kbd>+<kbd>Enter</kbd> to the top. Add <kbd>Cmd</kbd> or <kbd>Ctrl</kbd> to also play the first
  selected song right away.
* <kbd>Space</kbd> toggles playback
* <kbd>j</kbd> plays the next song in the queue
* <kbd>k</kbd> plays the previous song in the queue
* <kbd>l</kbd> likes/unlikes the current song
* <kbd>r</kbd> cycles through repeat modes (no repeat, repeat all, repeat one)
* <kbd>→</kbd> seeks forward 10 seconds
* <kbd>←</kbd> seeks backward 10 seconds
* <kbd>0</kbd>–<kbd>9</kbd> jumps to 0%–90% of the current song
* <kbd>↑</kbd>/<kbd>↓</kbd> turn the volume up/down by 10% (unless a list is focused)
* <kbd>m</kbd> mutes/unmutes
* <kbd>e</kbd> opens the equalizer
* <kbd>v</kbd> toggles the visualizer
* <kbd>Shift</kbd>+<kbd>f</kbd> toggles full-screen mode
* <kbd>/</kbd> toggles the [AI Assistant](../plus/ai-assistant), if enabled
* <kbd>?</kbd> shows the keyboard shortcuts
* <kbd>Cmd/Ctrl</kbd>+<kbd>a</kbd> selects all songs in a focused song list
* <kbd>Delete</kbd> removes the selected songs from the current queue or playlist
* <kbd>↑</kbd>/<kbd>↓</kbd> move up/down in a focused list; add <kbd>Shift</kbd> to extend the selection
* <kbd>Backspace</kbd> or <kbd>Alt</kbd>+<kbd>↑</kbd> opens the parent folder in the
  [Media Browser](../plus/media-browser)

In browsers that support [MediaSession](https://developer.mozilla.org/en-US/docs/Web/API/MediaSession), hardware media
keys control Koel even when neither Koel nor the browser has the focus.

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
