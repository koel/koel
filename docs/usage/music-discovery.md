---
description: How Koel discovers media files by scanning, uploading, and watching the media folder.
---

# Music Discovery

Koel reads music from a folder on the server, the "media path." Set it in the
[web interface](#scan-via-the-web-interface) or with the [CLI](../cli-commands#koel-storage-local).

:::danger Keep media out of Koel’s directory
Do NOT place media files inside Koel’s directory. It makes upgrading, downgrading, and reinstalling Koel much harder.
:::

With the media path set, [scan](#scan-using-the-cli) it, [watch](#watch-the-media-directory) it, or
[upload](#upload-via-the-web-interface) files in the web interface.

:::tip Cloud Storage
With [Koel Plus](../plus/what-is-koel-plus), media can also live on cloud storage like Amazon S3 or Dropbox. See
[Storage Support](../plus/cloud-storage-support).
:::

## Supported Audio Formats

Koel plays lossy and lossless formats, and reads the metadata of most of them, including MP3, Ogg Vorbis, Opus, AAC,
FLAC, ALAC, AIFF, WAV, Monkey's Audio, WavPack, and more.

Formats [browsers don't play](https://caniuse.com/?search=audio%20format) need
[transcoding](streaming.md#lossless-transcoding).

## Compilation Albums

Koel groups a compilation's songs under the "Various Artists" album artist when either:

- the album artist tag is "Various Artists" (in any letter case) or "VA", or
- there's no album artist, but the songs have the "compilation" flag (MP3, FLAC, Ogg, and M4A files).

## Vinyl Track Numbers

Koel shows vinyl track numbers like `A1`, `A2`, and `B1` as they are in the files, and plays and sorts the tracks in
that order.

Songs scanned before Koel supported these numbers show `0`. To fix them, rescan only the track numbers:

```bash
./koel koel:scan --force --only=track
```

## Sorting by Title

When sorting by title, Koel ignores a leading "The", "A", "An", "El", "La", "Los", "Las", "Le", or "Les", so "The Song"
sorts as "Song, The".

A title sort tag, when set, is used instead.

Songs scanned before Koel read these tags are sorted without them. To pick them up, rescan only the sort titles:

```bash
./koel koel:scan --force --only=title_sort
```

## Scan via the Web Interface

Put the songs in a readable folder on the server and set it as the media path under Manage → Settings → Media Path.

![Settings Screen](../assets/img/settings.webp)

On save, Koel scans the folder and its subfolders in the background and shows its progress.

## Scan Using the CLI

Run `koel:scan` from Koel's folder, as the user that runs Koel, **never** as `root`:

```bash
./koel koel:scan
```

Koel reads 4 files at once by default. `SCAN_JOBS` in `.env` sets the number, and `--jobs` overrides it for one run.
Add `-v` to see details, such as scanning errors. See [`koel:scan`](../cli-commands#koel-scan) for all options.

Koel's [scheduler](../cli-commands#command-scheduling) already scans the media folder every day.

## Upload via the Web Interface

Click "Upload" in the sidebar, or drag files and folders into the web interface. Uploading works on computers only,
not on phones or tablets.
Without [cloud storage](../plus/cloud-storage-support) <PlusBadge />, set the media path first: files are uploaded
into `%media_path%/__KOEL__UPLOADS__`.

Click **Stop All** to stop the remaining uploads and clear them from the list. Finished uploads stay in the library.

Koel flags an upload whose file hash matches one of the uploader's own songs, and holds it in a duplicate uploads panel
on the Upload screen, to discard or keep. To turn this off, use the "Detect and flag duplicate file uploads"
[preference](./profile-preferences#preferences).

Uploads are refused while the media folder is missing, or empty although the library has songs, as an unmounted drive
looks like that.

A proxy in front of Koel can limit upload sizes too. Cloudflare’s free plan, for example, rejects requests larger than
100 MB, through its proxy and its tunnel.

## Watch the Media Directory

Koel can watch the media folder and pick up new, changed, moved, and deleted files right away:

```bash
./koel koel:watch
```

It runs until stopped, so run it as a [service](../guide/getting-started#running-koel-as-a-service). It works with
local storage only. On Linux, a large library may need a higher `fs.inotify.max_user_watches`.

Songs added to or removed from the library, by the watcher, a scan, or another user, show up in open tabs: the current
screen reloads right away, and others reload when opened.
