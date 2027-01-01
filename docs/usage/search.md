---
description: Koel's instant search, which forgives typos, finds songs by their lyrics, and takes artist, album, and lyrics filters, with its own search index, Algolia, or Meilisearch.
---

# Instant Search

Koel provides an instant search feature that performs full-text, fuzzy searches against your music collection and
returns the most relevant results as you type.

<video controls playsinline poster="../assets/videos/search-poster.webp">
  <source src="../assets/videos/search.mp4" type="video/mp4"/>
  <source src="../assets/videos/search.webm" type="video/webm"/>
</video>

## Usage

To use the instant search, simply start typing in the search box or press <kbd>F</kbd>. You'll see the results appear
as you type.

* Search forgives your typos and finds a word while you're still typing it. Exact matches come first, and a match in a
  song's title or artist ranks above one in a podcast episode's description.
* Chinese and Japanese titles are found by any part of a word, and a title made only of symbols, like "÷", is found by
  typing it.
* Words like "I'm" and "we'll" are found with or without the apostrophe: "im yours" finds "I'm Yours".
* Your own songs, albums, and artists are found even when other users have many that match.
* Songs are also found by their lyrics. Can't remember the title but know a line? Type two or more words of it, even
  with typos, and the songs show up under **Found in lyrics**.

### Filters

The search box takes `artist:`, `album:`, and `lyrics:`, alone or together, with or without words from the title:

```
18 and life artist:skid row
```

Quotes show where a name ends: `artist:"skid row" 18 and life`. To find a title with such a word in it, put it in
quotes: `"Album: The Song"`.

## Search Engines

By default, Koel uses its own built-in search index.

Switching to [Algolia](https://www.algolia.com/) is just a matter of changing the driver value to `algolia` and
populating the credentials into `.env`:

```
SCOUT_DRIVER=algolia
ALGOLIA_APP_ID=<your-algolia-app-id>
ALGOLIA_SECRET=<your-algolia-secret>
```

Similarly, you can use [Meilisearch](https://www.meilisearch.com/):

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

## Update the Search Index

Koel builds its own index on the first start. Afterward, the index is updated automatically whenever you add, update,
or delete songs, albums, artists, podcasts, or radio stations. There's literally nothing you need to do to keep it up
to date.

If you ever need to rebuild it, for example after switching engines, run:

```bash
./koel koel:search:import
```
