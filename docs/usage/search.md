---
description: Koel's instant search, which forgives typos, finds songs by their lyrics, and takes artist, album, and lyrics filters, with its own search index, Algolia, or Meilisearch.
---

# Instant Search

Koel searches as you type, and shows the most relevant results first.

<video controls playsinline poster="../assets/videos/search-poster.webp">
  <source src="../assets/videos/search.mp4" type="video/mp4"/>
  <source src="../assets/videos/search.webm" type="video/webm"/>
</video>

## Usage

Type in the search box at the top left, or press <kbd>F</kbd>.

* Search forgives typos and finds a word as you type it. Exact matches come first, and a match in a song's title or
  artist ranks above one in a podcast episode's description.
* Chinese and Japanese titles are found by any part of a word, and a title made only of symbols, like "÷", is found by
  typing it.
* Words like "I'm" and "we'll" are found with or without the apostrophe: "im yours" finds "I'm Yours".
* Your own songs, albums, and artists are found even when other users have many that match.
* Songs are also found by their lyrics. Type two or more words of a line, even with typos, and the songs show up
  under **Found in lyrics**.

### Filters

The search box takes `artist:`, `album:`, and `lyrics:`, alone or together, with or without words from the title:

```
18 and life artist:skid row
```

Quotes show where a name ends: `artist:"skid row" 18 and life`. To find a title with such a word in it, put it in
quotes: `"Album: The Song"`.

## Search Engines

By default, Koel keeps its own search index in `storage/search`, with no setup. To keep it elsewhere, set
`SEARCH_INDEX_PATH`.

To use [Algolia](https://www.algolia.com/), set the engine and its credentials in `.env`:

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

With them:

* The number of matches is limited, so your own songs may be missing when other users have many that match.
* With Meilisearch, put names in quotes in [filters](#filters): `artist:"skid row"`.

`SCOUT_DRIVER=database` searches the database itself, without an index. It doesn't search lyrics, and doesn't take
`lyrics:`.

## Update the Search Index

Koel builds its own index on the first start, and updates it whenever songs, albums, artists, podcasts, or radio
stations are added, changed, or deleted.

To rebuild it, for example after changing `SEARCH_PREFIX` or switching engines, run:

```bash
./koel koel:search:import
```
