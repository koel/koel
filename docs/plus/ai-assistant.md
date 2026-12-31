---
description: Using the AI assistant to control music playback, manage playlists, and explore your library with natural language.
---

# AI Assistant

Koel Plus has an AI assistant that acts on the music library from requests typed in plain English.

:::danger Disclaimer
The AI assistant and its tools are provided as-is for personal use.
Koel and its developers assume no legal responsibility for how these tools are used or for the content they generate,
fetch, or modify. It is the user's sole responsibility to ensure that their usage complies with applicable laws and
regulations in their jurisdiction.
:::

:::warning Important
The assistant may misunderstand a request, do something unexpected, or find nothing. Check important actions (e.g.,
deleting playlists), and rephrase a request that went wrong.
:::

## Setup

An admin turns the assistant on under **Settings → AI**:

1. Tick **Use AI assistant**.
2. Pick a provider.
3. Paste the provider's API key and save.

Koel stores the key encrypted and never shows it again; to change it, paste a new one. Switching providers needs a new
key.

To turn the assistant off, untick **Use AI assistant**. The provider and key are kept for when it's ticked again.

To turn the assistant off and hide it and its settings, set `AI_ENABLED=false` in `.env`.

Behind a reverse proxy, don't buffer or compress `/api/ai/prompt`, so replies appear as they're written.

## Using the Assistant

Press <kbd>/</kbd> or click the sparkle button, type a request, and press Enter. Some examples:

### Playing Music

- "Play the album Abbey Road"
- "Play some jazz"
- "Play Pink Floyd"
- "Play my favorite songs"
- "Play my most played tracks"
- "Replay what I listened to recently"
- "Play my Chill Vibes playlist"
- "Add some jazz to the queue"
- "Play the song that goes 'Is this the real life, is this just fantasy'"
- "Play songs similar to this"
- "Play my most listened-to album"
- "Play my top artist"

### Library Information

- "What song is playing right now?"
- "Tell me about Radiohead"
- "Tell me about the album Dark Side of the Moon"
- "Show me the lyrics of this song"
- "Find the lyrics for this song if there are none"
- "How many songs do I have?"
- "What did I listen to most in the last 30 days?"
- "Who were my top artists over the past year?"
- "Do I have anything by Björk?"
- "Which albums do I have from 1997?"

### Managing Playlists

- "Create a smart playlist with Dance songs from the 90s"
- "Add this to my Road Trip playlist"
- "Remove this song from my Workout playlist"
- "Rename my playlist to Summer Hits"
- "Delete my old workout playlist"

### Favorites

- "Add this song to my favorites"
- "Remove this song from my favorites"
- "Add this album to my favorites"
- "Favorite the artist Radiohead"

### Radio Stations

- "Stream some classical music" (with a matching [radio station](../usage/radio))

### Podcasts

- "Subscribe to https://www.deutschlandfunk.de/marktplatz-102.xml"
- "Play the latest episode of Marktplatz"
- "Continue Marktplatz where I left off"

To subscribe to a [podcast](../usage/podcasts), give its feed URL or its Apple Podcasts link. The assistant can't find a
podcast by name.

:::tip
While a song plays, "this song" or "this" refers to it.
:::

## Known Limitations

### Lyrics Display

Some AI providers refuse to show lyrics, for copyright reasons. Try another provider, or open the side sheet's Lyrics
tab.

## Conversation Memory

The assistant remembers the conversation, so follow-up requests work:

- "Play some jazz" → "Actually, add those to the queue instead"
- "Tell me about Radiohead" → "Play their most popular songs"

The conversation resets when Koel reloads.
