---
description: Evening out loudness between songs and showing each song's waveform while it plays.
---

# Volume Normalization & Waveforms

Volume normalization turns loud songs down and quiet songs up, but never so far up that they clip. Koel also shows each
song's waveform while it plays.

## Requirements

Both features need [FFmpeg](../usage/ffmpeg).

## Setup

Turn on audio analysis in `.env`:

```dotenv
ANALYZE_AUDIO_ON_SCAN=true
```

Then restart Koel, the queue worker, and the folder watcher. Koel then analyzes every song when it's scanned or
uploaded, in about a second per song. To analyze songs scanned before, run `./koel koel:scan --force`. This also rereads
the tags, undoing tag changes made in Koel; add [`--ignore`](../cli-commands#koel-scan) to keep them.

With a [queue worker](../guide/getting-started#running-koel-as-a-service), the analysis runs in the background. To keep
it from slowing down uploads, give it its own queue:

```dotenv
AUDIO_ANALYSIS_QUEUE=analysis
```

Then start the queue workers with `./koel queue:work --queue=default,analysis`.

## Turning It Off

Both features are on by default. Each user can turn them off under _Settings → Preferences_, with the
_Play songs at about the same volume_ and _Show waveform during playback_ switches.
