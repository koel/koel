# Moving from PHP Koel

Koel in Go uses PHP Koel's database, media and `.env`.

## Moving over

Run every step as the user that runs PHP Koel, in PHP Koel's folder.

1. Update PHP Koel to v10.0.0 and run `php artisan migrate`.
2. Back up the database and `.env`.
3. Stop PHP Koel: its queue worker, PHP-FPM, any `inotifywait` script and its cron line.
4. Put the `koel` binary in PHP Koel's folder.
5. Run `./koel koel:init` to update the database and add the cron job.
6. Start `./koel serve`, `./koel queue:work` and `./koel koel:watch`.
7. Run `./koel koel:doctor` and fix what it reports.

Then point nginx at Koel:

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

Koel needs its own domain or subdomain, not a folder like `example.com/koel`. Once it runs, you can delete PHP Koel's
code. `php artisan <command>` becomes `./koel <command>`.

## Only if…

- **You search with Algolia or Meilisearch:** run `./koel search:index` and `./koel koel:search:import`.
- **You keep songs on S3:** add a [lifecycle rule](https://docs.koel.dev/plus/cloud-storage-support) that deletes
  `pending/` after a day. With S3 and Lambda, songs still play, but new ones can't be added: switch to plain S3.
- **You set `IMAGE_STORAGE_DIR`:** keep that folder and `public/`.
- **You set `SFTP_PORT`:** it takes effect now. PHP Koel always used port 22.
- **`AUDIO_ANALYSIS_QUEUE` names a queue:** run the worker with `--queue=default,<name>`.
- **Your proxy isn't on a private network:** add its address to `TRUSTED_PROXIES`.
- **You want SQLite to wait for the disk after each change**, as PHP Koel did: add `?_synchronous=FULL` to
  `DATABASE_URL`.
- **You use Microsoft SQL Server:** Koel doesn't support it.
- **You used `/log-viewer`:** it's gone. Logs are in `storage/logs`.
- **You go back to PHP Koel:** restore the backup.

## Updating

Replace the binary with `mv`, run `./koel koel:init` and restart Koel.
