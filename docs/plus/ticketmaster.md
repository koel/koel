---
description: Integrating Ticketmaster for live event listings on artist pages and the Home screen, including API key setup and country detection.
---

# Ticketmaster

With [Ticketmaster](https://www.ticketmaster.com/), the _Artist_ screen gets an Events tab with the artist's upcoming
events. Click an event to open its Ticketmaster page.

![Live Events](../assets/img/plus/live-events.avif)

_Home_ also shows upcoming events near the user from the artists they play most.

## Setup

[Create a free developer account](https://developer-acct.ticketmaster.com/user/login). Ticketmaster creates and
approves a default app, under the _My Apps_ tab.

<CaptionedImage :src="ticketmasterApp" alt="Ticketmaster App screen">Default app created by Ticketmaster</CaptionedImage>

Copy its Consumer Key into `TICKETMASTER_API_KEY` in `.env`:

```dotenv
TICKETMASTER_API_KEY=sample-qJraSgjtTrHbdzEwyfW6yqKowcFGmFbi
```

Restart Koel. The Events tab appears on every Artist screen.

### (Slightly More) Advanced Configuration

Koel searches for events in the United States by default. For another country, set
`TICKETMASTER_DEFAULT_COUNTRY_CODE` in `.env` to its
[two-letter code](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2), e.g., `DE` for Germany.

To search in each user's own country, Koel can use [IPinfo](https://ipinfo.io/)'s API. Register for its free "Lite"
plan, and find the token under the _API Token_ tab.

<CaptionedImage :src="ipinfoToken" alt="IPinfo API Token screen">IPinfo's API Token screen</CaptionedImage>

Set it in `IPINFO_TOKEN` in `.env`:

```dotenv
IPINFO_TOKEN=sample-52d06efe5f5b10d
```

Restart Koel. Koel then sends the user's IP address (and only that) to IPinfo to find their country. If that fails, it
uses the default country code.

If the artist has no upcoming events in that country, the Events tab shows their events elsewhere instead, and says so.

<script lang="ts" setup>
import ticketmasterApp from '../assets/img/plus/ticketmaster-app.avif'
import ipinfoToken from '../assets/img/plus/ipinfo-token.avif'
</script>
