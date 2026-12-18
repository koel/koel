---
description: Evening out loudness between songs and showing each song's waveform while it plays.
---

# Volume Normalization & Waveforms

With volume normalization, Koel turns loud songs down and quiet songs up, so a quiet old record and a loud new one
rarely make you reach for the volume. A quiet song is only turned up as far as it can go without clipping. Koel also
shows each song's waveform while it plays, so you can see the quiet and loud parts at a glance.

## Requirements

Both features need [FFmpeg](../usage/ffmpeg).

## Setup

Turn on audio analysis in your `.env` file:

```dotenv
ANALYZE_AUDIO_ON_SCAN=true
```

From then on, Koel measures the loudness and draws the waveform of every song as soon as it's scanned or uploaded. This
typically takes about a second per song. Songs scanned before you turned it on play as before. With local storage, run
`php artisan koel:scan --force` to analyze them too. This also reads the tags from the files again, so it undoes tag changes you made in
Koel. To keep them, list the tags you edited with [`--ignore`](../cli-commands#koel-scan), e.g.
`--ignore=title,lyrics`.

If you use a [queue](https://laravel.com/docs/queues), the analysis runs in the background. To keep it from slowing
down uploads, give it its own queue:

```dotenv
AUDIO_ANALYSIS_QUEUE=analysis
```

Then start your queue workers with `php artisan queue:work --queue=default,analysis`.

## Turning It Off

Both features are on by default. Each user can turn them off under _Settings → Preferences_, with the
_Play songs at about the same volume_ and _Show waveform during playback_ switches.
