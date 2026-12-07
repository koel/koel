---
description: Requirements, installation methods (pre-compiled, source, Docker, Railway, Weeny Cloud), configuration, running with FrankenPHP (binary + systemd), upgrading, and downgrading Koel.
---

# Getting Started

## Requirements

Koel consists of two parts: the server and the client. The server is a Laravel application acting as the API, and the
client is a Vue.js application responsible for the user interface.
The requirements for each part are as follows:

### Server

* [All requirements by Laravel](https://laravel.com/docs/11.x/deployment#server-requirements) – PHP >= 8.2 with required
  extensions
* libcurl 7.59 or newer, the library behind PHP's `curl` extension. Only very old systems (e.g. Ubuntu 18.04, CentOS 7)
  ship an older one.
* One of the databases supported by Laravel. Koel has been tested with MySQL, MariaDB, PostgreSQL, and SQLite.
* If you're [building Koel from source](#building-from-source), make sure to have [Composer](https://getcomposer.org/),
  Git, Node.js >= 20 with [pnpm](https://pnpm.io/), and [Vite+](https://viteplus.dev/) (`pnpm install` will set it up locally).

### Client

* Koel has been tested on Chrome 47, Firefox 42, Safari 8, Opera 34, and Edge, but having the latest version is always
  recommended.

## Installation

There are six methods to install and start using Koel:

### Using the Standalone Binary

The single-archive distribution from [koel/franken](https://github.com/koel/franken/releases) packages
[FrankenPHP](https://frankenphp.dev) (Caddy + the PHP runtime) with the compiled Koel application.
No Composer, Node, or system PHP needed on the host. SQLite by default for zero-setup operation.

```bash
tar -xzf koel-franken-v9.3.2-linux-x86_64.tar.gz
cd koel-franken-v9.3.2-linux-x86_64
./koel php-server --listen :8000
```

See the [Standalone Binary](/guide/standalone-binary) page for the full setup, conventions, MySQL/Postgres
override, and systemd service unit.

### Using a Pre-Compiled Archive

Koel supports installing from a pre-compiled archive, which eliminates the need of manually compiling the front-end
assets.

First, go to the [Releases page](https://github.com/koel/koel/releases) on GitHub, download either the `.tar.gz` or
`.zip` file found under "Assets," and unzip it into the destination web root directory. From there, run the two
following commands:

```bash
composer koel:init -- --no-assets

# Follow the wizard to populate necessary configurations

php artisan serve
```

### Building from Source

From your console, run the following commands:

```bash
cd <KOEL_ROOT_DIR>
git clone https://github.com/koel/koel.git .
git checkout latest # Check out the latest version at https://github.com/koel/koel/releases
composer koel:init

# Follow the wizard to populate necessary configurations

php artisan serve
```

In both cases, you should now be able to visit http://localhost:8000 in your browser and start using Koel.

::: warning Use a proper webserver
http://localhost:8000 is only the _development_ server for Koel (or rather, Laravel).
For production, point a proper server (Apache, nginx, Caddy, etc.) at Koel's `public/`
directory — the process is no different from any standard PHP application.
Koel ships starter configs at the project root: `nginx.conf.example` for nginx + PHP-FPM,
and `Caddyfile.example` for [FrankenPHP](/guide/running-with-frankenphp).
:::

### Using Docker

Koel has an official Docker image: [koel/docker](https://github.com/koel/docker). Please refer to the repository for
detailed instructions and issue reporting.

### Using Railway (community)

To deploy Koel with PostgreSQL on [Railway](https://railway.com), use this community-maintained template:

[![Deploy on Railway](https://railway.com/button.svg)](https://railway.com/deploy/koel?utm_medium=integration&utm_source=button&utm_campaign=koel)

This is not an official Koel offering — please report template issues to the maintainers at
[osbytes/template-koel](https://github.com/osbytes/template-koel). After the first deploy, change the default admin
password immediately (`admin@koel.dev` / `KoelIsCool`).

### Using Weeny Cloud (community)

To deploy Koel with PostgreSQL on [Weeny Cloud](https://weeny.cloud), use this community-maintained template:

[![Deploy on Weeny Cloud](https://weeny.cloud/deploy-on-weeny-cloud.svg)](https://weeny.cloud/deploy/koel)

This template is maintained by Weeny Cloud. After the first deploy, follow the
[setup guide](https://weeny.cloud/recipes/koel) to retrieve your initial password and add your music library.

## Configuration

Koel’s configuration is stored in the `.env` file at the root of the project, which is created during the installation
process
by copying the `.env.example` file and filling it with sensible values.
You can always modify the values to suit your environment.
For a full list of Koel-specific configuration options, refer to [Environment Variables](/environment-variables).

### Configure a Mailer

Though Koel can work without a mailer, certain features like "forgot password" and user invitation require a mailer to
be set up.
To determine if that's the case, Koel relies on the `MAIL_MAILER` value in the `.env` file.
Any non-empty value other than `log` or `array` is considered a proper mailer.
As such, if you don't need email-required features, you can simply set `MAIL_MAILER` to `log` or `array` and leave the
rest of the mailer-related values empty,
and Koel will know to remove/disable these features.

## Running with FrankenPHP

Koel works well with [FrankenPHP](https://frankenphp.dev), a modern PHP application server that bundles a webserver
(Caddy) and the PHP runtime into a single binary, with automatic HTTPS out of the box. See
[Running with FrankenPHP](/guide/running-with-frankenphp) for the full setup guide — install, Caddyfile, artisan
commands, systemd service, and reverse-proxy mode.

## Upgrade

:::danger Backup your database
Remember to always back up your database before upgrading.
:::

Check out [Releases](https://github.com/koel/koel/releases) for upgrade guides corresponding to your Koel version and
installation method.
In general, the upgrade process involves updating the source code and dependencies, running database migrations, and
occasionally, adding/updating some configuration values.

### Upgrade an installation from source

If you installed Koel from source, upgrading is as simple as running the following commands:

```bash
cd <KOEL_ROOT_DIR>
git pull
git checkout latest
composer koel:init
```

### Upgrade a pre-compiled archive installation

For pre-compiled archived users, download the latest archive, extract it, and replace the existing files with the new
ones.
Make sure, however, that old application code (typically `app` and `config` folders) is removed.

```bash
cd <KOEL_ROOT_DIR>
rm -rf app config
# assuming we're upgrading to v7.0.0
wget -qO- https://github.com/koel/koel/releases/download/v7.0.0/koel-v7.0.0.tar.gz | tar -xvzC . --strip-components=1
composer koel:init -- --no-assets
```

### Upgrade a Docker installation

For Docker users, the upgrade process is as simple as pulling the latest image and restarting the container.

:::tip Always read release notes
Again, no matter which installation method, always read the [release notes](https://github.com/koel/koel/releases) for
specific guides
as well as other important changes you might be missing.
:::

## Downgrade

Koel does not provide a built-in downgrade mechanism.
In the unlikely event that you need to downgrade, simply restore your database from a backup and follow the installation
guide for the version you want to downgrade to.
