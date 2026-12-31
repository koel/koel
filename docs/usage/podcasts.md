---
description: Subscribing to podcasts via RSS, how episodes play, resuming where you left off, and keeping podcasts up to date.
---

# Podcasts

Koel streams podcasts too.

![Podcasts](../assets/img/interface/podcasts.avif)

## Subscribe to a Podcast

Click the <InterfaceIcon :src="plusIcon" /> button at the top right of the "Podcasts" page and enter the podcast's RSS
feed URL or its Apple Podcasts link (`https://podcasts.apple.com/…`). The feed URL is usually on the podcast's
website. Koel plays podcasts from their public feeds, so shows exclusive to services like Spotify can't be added.

:::warning
Parsing a podcast can take a while, and not every feed works. If it fails, see
[Troubleshooting](../troubleshooting#first-steps).
:::

Once subscribed, the podcast's episodes can be browsed and streamed.

## Listening to Podcasts

Episodes work like songs: stream, favorite, add to playlists, and search them with the same
[interface elements](./web-interface.md). The differences:

* Koel keeps each episode's last played position, to resume where you left off.
* Smart playlists don't contain episodes.
* Podcast and episode metadata can't be edited.
* Episodes have no genres (though they may have categories), so they can't be browsed by genre.
* [Playlist collaboration](../plus/collaboration) <PlusBadge /> doesn't work with podcasts.
* Koel plays an episode from its original source if the podcast's host allows it. Otherwise, Koel downloads it to the
  server first.

## Updating Podcasts

With the [command scheduler](../cli-commands.md#command-scheduling) set up, `koel:podcasts:sync` updates podcasts at
midnight. New episodes it finds show up in the open tabs of every subscriber. To update one podcast by hand, click the
<InterfaceIcon :src="refreshIcon" alt="Refresh" /> button on its page.

Deleting a podcast also deletes its downloaded episodes from the server.

<script lang="ts" setup>
import plusIcon from '../assets/icons/plus.svg'
import refreshIcon from '../assets/icons/refresh.svg'
</script>
