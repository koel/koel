---
description: Koel's Statistics screen — library size, top songs, artists, albums, and genres, listening time, and when you listen most.
---

# Statistics

Click **Statistics** in the sidebar.

The **Storage** section counts the songs, albums, and artists you can play. When enabled, it also counts the
[podcasts](./podcasts) you subscribe to and their episodes, and the [radio stations](./radio) you can listen to. The
counts follow the choice to include public media or not.

It may also show the total size of the library's song files, without podcast episodes or transcoded files. Older songs
may count as zero until [`./koel koel:fill-file-sizes`](../cli-commands#koel-fill-file-sizes) runs.

In the **Listening** section, pick a period: the last 7 days, 30 days, 12 months, or all time. It shows:

- plays, listening time, and different songs and artists;
- plays over time;
- the days of the week and hours of the day you listen most, in your time zone;
- the top 12 songs and genres, and the top 10 artists and albums.

A song counts as played after a quarter of it, as everywhere else in Koel. Plays from [Subsonic clients](./subsonic)
count. Podcast episodes don't. Listening time adds up the full length of each song played.

Plays from before Koel had this page don't show up.
