# Moving from PHP Koel

Koel in Go uses PHP Koel's database, media and `.env`.

## Moving over

1. Update PHP Koel to v10.0.0 and run `php artisan migrate`.
2. Back up the database and `.env`.
3. Stop PHP Koel: let its queue worker finish its jobs, then stop it, PHP-FPM and any `inotifywait` script, and
   remove its `artisan schedule:run` cron line.
4. Put the `koel` binary in PHP Koel's folder. Keep `APP_KEY` as it is.
5. In that folder, as the user that will run Koel, run `./koel koel:init`. It updates the database and adds Koel's
   cron line.
6. Start `./koel serve` and `./koel queue:work`, and `./koel koel:watch` in place of the `inotifywait` script. Run them
   as that same user.
7. Run `./koel koel:doctor` and fix what it reports. It also tells you about settings that changed.

Then point nginx at Koel, in place of PHP Koel's setup:

```nginx
location / {
    proxy_pass http://127.0.0.1:8000;
    proxy_http_version 1.1;
    proxy_set_header Host $http_host;
    proxy_set_header Connection "";
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
    client_max_body_size 0;
}
```

Koel needs its own domain or subdomain: `example.com/koel` doesn't work. PHP Koel's code and `public/` can go now.
Commands keep their names: `php artisan koel:scan` becomes `./koel koel:scan`.

## Only if…

- **You search with Algolia or Meilisearch:** run `./koel search:index`, then `./koel koel:search:import`. Until then,
  searches give wrong results.
- **You keep songs on S3:** add a [lifecycle rule](https://docs.koel.dev/plus/cloud-storage-support) that deletes
  `pending/` after a day, if you don't have one. Songs on S3 with Lambda still play, but new ones can't be added that
  way: use S3 instead.
- **You set `IMAGE_STORAGE_DIR`:** keep that folder in `public/`.
- **You set `SFTP_PORT`:** Koel uses it now. PHP Koel always used port 22.
- **`AUDIO_ANALYSIS_QUEUE` names a queue:** run the worker with `--queue=default,<name>`.
- **Your proxy isn't on a private network:** add its address to `TRUSTED_PROXIES`.
- **You use SQLite and want it to wait for the disk after each change**, as PHP Koel did: set
  `DATABASE_URL=sqlite:/path/to/koel.sqlite?_synchronous=FULL`. Scans are slower then.
- **You install a new Koel on MySQL, MariaDB or PostgreSQL:** `mysql` or `psql` must be installed, to create the tables.
- **You use Microsoft SQL Server:** Koel doesn't support it.
- **You used the log viewer at `/log-viewer`:** it's gone. The log is in `storage/logs`.
- **You go back to PHP Koel:** restore the backup.

## Updating

Put the new binary in place with `mv`, run `./koel koel:init`, and restart the server, the worker and the watcher.
