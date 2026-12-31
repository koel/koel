---
description: What FFmpeg enables in Koel, and how to install it and point Koel to it.
---

# FFmpeg

[FFmpeg](https://ffmpeg.org/) converts and streams audio in almost any format. Koel runs without it, but needs it for:

* **Every format:** songs in formats browsers can't play, such as APE or WMA, are
  [converted on the fly](./streaming#forced-transcoding).
* **Smaller streams:** [FLAC transcoding](./streaming#flac-transcoding), [transcoding on mobile](./streaming#transcoding-on-mobile),
  and lower bit rates for [Subsonic apps](./subsonic).
* **Song previews:** 30-second clips for [embeds](./embedding) in Preview mode <PlusBadge />.
* **Even volume and waveforms:** [volume normalization and waveforms](../plus/volume-normalization) <PlusBadge />.
* **Playlist radio:** [playlists, favorites, genres, artists, and the whole library as radio stations](./radio#playlist-radio).
  Needs the `libmp3lame` encoder, which most builds include.

## Installing FFmpeg

On Debian or Ubuntu:

```bash
sudo apt install ffmpeg
```

On macOS, with [Homebrew](https://brew.sh/):

```bash
brew install ffmpeg
```

For other systems, see [FFmpeg's download page](https://ffmpeg.org/download.html).

### Better AAC Quality

Koel uses Fraunhofer's `libfdk_aac` encoder when FFmpeg was built with it (`--enable-nonfree`). It gives better quality
than FFmpeg's own AAC encoder at the same bit rate, and in our tests was faster, even with `TRANSCODE_AAC_FAST` on.

## Pointing Koel to FFmpeg

Koel finds FFmpeg automatically. If it doesn't, set `FFMPEG_PATH` in `.env` to the full path of the `ffmpeg` binary:

```dotenv
FFMPEG_PATH=/usr/bin/ffmpeg
```

## Checking the Setup

```bash
./koel koel:doctor
```

It reports whether Koel can find and run FFmpeg.
