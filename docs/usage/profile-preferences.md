---
description: Managing your profile, avatar, theme selection, playback preferences, service integration settings, and other logged-in sessions.
---

# Account Settings

Click the avatar in the bottom-right corner and choose **Settings**. Personal settings are under **Account**. Users
allowed to manage Koel's settings also see a **Server** group, with settings for the whole installation.

## Profile

Change the name and email under **Profile**. With single sign-on, the email comes from the
[SSO](../plus/sso) provider and can't be changed in Koel.

To change the password, go to **Security** and enter the current password and a new one. An account without a password
can set one there without a current password.

With a [mailer](../guide/getting-started#configure-a-mailer), a new email address takes effect only once confirmed:
Koel sends a confirmation link to the new address, valid for 24 hours, and tells the old address about the change.
Entering another address makes only the newest link work. Until confirmed, the old address stays the login.

With a mailer, Koel also sends an email whenever the password changes: here, through a reset link, or by an admin. If
that email is unexpected, reset the password right away.

:::tip Pick a strong password
Passwords need at least 10 characters, with a mix of letters, numbers, and special characters, and are checked against
a list of leaked passwords.
:::

## Other Sessions

Under **Security**, click **Log Out Other Sessions** to log out of every other browser and device, including
[Koel Player](../mobile-apps.md). The current session stays logged in.

## Custom Avatar

By default, the avatar comes from [Gravatar](https://gravatar.com), based on the email address.
To use another image, hover over the avatar, click the upload <InterfaceIcon :src="uploadIcon" /> icon, pick an image,
crop it, and click Save.

To go back to Gravatar, click the remove <InterfaceIcon :src="timesIcon" /> icon.

## Themes

Click a [theme](./themes) to apply it.

![Theme selection](../assets/img/themes.avif)

Users can also [create their own themes](../plus/custom-themes) <PlusBadge />.

## Preferences

* Whether playing a song continues through the whole playlist, album, artist, or genre
* Whether to show a notification when a new song starts
* Whether to confirm before closing Koel’s browser tab
* Whether to show a translucent, blurred overlay of the current album’s art
* [Crossfade](./streaming#crossfade) duration between songs (0–15 seconds, 0 to turn off)
* Whether to [transcode music to a lower bit rate](./streaming#transcoding-on-mobile) (mobile only)
* Whether to [stream lossless files as is](./streaming#streaming-lossless-when-supported) when supported
* <PlusBadge /> Whether uploaded music is public by default
* <PlusBadge /> Whether to include other users' public media (songs, albums, and artists) in the library and search
  results
* <PlusBadge /> Whether the window's edge glows during [Listen Together](../plus/listen-together)

Changes save right away and sync across devices.

## Offline Storage

With songs [cached for offline playback](./offline-playback), this section shows the storage used against the space
available. Click "Clear All" to remove all cached songs.

## Hidden Songs <PlusBadge />

The [hidden songs](./web-interface#hiding-songs), each with an Unhide button.

## Service Integrations

Connect a [Last.fm](../service-integrations#last-fm) or [ListenBrainz](../service-integrations#listenbrainz) account
to submit what's played, or disconnect it.

## Subsonic API Key

The personal API key for [Subsonic clients](./subsonic). Reveal, copy, or regenerate it here.

## QR Code Authentication

A QR code to log in to [Koel Player](../mobile-apps.md) without typing credentials.
The code refreshes every minute, five times. After that, click it for a new one.

<script lang="ts" setup>
import uploadIcon from '../assets/icons/upload.svg'
import timesIcon from '../assets/icons/times.svg'
</script>
