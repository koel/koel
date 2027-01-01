---
description: Subscribing to podcasts via RSS, how episodes play, resuming where you left off, and keeping podcasts up to date.
---

# Podcasts

Aside from music, Koel also supports podcast streaming. This feature is still in its early stages, so expect more
improvements in the future.

![Podcasts](../assets/img/interface/podcasts.avif)

## Subscribe to a Podcast

To subscribe to a podcast, click the <InterfaceIcon :src="plusIcon" /> button on the Podcasts screen and enter the
podcast's RSS feed URL or its Apple Podcasts link (`https://podcasts.apple.com/…`).
You can find the RSS feed URL on the podcast's website or by searching for it with your favorite search engine.
Koel plays podcasts from their public feeds, so shows that are exclusive to services like Spotify can't be added.

:::warning
Podcast parsing can be time-consuming, and not all podcasts are created equal.
If the process errors out, check [Troubleshooting](../troubleshooting#first-steps) for help.
:::

After successful subscription, you will be able to browse the podcast's episodes and stream them directly from Koel.

## Listening to Podcasts

Koel treats podcast episodes not much differently from songs. You can stream them, mark them as favorites, add them to
playlists, search for them etc. using the same [interface elements](./web-interface.md). However, there are some main
differences:

* Koel maintains the last played position for each episode, so you can resume listening where you left off.
* Smart playlists don't work with podcasts and will not contain podcast episodes.
* You can't edit the metadata of podcasts and episodes like you can with songs.
* Podcast episodes don't have "genres" (though they may have categories), so you can't browse them by genre.
* [Playlist collaboration](../plus/collaboration) <PlusBadge /> doesn't work with podcasts.
* When streaming an episode, Koel plays it from its original source if the podcast's host allows that. Otherwise, Koel
  downloads the episode to your server first.

## Updating Podcasts

If you have Koel's [command scheduler](../cli-commands.md#command-scheduling) set up, the `koel:podcasts:sync` command
will automatically run at midnight to keep your podcasts up to date. New episodes it finds show up in the open tabs of
every subscriber.
You can also update a podcast's episodes manually from the web interface by clicking the
<InterfaceIcon :src="refreshIcon" alt="Refresh" /> button on the podcast's screen.

Deleting a podcast also deletes its downloaded episodes from your server.

<script lang="ts" setup>
import plusIcon from '../assets/icons/plus.svg'
import refreshIcon from '../assets/icons/refresh.svg'
</script>
