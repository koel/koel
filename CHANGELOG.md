# Changelog

What Koel in Go does better than PHP Koel, for the release notes. Setup changes for admins moving over are in
[MIGRATE.md](MIGRATE.md).

## Unreleased

### Live updates without Pusher

- Live updates and the remote control now work out of the box. Koel sends them to browsers itself, so there's no
  Pusher account or Reverb server to set up.
- The AI assistant's replies appear as they're written, instead of after the whole answer is ready.
- Songs added to or removed from the library show up in open tabs: the screen you're on reloads right away, and
  others reload when you open them. This covers changes from the folder watcher, scans and other users. Only tabs
  that show the changed library reload.
- New podcast episodes found by the daily sync show up in open tabs of everyone subscribed.
- Collaborative playlists stay in step: when a member adds, removes or reorders songs, the others see it without
  reloading.

### Listen Together

- Koel Plus users can listen together with others in their Koel. Start a session from the Current Queue screen to share
  your queue, and others join by typing its six-character code or opening an invite link. The screen shows who is
  listening, and the footer's queue icon lights up while you're in a session. Everyone who joins hears the same song at
  the same moment, and anyone can play, pause, skip, seek or change the queue for all. Members can play the session's
  songs even when the songs aren't shared with them, but can't open, favorite, download or add those songs to playlists.
  Your own queue comes back when you leave, and a reloaded page takes its place in the session again. Members who close
  Koel stay in the session, faded in the list until they come back. Whoever started the session can end it for everyone,
  and the others are told. While someone else in your session has Koel open, the window's edge glows softly in moving
  colors, which a preference turns off. Listen Together needs live updates, so it's offered only when they reach the
  browser.

### Playlist radio

- A playlist can play as a radio station: the radio button next to Play, or Share → Broadcast as Radio, copies a link
  that VLC, car stereos and radio apps can tune in to, with no login. While it's on air, a light runs around the
  button's border, and clicking it copies the link again or stops the station. Everyone hears the same song at the
  same moment, and players show what's on. The station plays the playlist in a new shuffled order on each loop, picks
  up changes to a smart playlist on each loop, and uses no CPU while nobody listens. Stopping the radio cuts off its
  link.
- Favorites can play as a radio station too, from the same button or the Favorites screen's menu. Songs you like or
  unlike join or leave the station on its next loop.
- A genre or an artist can play as a radio station as well, from the button on its screen or its menu. Each user has
  their own station for it, with the songs they can see and haven't hidden, and changes to those songs reach the station
  on its next loop.
- The whole library can play as a radio station too, from the button on the All Songs screen or its menu. Each user has
  one, with every song they can see and haven't hidden, and new songs join it on its next loop.

### Library

- Saving the media folder in Settings scans it in the background and shows how far the scan has got. A large library
  no longer times out the request, and you can keep using Koel while it scans.
- Scans read several files at once, 4 by default, so a large library is scanned faster. `SCAN_JOBS` sets the number,
  and `koel koel:scan --jobs` overrides it for one run.
- Scans that run at the same time, and uploads during a scan, no longer add a file's song twice.
- A scan no longer leaves unused small covers in the images folder.
- Genre pages, genre radio and the home screen's similar songs open quickly in a large library on SQLite, where they
  took several seconds.
- `koel koel:watch` watches the media folder and keeps the library in step, with nothing else to install. It
  replaces the `inotifywait` setup.
- Scans read only the tags of each file instead of the whole file, so a first scan reads far less from the disk, most
  noticeably on network drives. Uploads of songs you already have are still caught.
- Scans on SQLite are much faster, as SQLite no longer waits for the disk after each change.
- Uploads are refused while the media folder is missing, or empty although the library has songs in it, as a drive that
  isn't mounted looks like that.
- Images wider or taller than 10,000 pixels are refused.

### Search

- Search forgives typos and finds a word as you type it, out of the box: Koel keeps its own search index, with no
  Algolia or Meilisearch to set up. Exact matches rank first, and a match in a song's title or artist ranks above one
  in a podcast episode's description.
- Chinese and Japanese titles are found by any part of a word, and a title made only of symbols, like "÷", is found by
  typing it.
- Words like "I'm" and "we'll" are found with or without the apostrophe: "im yours" finds "I'm Yours".
- A search finds your own songs, albums and artists even when other users have many that match. This doesn't apply to
  Algolia and Meilisearch, which limit how many matches they give.
- Search finds songs by their lyrics: type two words or more of a line, even with typos, and the songs show up under
  Found in lyrics.
- The search box takes `artist:`, `album:` and `lyrics:`, alone or together, with or without words from the title:
  `18 and life artist:skid row`. Quotes show where a name ends: `artist:"skid row" 18 and life`. Koel mostly does
  without them, but Meilisearch needs them there. `lyrics:` doesn't work with `SCOUT_DRIVER=database`. To find a title
  with such a word in it, put it in quotes: `"Album: The Song"`.

### Passkeys

- A passkey can work on every subdomain of your domain. Set `PASSKEYS_DOMAIN` if you open Koel at more than one.

### Two-factor login

- After 5 wrong two-factor codes, Koel makes the user wait before trying another, then allows one more every 12
  minutes. A right code clears the count.

### Subsonic

- Emptying a playlist's comment in a Subsonic app empties its description in Koel. Before, the old one stayed.
- Repeated wrong sign-ins of Subsonic apps are limited.

### Users

- A user's name can't contain line breaks or other control characters, which kept mail from reaching the user.
- Logging in with a password allows 5 tries a minute for each email address from one network, on top of the 10 login
  tries a minute from one network. A network is an IPv4 address or an IPv6 /64. A right password clears the first count.

### Queue

- The background queue works on every supported database (MariaDB, MySQL, PostgreSQL and SQLite).
- With a queue worker running, scrobbles and "now playing" updates no longer slow down the player.
- `koel koel:doctor` reports a queued job stuck for more than 5 minutes, and jobs that failed in the last day.

### Podcasts

- A podcast's or episode's website link is kept only when it's an `http` or `https` address, so a feed can't make
  "Visit website" run code in Koel.
- Deleting a podcast also deletes its downloaded episodes.
- A radio station's homepage must be a web address.

### Interface

- Scrolling down a long list of songs, albums or artists loads the next page faster.
- Song lists drop the "Add To…" button. Right-click the songs, or tap a row's "…" button, and choose Add To. The menu
  has the same choices.

### Running Koel

- One `koel` binary: no PHP, extensions or Composer to install.
- By default, Koel creates and uses an SQLite file. You can still use MySQL/MariaDB or Postgres.
- The binary carries the web app's files and page templates, so updating Koel is copying one file. It sends the
  files compressed, and browsers keep them until the next update.
- Browsers keep covers, avatars and other images Koel stores, instead of checking each one with the server again.
- API and Subsonic answers are sent compressed to apps that take that, so song lists, playlists and searches load
  faster on slow connections.
- Errors sent to Sentry no longer come with the request's form data and links, and passwords, tokens and email
  addresses are taken out of their messages. A slow Sentry no longer slows Koel down.
- Pages have plain URLs like `/albums` instead of `/#/albums`, with no web server setup. Old `/#/` links still work.
- `AI_ENABLED=false` turns the AI assistant off, and hides it and its settings.
- Creating an embed needs a login, and an embed with options that can't be read is refused.
- The AI assistant adds a radio station or podcast only from an address you typed in the chat, and asks which playlist
  you mean before it renames or deletes one of several with a similar name.
- `koel koel:doctor` tells you which settings of PHP Koel's `.env` to change, and when PHP Koel's cron line is still
  there.
- `sudo koel koel:service:install` sets up the server, the queue worker and the folder watcher as systemd services.
