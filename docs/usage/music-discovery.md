---
description: How Koel discovers media files by scanning, uploading, and watching the media folder.
---

# Music Discovery

There are several ways for Koel to discover your media files. In the most common scenario, you will have a directory on
your server where you store your music files.
You can let Koel know where this directory is (the "media path") via the [web interface](#scan-via-the-web-interface) or
the [CLI](../cli-commands#koel-storage-local).

:::danger Keep media out of Koel’s directory
Do NOT place your media files inside Koel’s directory.
:::

Once the media path is set, you can [scan](#scan-using-the-cli) for songs, [watch](#watch-the-media-directory) the
directory for changes, or [upload](#upload-via-the-web-interface) files directly via the web interface.

:::tip Cloud Storage
With [Koel Plus](../plus/what-is-koel-plus), you can also use cloud storage services like Amazon S3 or Dropbox to store
your media files. Refer to [Storage Support](../plus/cloud-storage-support) for more details.
:::

## Supported Audio Formats

Koel supports a vast range of audio formats, both lossy and lossless, and can read metadata from most of them,
including but not limited to MP3, Ogg Vorbis, Opus, AAC, FLAC, ALAC, AIFF, WAV, Monkey's Audio, WavPack, etc.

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

Upload your songs into a readable directory on your server and configure Koel to scan and sync it by setting a "media
path" under Manage → Settings → Media Path.

![Settings Screen](../assets/img/settings.webp)

Once you save it, Koel scans the directory and its subdirectories for audio files in the background, shows you its
progress, and adds the songs to your library.

## Scan Using the CLI

You can also scan from the CLI with the `koel:scan` command, run from Koel's directory:

```bash
./koel koel:scan
```

:::warning Warning
Always run `koel:scan` as well as any other commands as the user that runs Koel, **never** as `root`. Otherwise, Koel
might encounter issues with file permissions and you might end up with a broken installation.
:::

Suffix the command with a `-v` flag for more details, e.g., scanning errors.
See [`koel:scan`](../cli-commands#koel-scan) for all options.

Koel's [scheduler](../cli-commands#command-scheduling) also scans your media directory every day.

## Upload via the Web Interface

You can upload songs directly from the Upload screen, or just drag and drop files and folders into the web interface.
Uploading is only available on a computer, not on phones or tablets.
Note that if you’re not using [cloud storage](../plus/cloud-storage-support) <PlusBadge />, you will need to set the
media path first, as the files will be uploaded into the `%media_path%/__KOEL__UPLOADS__` directory.

Dropped the wrong folder? Click **Stop All** to stop the remaining uploads and clear them from the list. Songs that
already finished uploading stay in your library.

Koel automatically detects duplicate uploads by comparing file hashes (not song metadata). If a file you upload matches
one of your own songs, it will be flagged and held in a duplicate uploads panel on the Upload screen. You can then
choose to discard the upload or continue and keep the duplicate. If you'd rather skip this check, turn off the "Detect
and flag duplicate file uploads" [preference](./profile-preferences#preferences).

Koel refuses uploads while the media directory is missing, or is empty although your library has songs, since that's
what an unmounted drive looks like.

A proxy in front of Koel can limit upload sizes too. Cloudflare’s free plan, for example, rejects requests larger than
100 MB, so bigger files won’t go through its proxy or tunnel.

## Watch the Media Directory

Koel can also watch your media directory and pick up new, changed, moved, and deleted files as soon as they happen:

```bash
./koel koel:watch
```

The watcher keeps running until you stop it, so you'll want to run it as a
[service](../guide/getting-started#running-koel-as-a-service). It only works with local storage. On Linux, if you have
a large library, you may need to raise `fs.inotify.max_user_watches`.

Songs added to or removed from the library, whether by the watcher, a scan, or another user, show up in your open
tabs: the current screen reloads right away, and other screens reload when you open them.
