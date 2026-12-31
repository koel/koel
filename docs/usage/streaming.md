---
description: How Koel streams songs, from local and cloud storage, transcoding with FFmpeg, and crossfade.
---

# Streaming Music

## How Koel Streams

Koel serves songs from the media folder itself, with nothing to set up. Players can seek anywhere in a song.

From [cloud storage](../plus/cloud-storage-support) like S3 or Dropbox, Koel streams through a **pre-signed URL**: a
temporary link to the private file. S3 links expire after 1 hour, Dropbox links after 4 hours.

## Lossless Transcoding

Koel can transcode lossless audio to AAC, which [browsers play](https://caniuse.com/?search=aac). This needs
[FFmpeg](./ffmpeg).

`TRANSCODE_BIT_RATE` sets the quality in kbps. Defaults to `128`. Higher values, such as `192`, sound better and make
bigger files.

For better quality at the same bit rate, see [Better AAC Quality](./ffmpeg#better-aac-quality).

Koel caches transcoded files. The first play of a song that needs transcoding has a short delay, longer when the file
must first be downloaded from cloud storage.

To skip that delay, set `TRANSCODE_ON_SCAN=true` in `.env`: songs are then transcoded as soon as they're scanned or
uploaded. Songs uploaded to cloud or remote storage are transcoded while the upload is processed. Other songs are
transcoded by a job. With `QUEUE_CONNECTION=sync`, the job runs right away, during the scan or upload, typically for a
couple of seconds. With any other queue, it runs in the background and needs a
[queue worker](../guide/getting-started#running-koel-as-a-service).

### FLAC Transcoding

Browsers [play FLAC](https://caniuse.com/?search=flac), so Koel streams it as is. To transcode FLAC too, set
`TRANSCODE_FLAC` to `true` in `.env`.

### Streaming Lossless When Supported

Koel checks which lossless formats (FLAC, ALAC, WAV, AIFF) the listening device plays, and streams those as is, even
when `TRANSCODE_FLAC` is on or the format would otherwise be transcoded. ALAC, for example, plays untouched in Safari
but is transcoded in Chrome. Turn this off in [Preferences](./profile-preferences#preferences).

[Subsonic clients](./subsonic) get the original file, in any format, by passing `format=raw` to the `stream` endpoint.

### Forced Transcoding

Formats [browsers don't play](https://caniuse.com/?search=audio%20format), such as APE or WMA, are always transcoded,
so they need [FFmpeg](./ffmpeg).

### Transcoding on Mobile

On mobile devices, Koel can transcode all songs, in any format, to a lower bit rate to save data. Turn it on in
[Preferences](./profile-preferences#preferences).

## Crossfade

Crossfade fades the current song out while the next fades in. Set its duration, from 0 to 15 seconds, in
[Preferences](./profile-preferences#preferences). 0 turns it off.

:::tip
Crossfade is skipped for songs shorter than twice its duration, in "Repeat One" mode, and during radio playback.
:::
