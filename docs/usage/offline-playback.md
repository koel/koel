---
description: Caching songs for offline playback, managing offline storage, and its limitations.
---

# Offline Playback

Koel caches songs in the browser for offline playback.

:::info Information
Offline playback needs a browser with Service Workers turned on.
:::

## Making Songs Available Offline

Right-click a song and select "Make Available Offline". Select several songs, or right-click an album or playlist, to
cache them all. An offline indicator appears next to each cached song.

Koel itself doesn't load offline: open it while online and keep its tab open.

## Viewing Offline Songs

Open "Available Offline" in the sidebar.

## Removing Offline Cache

Right-click a song and select "Remove Offline Versions". As with caching, this works on several songs, an album, or a
playlist.

## Storage Management

[Settings → Offline](./profile-preferences#offline-storage) shows the storage used by cached songs and the browser's
quota. "Clear All" removes every cached song.

## Limitations

* Only songs can be cached, not radio stations or podcast episodes.
* The browser and device set the storage quota.
* Cached songs stay in the browser that cached them.
