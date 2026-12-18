# koel [![CI](https://github.com/koel/koel/actions/workflows/ci.yml/badge.svg?branch=11.x)](https://github.com/koel/koel/actions/workflows/ci.yml?query=branch%3A11.x) [![OpenCollective](https://opencollective.com/koel/backers/badge.svg)](#sponsors-and-backers) [![OpenCollective](https://opencollective.com/koel/sponsors/badge.svg)](#sponsors-and-backers)

![Showcase](https://user-images.githubusercontent.com/8056274/115028055-bc02a280-9ec4-11eb-991c-69cd2a45b69c.png)

## Intro

> [!TIP]
> **Don't want to run a server?** [Koel in the cloud](https://onkoel.com) takes care of the nitty-gritty for you: no server to pay for or patch, no Docker, no command line, and new features and fixes arrive on their own. Just upload your music and press play. Try it free for 14 days.

**Koel** (also stylized as **koel**, with a lowercase k) is a free, open-source music streaming solution
that turns your personal collection into a sleek, web-based listening experience.

Built on [Laravel](https://laravel.com/) and [Vue](https://vuejs.org/), it scans your music library and 
serves it back through a fast, modern interface that works in any browser. Beyond playback, Koel handles 
playlists, smart playlists, scrobbling, podcasts, radio, Last.fm/Spotify/MusicBrainz integrations, and 
an AI assistant that responds to natural-language commands. 

The premium Koel Plus adds multi-user libraries, collaboration, SSO, cloud storage drivers, custom themes, 
and white-labeling for organizations that want to host their own Spotify-style experience without paying
anyone else.

## Install and Upgrade Guide

This is Koel in Go: one program, with no PHP, Composer or web server to set up. To build it, you need
[Go](https://go.dev/), [Node.js](https://nodejs.org/) and [pnpm](https://pnpm.io/):

```bash
pnpm install && pnpm run build
go build -o koel .
```

Copy `koel` to an empty folder on your server, then run it there. With MySQL, MariaDB or PostgreSQL, create an empty
database first. Creating the tables needs your database's own command, `mysql` or `psql`. SQLite needs neither.

```bash
./koel koel:init # creates .env and the tables
./koel serve
```

Coming from PHP Koel? See [Moving from PHP Koel](MIGRATE.md). To learn how to use and configure Koel, head over to the
[Official Documentation](https://docs.koel.dev). Its installation and upgrade guides are for PHP Koel.

## Development

`pnpm install && pnpm run dev` starts Koel, a queue worker and Vite, and restarts them as you change the code. Koel reads
its settings from `.env`, which `go run . koel:init --no-scheduler` creates. Set `APP_ENV=local`
and `APP_DEBUG=true` there. See [AGENTS.md](AGENTS.md) for the project's layout, checks and conventions.

## Koel Player

![Koel Player screenshots](https://user-images.githubusercontent.com/8056274/126907318-f3e1e09d-556e-4696-8277-29fd5332aaa1.jpg)

[Koel Player](https://github.com/koel/player) is the official mobile app for Koel, which supports both iOS and Android
without the limitations of the mobile web version. For more information on the project,
visit [its repository](https://github.com/koel/player).

## Sponsors and Backers

[<img style="margin-right: 5px" src="./.github/assets/sponsors/whatthediff.svg" height="32" alt="What The Diff logo" title="What The Diff — AI assistant for your pull requests">](https://whatthediff.ai/)
[<img style="margin-right: 5px" src="./.github/assets/sponsors/ray.svg" height="32" alt="Ray logo" title="Understand and fix bugs faster using Ray">](https://myray.app/)

[Support me on OpenCollective](https://opencollective.com/koel#backer) with a monthly donation and help me continue
building Koel.

<a href="https://opencollective.com/koel/backer/0/website" target="_blank"><img src="https://opencollective.com/koel/backer/0/avatar.svg"></a>
<a href="https://opencollective.com/koel/backer/1/website" target="_blank"><img src="https://opencollective.com/koel/backer/1/avatar.svg"></a>
<a href="https://opencollective.com/koel/backer/2/website" target="_blank"><img src="https://opencollective.com/koel/backer/2/avatar.svg"></a>
<a href="https://opencollective.com/koel/backer/3/website" target="_blank"><img src="https://opencollective.com/koel/backer/3/avatar.svg"></a>
<a href="https://opencollective.com/koel/backer/4/website" target="_blank"><img src="https://opencollective.com/koel/backer/4/avatar.svg"></a>
<a href="https://opencollective.com/koel/backer/5/website" target="_blank"><img src="https://opencollective.com/koel/backer/5/avatar.svg"></a>
<a href="https://opencollective.com/koel/backer/6/website" target="_blank"><img src="https://opencollective.com/koel/backer/6/avatar.svg"></a>
<a href="https://opencollective.com/koel/backer/7/website" target="_blank"><img src="https://opencollective.com/koel/backer/7/avatar.svg"></a>
<a href="https://opencollective.com/koel/backer/8/website" target="_blank"><img src="https://opencollective.com/koel/backer/8/avatar.svg"></a>
<a href="https://opencollective.com/koel/backer/9/website" target="_blank"><img src="https://opencollective.com/koel/backer/9/avatar.svg"></a>
<a href="https://opencollective.com/koel/backer/10/website" target="_blank"><img src="https://opencollective.com/koel/backer/10/avatar.svg"></a>

### GitHub Sponsors

* [You](https://github.com/users/phanan/sponsorship)?

### OpenCollective

[Become a sponsor on OpenCollective](https://opencollective.com/koel#sponsor) and get your logo on this README on Github
with a link to your site.

<a href="https://opencollective.com/koel/sponsor/0/website" target="_blank"><img src="https://opencollective.com/koel/sponsor/0/avatar.svg"></a>
<a href="https://opencollective.com/koel/sponsor/1/website" target="_blank"><img src="https://opencollective.com/koel/sponsor/1/avatar.svg"></a>
<a href="https://opencollective.com/koel/sponsor/2/website" target="_blank"><img src="https://opencollective.com/koel/sponsor/2/avatar.svg"></a>
<a href="https://opencollective.com/koel/sponsor/3/website" target="_blank"><img src="https://opencollective.com/koel/sponsor/3/avatar.svg"></a>
<a href="https://opencollective.com/koel/sponsor/4/website" target="_blank"><img src="https://opencollective.com/koel/sponsor/4/avatar.svg"></a>
<a href="https://opencollective.com/koel/sponsor/5/website" target="_blank"><img src="https://opencollective.com/koel/sponsor/5/avatar.svg"></a>
<a href="https://opencollective.com/koel/sponsor/6/website" target="_blank"><img src="https://opencollective.com/koel/sponsor/6/avatar.svg"></a>
<a href="https://opencollective.com/koel/sponsor/7/website" target="_blank"><img src="https://opencollective.com/koel/sponsor/7/avatar.svg"></a>
<a href="https://opencollective.com/koel/sponsor/8/website" target="_blank"><img src="https://opencollective.com/koel/sponsor/8/avatar.svg"></a>
<a href="https://opencollective.com/koel/sponsor/9/website" target="_blank"><img src="https://opencollective.com/koel/sponsor/9/avatar.svg"></a>
<a href="https://opencollective.com/koel/sponsor/10/website" target="_blank"><img src="https://opencollective.com/koel/sponsor/10/avatar.svg"></a>
