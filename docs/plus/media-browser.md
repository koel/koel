---
description: Browsing your music library at the file and folder level using Koel Plus's media browser.
---

# Media Browser

Besides browsing by tags, Koel Plus has a media browser to browse music files by folder, like Windows Explorer or
Finder. It suits libraries without proper tags.

## Enabling the Media Browser

The media browser is off by default. To turn it on, set `MEDIA_BROWSER_ENABLED` in `.env`:

```dotenv
MEDIA_BROWSER_ENABLED=true
```

With local storage, extract the library's folders once. On a large library, this takes a while.

```bash
./koel koel:extract-folders
```

After that, Koel updates the folders on every upload and scan.

Restart Koel. A **Media Browser** link appears in the sidebar.

## Usage

![Media Browser](../assets/img/plus/media-browser.avif)

A breadcrumb at the top shows the current folder. Double-click a folder to open it, or a song to play it. Select several
items and open the context menu to play, shuffle, queue them, and more. Drag songs or folders into the queue or a
playlist.

Keyboard: <kbd>↑</kbd>/<kbd>↓</kbd> move up and down, <kbd>Enter</kbd> opens a folder or queues the selected songs,
and <kbd>Backspace</kbd> or <kbd>Alt</kbd>+<kbd>↑</kbd> goes up one folder.

## Limitations

The media browser can't rename, move, or delete files or folders.
