---
description: How Koel streams songs, from local and cloud storage, transcoding with FFmpeg, and crossfade.
---

# Streaming Music

## How Koel Streams

Koel sends songs from your media folder itself, with nothing to set up. Players can seek anywhere in a song.

When streaming from a cloud storage like S3 or Dropbox, Koel will simply use the presigned URL provided by the
storage service. A **pre-signed URL** is a secret, generated on-the-fly URL that provides temporary access to your
(private) files stored in the cloud. S3 URLs expire after 1 hour, Dropbox URLs after 4 hours.

## Lossless Transcoding

Koel supports transcoding your lossless audio to AAC, a format [widely supported](https://caniuse.com/?search=aac)
by modern browsers. This needs [FFmpeg](./ffmpeg).

The transcode quality can be controlled via `TRANSCODE_BIT_RATE`. The default value is `128`, which means the audio will
be transcoded to 128 kbps AAC. You can set it to a higher value, such as `192`, to improve the audio quality at the cost
of a larger file size. Practically, it's almost impossible to differentiate between 320 kbps AAC and lossless audio.

For better quality at the same bit rate, see [Better AAC Quality](./ffmpeg#better-aac-quality).

As transcoding can take some time (albeit typically several seconds) and resources, Koel will cache the transcoded
files for later use. You should also expect a slight delay when you first play a song that requires transcoding, as
Koel will need to do its transcoding magic first (which can involve downloading the file from your cloud storage if
necessary).

To skip that delay, set `TRANSCODE_ON_SCAN=true` in `.env`: Koel then transcodes songs as soon as they're scanned or
uploaded. Songs uploaded to cloud or remote storage are transcoded while the upload is processed, from the copy Koel
already has. Other songs are transcoded by a job. With `QUEUE_CONNECTION=sync`, the job runs right away as the song is
scanned or uploaded, which typically takes a couple of seconds. With any other queue, the job runs in the background,
so you need to [run a queue worker](../guide/getting-started#running-koel-as-a-service).

### FLAC Transcoding

Since FLAC is [well-supported](https://caniuse.com/?search=flac) by modern browsers, a new Koel streams FLAC files as
they are and keeps the lossless experience. To transcode FLAC as well, set `TRANSCODE_FLAC` to `true` in the `.env`
file.

### Streaming Lossless When Supported

Koel checks which lossless formats (FLAC, ALAC, WAV, AIFF) the device you're listening on can play. Files in those
formats are streamed as-is, even if `TRANSCODE_FLAC` is on or the format would otherwise be transcoded. ALAC, for
example, plays untouched in Safari but is transcoded in Chrome. You can turn this off from the [Preferences screen](./profile-preferences#preferences).

Subsonic clients can ask for the original file, in any format, by passing `format=raw` to the `stream` endpoint.

### Forced Transcoding

For audio formats that aren't [widely supported by browsers](https://caniuse.com/?search=audio%20format),
such as APE or WMA, Koel will always resort to transcoding. If you upload files in such formats, make sure
[FFmpeg](./ffmpeg) is set up.

### Transcoding on Mobile

On a mobile device where data usage is a concern, the user might want to instruct Koel to transcode all songs
(regardless of their formats) to a lower bit rate to save bandwidth. This can be done via the
[Preferences screen](./profile-preferences#preferences).

## Crossfade

Koel supports crossfading between songs, where the currently playing track fades out while the next track fades in,
creating a seamless transition. The crossfade duration can be configured from 0 to 15 seconds via the
[Preferences screen](./profile-preferences#preferences). A value of 0 disables crossfade.

:::tip
Crossfade is automatically skipped for tracks shorter than twice the crossfade duration, and is not applied
when the repeat mode is set to "Repeat One" or during radio playback.
:::
