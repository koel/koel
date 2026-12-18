---
description: How Koel discovers media files by scanning, uploading and watching the media folder.
---

# Music Discovery

There are several ways for Koel to discover your media files. In the most common scenario, you will have a directory on
your server where you store your music files.
You can let Koel know where this directory is (the "media path") via the [web interface](#scan-via-the-web-interface) or
the [CLI](../cli-commands#koel-storage-local).

:::danger Keep media out of Koel’s directory
Do NOT place your media files inside Koel’s directory. Though technically possible, doing so will make upgrading,
downgrading, and reinstalling Koel much more tedious.
:::

Once the media path is set, you can scan for songs (either manually
or [using a cron job](../cli-commands#command-scheduling)), configure a watcher, or upload files directly via the web
interface.

:::tip Cloud Storage
With [Koel Plus](../plus/what-is-koel-plus), you can also use cloud storage services like Amazon S3 or Dropbox to store
your media files. Refer to [Storage Support](../plus/cloud-storage-support) for more details.
:::

## Supported Audio Formats

Koel supports a vast range of audio formats, both lossy and lossless, and reads the metadata of most of them,
including MP3, Ogg Vorbis, Opus, AAC, FLAC, ALAC, AIFF, WAV, Monkey's Audio, WavPack and more.

Do note that, to play audio formats that are not
[natively supported by modern browsers](https://caniuse.com/?search=audio%20format), you'll need proper
[setup and configuration](streaming.md#lossless-transcoding).

## Compilation Albums

Koel groups a compilation's songs under the "Various Artists" album artist when either:

- the songs' album artist tag is "Various Artists" (in any letter case) or "VA", or
- the songs have no album artist but are marked as part of a compilation (the "compilation" flag in MP3, FLAC, Ogg, and M4A files).

## Vinyl Track Numbers

Koel shows vinyl track numbers like `A1`, `A2`, and `B1` as they are in your files, and plays and sorts the tracks in
that order.

Songs scanned before Koel supported these numbers show `0` instead. To fix them, scan again and update only the track
numbers:

```bash
./koel koel:scan --force --only=track
```

## Sorting by Title

When sorting by title, Koel ignores a leading "The", "A", "An", "El", "La", "Los", "Las", "Le", or "Les", so "The Song"
is sorted as "Song, The".

If a song has a title sort tag (set by most tag editors), Koel uses that instead. This is handy for titles in languages
where these words aren't articles.

Songs scanned before Koel read these tags are sorted without them. To pick them up, scan again and update only the sort
titles:

```bash
./koel koel:scan --force --only=title_sort
```

## Scan via the Web Interface

Upload your songs into a readable folder on your server and set it as the media path under
Manage → Settings → Media Path.

![Settings Screen](../assets/img/settings.webp)

When you save it, Koel scans the folder and its subfolders for audio files in the background, and shows how far it has
got. You can keep using Koel while it scans.

## Scan Using the CLI

You can also scan from the command line with `koel:scan`. Run it from Koel's folder, as the user that runs Koel,
**never** as `root`:

```bash
./koel koel:scan
```

Koel reads several files at once, 4 by default. `SCAN_JOBS` in `.env` sets the number, and `--jobs` overrides it for
one run. Add `-v` for more details, such as scanning errors. See [`koel:scan`](../cli-commands#koel-scan) for all
options.

Koel's [scheduler](../cli-commands#command-scheduling) already scans the media folder every day, so you don't need a
cron job of your own.

## Upload via the Web Interface

You can upload songs directly by clicking the "Upload" sidebar menu item or just drag and drop files and
folders into the web interface. Uploading is only available on a computer, not on phones or tablets.
Note that if you’re not using a [cloud storage](../plus/cloud-storage-support) <PlusBadge />, you will need to set the media path first,
as the files will be uploaded into the `%media_path%/__KOEL__UPLOADS__` directory.

Dropped the wrong folder? Click **Stop All** to stop the remaining uploads and clear them from the list. Songs that already finished uploading stay in your library.

Koel automatically detects duplicate uploads by comparing file hashes (not song metadata). If a file you upload matches one of your own songs, it will be flagged and held in a duplicate uploads panel on the Upload screen. You can then choose to discard the upload or continue and keep the duplicate. To turn this off, use the "Detect and flag duplicate file uploads" [preference](./profile-preferences#preferences).

Uploads are refused while the media folder is missing, or empty although the library has songs in it, as a drive that
isn't mounted looks like that.

A proxy in front of Koel can limit upload sizes too. Cloudflare’s free plan, for example, rejects requests larger than
100 MB, so bigger files won’t go through its proxy or tunnel.

## Watch the Media Directory

Koel can watch your media folder and keep the library in step with it: new, changed, moved and deleted files are
picked up right away, with nothing else to install. Run:

```bash
./koel koel:watch
```

It runs until you stop it, so run it as a [service](../guide/getting-started#running-koel-as-a-service). It works with
local storage only. On Linux, a large library may need a higher `fs.inotify.max_user_watches`.

Songs added to or removed from the library show up in open tabs, whether they come from the watcher, a scan or another
user: the screen you're on reloads right away, and others reload when you open them.
