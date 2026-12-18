---
description: Koel's instant search, which forgives typos, finds songs by their lyrics and takes artist, album and lyrics filters, with its own search index or Algolia or Meilisearch.
---

# Instant Search

Koel searches your music collection as you type, and shows the most relevant results right away.

<video controls playsinline poster="../assets/videos/search-poster.webp">
  <source src="../assets/videos/search.mp4" type="video/mp4"/>
  <source src="../assets/videos/search.webm" type="video/webm"/>
</video>

## Usage

To search, start typing in the search box at the top left of the screen, or press <kbd>F</kbd>.

* Search forgives typos and finds a word as you type it. Exact matches come first, and a match in a song's title or
  artist ranks above one in a podcast episode's description.
* Chinese and Japanese titles are found by any part of a word, and a title made only of symbols, like "÷", is found by
  typing it.
* Words like "I'm" and "we'll" are found with or without the apostrophe: "im yours" finds "I'm Yours".
* Your own songs, albums and artists are found even when other users have many that match.
* Songs are also found by their lyrics. Type two words or more of a line, even with typos, and the songs show up
  under **Found in lyrics**.

### Filters

The search box takes `artist:`, `album:` and `lyrics:`, alone or together, with or without words from the title:

```
18 and life artist:skid row
```

Quotes show where a name ends: `artist:"skid row" 18 and life`. To find a title with such a word in it, put it in
quotes: `"Album: The Song"`.

## Search Engines

Out of the box, Koel keeps its own search index, in `storage/search`. It needs no setup. To keep it elsewhere, set
`SEARCH_INDEX_PATH`.

To use [Algolia](https://www.algolia.com/) instead, set the engine and its credentials in `.env`:

```
SCOUT_DRIVER=algolia
ALGOLIA_APP_ID=<your-algolia-app-id>
ALGOLIA_SECRET=<your-algolia-secret>
```

Or [Meilisearch](https://www.meilisearch.com/):

```
SCOUT_DRIVER=meilisearch
MEILISEARCH_HOST=<your-meilisearch-host>
MEILISEARCH_KEY=<your-meilisearch-key>
```

Then create the indexes and fill them:

```bash
./koel search:index
./koel koel:search:import
```

A few things work differently with them:

* Algolia and Meilisearch limit how many matches they give, so your own songs may be missing when other users have many
  that match.
* With Meilisearch, put names in quotes in [filters](#filters): `artist:"skid row"`.

`SCOUT_DRIVER=database` searches the database itself, without an index. It doesn't search lyrics, and doesn't take
`lyrics:`.

## Update the Search Index

Koel builds its own index on the first start, and keeps it up to date whenever you add, update or delete songs,
albums, artists, podcasts or radio stations. There's nothing you need to do.

To build it again, for example after changing `SEARCH_PREFIX` or switching engines, run:

```bash
./koel koel:search:import
```
