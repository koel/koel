---
description: Listen together with other users of your Koel, with one shared queue and everyone hearing the same song at the same moment.
---

# Listen Together

Ever wanted to listen to music with your friends or family, even when you're miles apart? With Listen Together, users
of a Koel share one queue. Everyone hears the same song at the same moment, and anyone can play, pause, skip, seek, or
change the queue for all.

![An active Listen Together session](../assets/img/plus/listen-together.avif)

## Starting a Session

1. Add some songs to the queue and open the **Current Queue** screen.
2. Click <InterfaceIcon :src="userGroupIcon" /> **Listen Together** and choose **Start a Session**. Koel copies the
   invite link to your clipboard and shows you a six-character code.
3. Send the link or the code to the people you want to listen with.

During a session, the Current Queue screen shows who is listening. Click **Listen Together** again to see the code, copy
it or an invite link, or leave.

## Joining a Session

If you got a code, open the **Current Queue** screen, click <InterfaceIcon :src="userGroupIcon" /> **Listen Together**,
and choose **Join with a Code**. Or you can just open an invite link.

## While Listening

- Members can play the session's songs even if they aren't shared with them, but can't open, favorite, download, or
  add them to playlists.
- If you close Koel, you stay in the session, shown faded in the list until you come back.
- While someone else in the session has Koel open, the window's edge glows. If that's not your thing, switch off
  **Glow while listening together** in the [preferences](../usage/profile-preferences#preferences).

## Leaving and Ending

Leaving brings back your own queue. The session's host can choose **End for Everyone**. And a session that's been idle
for half an hour ends by itself.

::: info
If you run Koel behind a reverse proxy, make sure the proxy doesn't buffer or compress `/api/events`, or Listen Together
won't stay in sync. See [Reverse Proxy](../guide/getting-started#reverse-proxy).
:::

<script lang="ts" setup>
import userGroupIcon from '../assets/icons/user-group.svg'
</script>
